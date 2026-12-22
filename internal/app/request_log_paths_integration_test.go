//go:build integration

package app

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIntegrationRequestLogPaths(t *testing.T) {
	var upstreamPath string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"chatcmpl-path","model":"claude-model","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":2,"completion_tokens":1,"total_tokens":3}}`)
	}))
	defer upstream.Close()
	s, db, secret := billingIntegrationFixture(t, upstream.URL+"/upstream")
	response := billingIntegrationCall(s, secret, "/v1/chat/completions", `{"model":"claude-model","messages":[{"role":"user","content":"test"}],"max_tokens":10}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var requestPath, loggedUpstreamPath string
	if err := db.QueryRow(context.Background(), `select request_path,upstream_path from request_logs where request_id=$1`, response.Header().Get("X-Request-ID")).Scan(&requestPath, &loggedUpstreamPath); err != nil {
		t.Fatal(err)
	}
	if requestPath != "/v1/chat/completions" || loggedUpstreamPath != "/upstream/v1/chat/completions" || upstreamPath != loggedUpstreamPath {
		t.Fatalf("request_path=%q upstream_path=%q observed=%q", requestPath, loggedUpstreamPath, upstreamPath)
	}

	if _, err := db.Exec(context.Background(), `insert into pricing_rules(id,model,input_per_million,output_per_million) values(gen_random_uuid(),'missing-model',1,1)`); err != nil {
		t.Fatal(err)
	}
	rejectedReq := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(`{"model":"missing-model","messages":[{"role":"user","content":"test"}],"max_tokens":10}`))
	rejectedReq.Header.Set("Authorization", "Bearer "+secret)
	rejectedReq.Header.Set("Content-Type", "application/json")
	rejectedReq.Header.Set("Anthropic-Version", "2023-06-01")
	rejected := httptest.NewRecorder()
	s.Handler().ServeHTTP(rejected, rejectedReq)
	if rejected.Code != http.StatusServiceUnavailable {
		t.Fatalf("rejected status=%d body=%s", rejected.Code, rejected.Body.String())
	}
	if err := db.QueryRow(context.Background(), `select request_path,upstream_path from request_logs where request_id=$1`, rejected.Header().Get("X-Request-ID")).Scan(&requestPath, &loggedUpstreamPath); err != nil {
		t.Fatal(err)
	}
	if requestPath != "/v1/messages" || loggedUpstreamPath != "" {
		t.Fatalf("rejected request_path=%q upstream_path=%q", requestPath, loggedUpstreamPath)
	}
}
