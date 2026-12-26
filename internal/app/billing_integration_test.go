//go:build integration

package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func billingIntegrationFixture(t *testing.T, upstreamURL string) (*Service, *pgxpool.Pool, string) {
	t.Helper()
	db, _ := integrationPool(t)
	t.Cleanup(db.Close)
	resetIntegrationDatabase(t, db)
	userID, _ := integrationUser(t, db, "billing-integration@example.com", 100)
	secret := "sk-xh-billing-integration"
	integrationKey(t, db, userID, secret)
	if _, err := db.Exec(context.Background(), `insert into channels(name,base_url,api_key,models,provider,upstream_format,user_id,auto_disable) values('billing',$1,'fake-upstream-key','["image-model","claude-model"]','openai','openai_chat',$2,false)`, upstreamURL, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `insert into pricing_rules(id,model,input_per_million,cached_input_per_million,output_per_million,dimension_prices) values
		(gen_random_uuid(),'image-model',1000,0,1000,'{"images":[{"size":"1024x1024","quality":"hd","price":0.25}]}'),
		(gen_random_uuid(),'claude-model',1,0.1,2,'{"cache_write_5m_per_million":1.25,"cache_write_1h_per_million":2}')`); err != nil {
		t.Fatal(err)
	}
	return integrationService(t, db), db, secret
}

func billingIntegrationCall(s *Service, secret, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+secret)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestIntegrationGatewayServiceTier(t *testing.T) {
	seen := make(chan string, 8)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		seen <- r.URL.Path + ":" + string(payload["service_tier"])
		if r.URL.Path == "/v1/responses" && string(payload["stream"]) == "true" {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, `data: {"type":"response.completed","response":{"service_tier":"fast","usage":{"input_tokens":100,"output_tokens":50}}}`+"\n\n")
			return
		}
		if r.URL.Path == "/v1/responses" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)
	}))
	defer upstream.Close()
	s, db, secret := billingIntegrationFixture(t, upstream.URL)
	if _, err := db.Exec(t.Context(), `update channels set upstream_format='openai' where name='billing';
		update pricing_rules set dimension_prices='{"service_tiers":{"fast":{"input_per_million":5,"output_per_million":10}}}' where model='claude-model'`); err != nil {
		t.Fatal(err)
	}
	holds := make(map[string]string)
	for _, test := range []struct{ path, body, override, upstream, tier, cost string }{
		{"/v1/responses", `{"model":"claude-model","input":"hi","service_tier":"priority"}`, "", `/v1/responses:,/v1/chat/completions:`, "", "0.00020000"},
		{"/v1/chat/completions", `{"model":"claude-model","messages":[],"service_tier":"fast"}`, "", `/v1/chat/completions:"fast"`, "fast", "0.00100000"},
		{"/v1/chat/completions", `{"model":"claude-model","messages":[],"service_tier":"auto"}`, "", `/v1/chat/completions:"auto"`, "", "0.00020000"},
		{"/v1/chat/completions", `{"model":"claude-model","messages":[]}`, "fast", `/v1/chat/completions:"fast"`, "", "0.00020000"},
		{"/v1/chat/completions", `{"model":"claude-model","messages":[]}`, "", `/v1/chat/completions:`, "", "0.00020000"},
		{"/v1/responses", `{"model":"claude-model","input":"hi","service_tier":"flex"}`, "priority", `/v1/responses:"priority",/v1/chat/completions:"priority"`, "", "0.00020000"},
		{"/v1/responses", `{"model":"claude-model","input":"hi","stream":true}`, "fast", `/v1/responses:"fast"`, "", "0.00020000"},
		{"/v1/chat/completions", `{"model":"claude-model","messages":[],"service_tier":"fast"}`, "priority", `/v1/chat/completions:"priority"`, "fast", "0.00100000"},
	} {
		var overrides channelRequestOverrides
		if test.override != "" {
			overrides.Set = map[string]any{"service_tier": test.override}
		}
		if _, err := db.Exec(t.Context(), `update channels set request_overrides=$1 where name='billing'`, overrides); err != nil {
			t.Fatal(err)
		}
		s.channelCache.clear()
		r := billingIntegrationCall(s, secret, test.path, test.body)
		if r.Code != http.StatusOK {
			t.Fatalf("%s: status=%d body=%s", test.body, r.Code, r.Body)
		}
		var attempts []string
		for len(seen) > 0 {
			attempts = append(attempts, <-seen)
		}
		if got := strings.Join(attempts, ","); got != test.upstream {
			t.Fatalf("%s: upstream = %s, want %s", test.body, got, test.upstream)
		}
		var tier, cost, held string
		if err := db.QueryRow(t.Context(), `select coalesce(u.billing_snapshot->'pricing'->>'service_tier',''),u.cost::text,(-l.amount)::text
			from usage_records u join wallet_ledger l using(request_id) where u.request_id=$1 and l.kind='reservation'`, r.Header().Get("X-Request-ID")).Scan(&tier, &cost, &held); err != nil {
			t.Fatal(err)
		}
		if previous, ok := holds[test.body]; ok && held != previous {
			t.Fatalf("%s: channel override changed reservation from %s to %s", test.body, previous, held)
		}
		holds[test.body] = held
		if tier != test.tier || cost != test.cost {
			t.Fatalf("%s: billed tier=%q cost=%s, want tier=%q cost=%s", test.body, tier, cost, test.tier, test.cost)
		}
	}
}

func TestIntegrationImageBillingWithoutTokenUsage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/generations" {
			t.Errorf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"b64_json":"fake-image"}]}`)
	}))
	defer upstream.Close()
	s, db, secret := billingIntegrationFixture(t, upstream.URL)
	r := billingIntegrationCall(s, secret, "/v1/images/generations", `{"model":"image-model","prompt":"test","n":2,"size":"1024x1024","quality":"hd"}`)
	if r.Code != 200 {
		t.Fatalf("status=%d body=%s", r.Code, r.Body.String())
	}
	var cost string
	var raw []byte
	if err := db.QueryRow(context.Background(), `select cost::text,billing_snapshot from usage_records where request_id=$1`, r.Header().Get("X-Request-ID")).Scan(&cost, &raw); err != nil {
		t.Fatal(err)
	}
	var snapshot BillingSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	if cost != "0.25000000" || snapshot.Usage.ImageCount != 1 || snapshot.Usage.UsageSource != "response_count" || snapshot.Pricing.BillingMode != "image" {
		t.Fatalf("cost=%s snapshot=%s", cost, raw)
	}
	if got, err := snapshot.Recompute(); err != nil || got != cost {
		t.Fatalf("recompute=%s err=%v", got, err)
	}
	var reserved string
	if err := db.QueryRow(context.Background(), `select reserved::text from user_wallets where user_id=(select user_id from usage_records where request_id=$1)`, r.Header().Get("X-Request-ID")).Scan(&reserved); err != nil || reserved != cost {
		t.Fatalf("reserved=%s err=%v", reserved, err)
	}
	if _, err := db.Exec(context.Background(), `update pricing_rules set dimension_prices='{}' where model='image-model'`); err != nil {
		t.Fatal(err)
	}
	s.pricingCache.clear()
	r = billingIntegrationCall(s, secret, "/v1/images/generations", `{"model":"image-model","prompt":"test","size":"1024x1024","quality":"hd"}`)
	if r.Code != 402 || !strings.Contains(r.Body.String(), "pricing_unavailable") {
		t.Fatalf("unpriced image status=%d body=%s", r.Code, r.Body.String())
	}
}

func TestIntegrationBillingSubscriptionFacts(t *testing.T) {
	s, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
	var key keyContext
	if err := db.QueryRow(context.Background(), `select user_id::text,id::text from api_keys limit 1`).Scan(&key.userID, &key.keyID); err != nil {
		t.Fatal(err)
	}
	var productID, tierID, subID string
	if err := db.QueryRow(context.Background(), `insert into subscriptions(id,name) values(gen_random_uuid(),'billing-test') returning id::text`).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(context.Background(), `insert into subscription_tiers(id,subscription_id,level,name) values(gen_random_uuid(),$1,1,'') returning id::text`, productID).Scan(&tierID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(context.Background(), `insert into user_subscriptions(id,user_id,tier_id,status,current_period_start,current_period_end,remaining_requests,remaining_credit,billing_period) values(gen_random_uuid(),$1,$2,'active',now(),now()+interval '1 month',10,10,'month') returning id::text`, key.userID, tierID).Scan(&subID); err != nil {
		t.Fatal(err)
	}
	pricing := pricingRule{found: true, input: 1, multiplier: 1, exchangeRate: 1}
	for _, test := range []struct {
		name  string
		facts UsageFacts
	}{
		{"priced", UsageFacts{InputTokens: 1000000, UsageSource: "upstream"}},
		{"unpriced", UsageFacts{ToolCalls: 1, UsageSource: "upstream"}},
		{"missing", UsageFacts{UsageSource: "missing"}},
	} {
		ctx := context.WithValue(context.Background(), requestIDKey{}, "sub-"+test.name)
		ctx = context.WithValue(ctx, subscriptionCoveredKey{}, subscriptionAccess{Covered: true, SubscriptionID: subID})
		s.logRequest(ctx, key, 0, "", "claude-model", 200, 0, 0, 0, 0, "", "")
		for i := 0; i < 2; i++ {
			s.settleSubscriptionFacts(ctx, key, "claude-model", test.facts, pricing, 1)
		}
		var factsMatch bool
		if err := db.QueryRow(ctx, `select usage_facts=billing_snapshot->'usage' from usage_records where request_id=$1`, requestID(ctx)).Scan(&factsMatch); err != nil || !factsMatch {
			t.Fatalf("subscription %s: facts match=%v err=%v", test.name, factsMatch, err)
		}
	}
	var remaining int
	var credit string
	if err := db.QueryRow(context.Background(), `select remaining_requests,remaining_credit::text from user_subscriptions where id=$1`, subID).Scan(&remaining, &credit); err != nil || remaining != 7 || credit != "9.00000000" {
		t.Fatalf("remaining=%d credit=%s err=%v", remaining, credit, err)
	}
}

func TestIntegrationBillingReconcileConcurrentAndCaps(t *testing.T) {
	for _, test := range []struct {
		name          string
		balance, held float64
		want, status  string
	}{
		{"full", 10, 0.25, "1.00000000", "settled"},
		{"cap", 0.5, 0.25, "0.25000000", "hold_capped"},
		{"zero-hold", 0, 0, "0.00000000", "settlement_failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			s, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
			var key keyContext
			if err := db.QueryRow(context.Background(), `select user_id::text,id::text from api_keys limit 1`).Scan(&key.userID, &key.keyID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(context.Background(), `update user_wallets set balance=$1 where user_id=$2`, test.balance, key.userID); err != nil {
				t.Fatal(err)
			}
			ctx := context.WithValue(context.Background(), requestIDKey{}, "reconcile-"+test.name)
			s.logRequest(ctx, key, 0, "", "claude-model", 200, 1000000, 0, 1000000, 0, "", "")
			held, err := s.reserveAmount(ctx, key, "claude-model", test.held)
			if err != nil {
				t.Fatal(err)
			}
			pricing := pricingRule{found: true, input: 1, multiplier: 1, exchangeRate: 1}
			facts := UsageFacts{InputTokens: 1000000, UsageSource: "upstream"}
			if test.name == "full" {
				bill, _ := calculateBill(facts, pricing, 1)
				bill.Status = "settlement_failed"
				s.recordUnsettledUsage(ctx, key, "claude-model", bill)
			}
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() { defer wg.Done(); s.settleUsageFacts(ctx, key, held, "claude-model", facts, pricing, 1) }()
			}
			wg.Wait()
			s.releaseReservation(ctx, key, held)
			var raw []byte
			var cost, reserved string
			if err := db.QueryRow(context.Background(), `select cost::text,billing_snapshot from usage_records where request_id=$1`, requestID(ctx)).Scan(&cost, &raw); err != nil {
				t.Fatal(err)
			}
			var snapshot BillingSnapshot
			if err := json.Unmarshal(raw, &snapshot); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow(context.Background(), `select reserved::text from user_wallets where user_id=$1`, key.userID).Scan(&reserved); err != nil {
				t.Fatal(err)
			}
			if cost != test.want || reserved != test.want || snapshot.Status != test.status || snapshot.ComputedAmount != "1.00000000" {
				t.Fatalf("cost=%s reserved=%s snapshot=%s", cost, reserved, raw)
			}
		})
	}
}

func TestIntegrationBatchedWalletRecovery(t *testing.T) {
	s, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
	s.settlementSlots = make(chan struct{}, 1)
	var key keyContext
	if err := db.QueryRow(t.Context(), `select user_id::text,id::text from api_keys limit 1`).Scan(&key.userID, &key.keyID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(t.Context(), `alter table wallet_settlements add constraint test_reject_one check (request_id <> 'failed-charge')`); err != nil {
		t.Fatal(err)
	}
	price := pricingRule{found: true, input: 1, multiplier: 1, exchangeRate: 1}
	facts := UsageFacts{InputTokens: 1000000, UsageSource: "upstream"}
	for _, id := range []string{"failed-charge", "replayed-charge"} {
		ctx := context.WithValue(t.Context(), requestIDKey{}, id)
		held, err := s.reserveAmount(ctx, key, "claude-model", 2)
		if err != nil {
			t.Fatal(err)
		}
		entry := newRequestLogWrite(ctx, key, 0, "", "claude-model", 200, 1000000, 0, 1000000, time.Second, "", "", nil)
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		left := s.settleWalletUsage(cancelled, key, held, "claude-model", facts, price, 1, entry)
		s.releaseReservation(cancelled, key, left)
		wantStatus, wantCharges, wantReserved := "settlement_failed", 0, 0.0
		if id == "replayed-charge" {
			wantStatus, wantCharges, wantReserved = "settled", 1, 1
			if replay := s.settleWalletUsage(cancelled, key, held, "claude-model", facts, price, 1, entry); replay.amount != 0 {
				t.Fatalf("replay left an outstanding hold: %v", replay)
			}
		}
		if len(s.settlementSlots) != 0 {
			t.Fatalf("%s retained a settlement slot", id)
		}
		var status string
		var charges int
		var reserved float64
		if err := db.QueryRow(ctx, `select u.status,(select count(*) from wallet_ledger where request_id=l.request_id and kind='charge'),w.reserved
			from request_logs l join usage_records u using(request_id) join user_wallets w on w.user_id=l.user_id
			where l.request_id=$1 and u.usage_facts=u.billing_snapshot->'usage'`, id).Scan(&status, &charges, &reserved); err != nil || status != wantStatus || charges != wantCharges || reserved != wantReserved {
			t.Fatalf("%s status=%s charges=%d reserved=%v err=%v", id, status, charges, reserved, err)
		}
	}
}

func TestIntegrationGatewayHealthUpdates(t *testing.T) {
	s, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
	ctx := t.Context()
	var touch channelTouch
	if err := db.QueryRow(ctx, `insert into channel_api_keys(channel_id,key_encrypted,failure_count,last_error) select id,'fake',2,'failed' from channels where name='billing' returning channel_id,id`).Scan(&touch.channelID, &touch.keyID); err != nil {
		t.Fatal(err)
	}
	key := channelRouteKey{userID: "test", model: "m"}
	s.channelCache.store(key, []channel{{id: touch.channelID}})
	if err := s.refreshChannelHealth(ctx, touch); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.channelCache.lookup(key); !ok {
		t.Fatal("timestamp refresh invalidated cached routing")
	}
	var healthy bool
	if err := db.QueryRow(ctx, `select failure_count=0 and last_error is null and last_checked_at is not null from channel_api_keys where id=$1`, touch.keyID).Scan(&healthy); err != nil || !healthy {
		t.Fatalf("key health=%v: %v", healthy, err)
	}
	if _, err := db.Exec(ctx, `update channels set cooldown_until=now()+interval '30 seconds',failure_count=1 where id=$1`, touch.channelID); err != nil {
		t.Fatal(err)
	}
	if err := s.refreshChannelHealth(ctx, channelTouch{channelID: touch.channelID}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.channelCache.lookup(key); ok {
		t.Fatal("recovering a channel did not invalidate cached routing")
	}
}

func TestIntegrationGatewayAuditBatchFailure(t *testing.T) {
	_, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
	var rows [][]any
	for _, decision := range []string{"allow", "invalid", "block"} {
		id, err := randomID()
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, []any{id, decision, nil, nil, "m", "/v1/messages", decision, []string{}, 10, 5, "", ""})
	}
	writeContentAudits(t.Context(), db, rows)
	var count int
	if err := db.QueryRow(t.Context(), `select count(*) from request_content_audits where model='m' and decision in ('allow','block')`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("valid audits persisted=%d err=%v", count, err)
	}
}

func TestIntegrationGatewayAuditDrain(t *testing.T) {
	s, db, secret := billingIntegrationFixture(t, "http://127.0.0.1:1")
	key, err := s.loadAPIKeyContext(t.Context(), secret)
	if err != nil {
		t.Fatal(err)
	}
	result := contentPolicyResult{Decision: "allow", MatchedRuleIDs: []string{}, ContentHash: "test-hash", Excerpt: "hidden"}
	settings := contentPolicySettings{Enabled: true, StoreMode: "none"}
	for range 512 {
		ctx := context.WithValue(t.Context(), requestIDKey{}, randomIDString())
		s.recordContentAudit(ctx, key, "m", "/v1/messages", 10, result, settings)
	}
	s.background.close()
	var total, redacted int
	if err := db.QueryRow(t.Context(), `select count(*),count(*) filter (where content_hash='' and excerpt='') from request_content_audits where model='m'`).Scan(&total, &redacted); err != nil || total != 512 || redacted != total {
		t.Fatalf("drained=%d without content=%d err=%v", total, redacted, err)
	}
}

func TestIntegrationBillingPriceConfiguration(t *testing.T) {
	s, db, _ := billingIntegrationFixture(t, "http://127.0.0.1:1")
	var userID string
	if err := db.QueryRow(context.Background(), `select user_id::text from channels where name='billing'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		body          string
		status, count int
	}{
		{`{"model":"image-model","multiplier":1,"input_per_million":1,"output_per_million":2}`, 200, 1},
		{`{"model":"image-model","multiplier":1,"dimension_prices":null}`, 400, 1},
		{`{"model":"image-model","multiplier":1,"dimension_prices":{}}`, 200, 0},
		{`{"model":"image-model","multiplier":1,"dimension_prices":{"images":[{"size":"*","quality":"*","price":0.1}]}}`, 200, 1},
	} {
		r := httptest.NewRequest(http.MethodPost, "/admin/pricing", strings.NewReader(test.body))
		r = r.WithContext(context.WithValue(r.Context(), accountContextKey{}, accountContext{userID: userID}))
		w := httptest.NewRecorder()
		s.upsertPricing(w, r)
		if w.Code != test.status {
			t.Fatalf("status=%d want=%d body=%s", w.Code, test.status, w.Body.String())
		}
		if price := s.pricingFor(context.Background(), "image-model"); !price.found || len(price.dimensions.Images) != test.count {
			t.Fatalf("loaded pricing=%+v want images=%d", price, test.count)
		}
	}
}

func TestIntegrationCacheTTLBillingAndReplay(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"msg_test","type":"message","role":"assistant","model":"claude-model","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":10,"cache_read_input_tokens":20,"cache_creation_input_tokens":30,"cache_creation":{"ephemeral_5m_input_tokens":20,"ephemeral_1h_input_tokens":10},"output_tokens":5}}`)
	}))
	defer upstream.Close()
	s, db, secret := billingIntegrationFixture(t, upstream.URL)
	if _, err := db.Exec(context.Background(), `update channels set provider='anthropic',upstream_format='anthropic'`); err != nil {
		t.Fatal(err)
	}
	r := billingIntegrationCall(s, secret, "/v1/chat/completions", `{"model":"claude-model","messages":[{"role":"user","content":"test"}],"max_tokens":100}`)
	if r.Code != 200 {
		t.Fatalf("status=%d body=%s", r.Code, r.Body.String())
	}
	var cost, userID, keyID string
	var raw []byte
	if err := db.QueryRow(context.Background(), `select cost::text,billing_snapshot,user_id::text,api_key_id::text from usage_records where request_id=$1`, r.Header().Get("X-Request-ID")).Scan(&cost, &raw, &userID, &keyID); err != nil {
		t.Fatal(err)
	}
	var snapshot BillingSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	if cost != "0.00006700" || snapshot.Usage.InputTokens != 10 || snapshot.Usage.CacheReadTokens != 20 || snapshot.Usage.CacheWrite5mTokens != 20 || snapshot.Usage.CacheWrite1hTokens != 10 {
		t.Fatalf("cost=%s snapshot=%s", cost, raw)
	}
	if _, err := db.Exec(context.Background(), `update pricing_rules set input_per_million=900,dimension_prices='{}'`); err != nil {
		t.Fatal(err)
	}
	if got, err := snapshot.Recompute(); err != nil || got != cost {
		t.Fatalf("recompute=%s err=%v", got, err)
	}
	ctx := context.WithValue(context.Background(), requestIDKey{}, r.Header().Get("X-Request-ID"))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			held := s.settleUsageFacts(ctx, keyContext{userID: userID, keyID: keyID}, reservation{amount: 0.000067}, "claude-model", snapshot.Usage, pricingRule{found: true, input: 1, cachedInput: 0.1, output: 2, multiplier: 1, exchangeRate: 1, dimensions: snapshot.Pricing.DimensionPrices}, 1)
			if held.amount != 0 {
				t.Errorf("replayed settlement retained hold %v", held.amount)
			}
		}()
	}
	wg.Wait()
	var reserved string
	if err := db.QueryRow(context.Background(), `select reserved::text from user_wallets where user_id=$1`, userID).Scan(&reserved); err != nil || reserved != cost {
		t.Fatalf("replay reserved=%s err=%v", reserved, err)
	}
	var count int
	if err := db.QueryRow(context.Background(), `select count(*) from wallet_settlements where request_id=$1`, r.Header().Get("X-Request-ID")).Scan(&count); err != nil || count != 1 {
		t.Fatalf("settlements=%d err=%v", count, err)
	}
}
