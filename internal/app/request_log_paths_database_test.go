package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestLogRecordsRequestAndUpstreamPaths(t *testing.T) {
	s := channelCredentialDatabase(t)
	ctx := context.Background()
	var userID string
	if err := s.db.QueryRow(ctx, `insert into users(email,name) values('request-path@example.test','request-path') returning id::text`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	keyID, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, `insert into api_keys(id,user_id,name,key_prefix,secret_hash,workspace_id) select $1,$2,'request-path-key','sk-xh','fake-hash',w.id from workspaces w where w.owner_id=$2 and w.is_personal`, keyID, userID); err != nil {
		t.Fatal(err)
	}
	requestIDValue, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	logCtx := context.WithValue(ctx, requestIDKey{}, requestIDValue)
	logCtx = context.WithValue(logCtx, clientInfoKey{}, clientInfo{ip: "192.0.2.1", userAgent: "fake-agent", path: "/v1/chat/completions"})
	logCtx = context.WithValue(logCtx, upstreamPathKey{}, "/v1/messages")
	s.logRequest(logCtx, keyContext{userID: userID, keyID: keyID}, 0, "", "fake-model", 200, 0, 0, 0, time.Millisecond, "", "")
	var requestPath, upstreamPath string
	if err := s.db.QueryRow(ctx, `select request_path,upstream_path from request_logs where request_id=$1`, requestIDValue).Scan(&requestPath, &upstreamPath); err != nil {
		t.Fatal(err)
	}
	if requestPath != "/v1/chat/completions" || upstreamPath != "/v1/messages" {
		t.Fatalf("paths = %q %q", requestPath, upstreamPath)
	}
}

func TestAdminLogsExposeRequestAndUpstreamPaths(t *testing.T) {
	s := channelCredentialDatabase(t)
	if _, err := s.db.Exec(context.Background(), `insert into request_logs(id,request_id,model,status_code,duration_ms,request_path,upstream_path) values(gen_random_uuid(),'path-log-test','fake-model',200,10,'/v1/chat/completions','/v1/messages')`); err != nil {
		t.Fatal(err)
	}
	for _, handler := range []http.HandlerFunc{s.listLogs, s.listUsageLogs} {
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodGet, "/admin/usage-logs", nil))
		var result struct {
			Data []struct {
				RequestPath  string `json:"request_path"`
				UpstreamPath string `json:"upstream_path"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if w.Code != 200 || len(result.Data) != 1 {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		if result.Data[0].RequestPath != "/v1/chat/completions" || result.Data[0].UpstreamPath != "/v1/messages" {
			t.Fatalf("paths = %+v", result.Data[0])
		}
	}
}
