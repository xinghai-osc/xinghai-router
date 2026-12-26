package app

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func gatewayBenchmarkService(b *testing.B) *Service {
	b.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		b.Skip("set TEST_DATABASE_URL to a PostgreSQL test URL with CREATEDB")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Query().Has("dbname") || u.Query().Has("database") {
		b.Fatal("TEST_DATABASE_URL must use postgres:// with a database path")
	}
	ctx := b.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { admin.Close(context.Background()) })
	database := fmt.Sprintf("gateway_bench_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{database}.Sanitize()
	if _, err := admin.Exec(ctx, "create database "+quoted+" template template0"); err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "drop database "+quoted); err != nil {
			b.Error(err)
		}
	})
	u.Path = "/" + database
	s, err := New(ctx, Config{
		DatabaseURL: u.String(), DBMaxConns: 16, EncryptionKey: "gateway-benchmark-test-only-key",
		ConversationCacheDir: b.TempDir(), LocalPromptCache: true, RateLimitPerMinute: 1_000_000,
	})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.Close)
	return s
}

func BenchmarkGatewayConcurrentStream(b *testing.B) {
	benchmarkGatewayStreamClients(b, 256)
}

func BenchmarkGatewaySharedWalletStream(b *testing.B) {
	benchmarkGatewayStreamClients(b, 1)
}

func benchmarkGatewayStreamClients(b *testing.B, wallets int) {
	const maxClients = 256
	const tokens = 128
	s := gatewayBenchmarkService(b)
	var events strings.Builder
	for i := range tokens {
		fmt.Fprintf(&events, `data: {"id":"chunk","model":"bench","choices":[{"delta":{"content":"%d"},"finish_reason":null}],"usage":null}`+"\n\n", i)
	}
	fmt.Fprintf(&events, `data: {"choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":40,"completion_tokens":%d}}`+"\n\ndata: [DONE]\n\n", tokens)
	stream := events.String()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, stream)
	}))
	b.Cleanup(upstream.Close)
	ctx := b.Context()
	if _, err := s.db.Exec(ctx, `insert into pricing_rules(id,model,input_per_million,output_per_million) values(gen_random_uuid(),'bench',1,1)`); err != nil {
		b.Fatal(err)
	}
	keys := make([]string, wallets)
	for i := range keys {
		keys[i] = fmt.Sprintf("sk-xh-bench-%d", i)
		var uid string
		if err := s.db.QueryRow(ctx, `insert into users(email,name) values($1,$2) returning id`, fmt.Sprintf("bench-%d@example.test", i), fmt.Sprintf("bench-%d", i)).Scan(&uid); err != nil {
			b.Fatal(err)
		}
		if _, err := s.db.Exec(ctx, `with wallet as (insert into user_wallets(user_id,balance) values($1,100000)),
			channel as (insert into channels(name,base_url,api_key,models,provider,user_id) values($2,$3,'fake-key','["bench"]','openai',$1))
			insert into api_keys(id,user_id,name,key_prefix,secret_hash) values(gen_random_uuid(),$1,'benchmark','sk-xh-bench-',$4)`, uid, keys[i], upstream.URL, hashSecret(keys[i])); err != nil {
			b.Fatal(err)
		}
	}
	server := httptest.NewServer(s.Handler())
	b.Cleanup(server.Close)
	client := server.Client()
	client.Timeout = 30 * time.Second
	client.Transport.(*http.Transport).MaxIdleConnsPerHost = maxClients
	body := `{"model":"bench","stream":true,"max_tokens":128,"messages":[{"role":"user","content":"hello"},{"role":"assistant","content":"` + strings.Repeat("word ", 3200) + `"},{"role":"user","content":"continue"}]}`
	call := func(key string) (time.Duration, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		reader := bufio.NewReader(resp.Body)
		line, err := reader.ReadSlice('\n')
		first := time.Since(start)
		if err != nil || resp.StatusCode != 200 || !bytes.Contains(line, []byte(`"content":"0"`)) {
			return 0, fmt.Errorf("status=%d first text missing: %v", resp.StatusCode, err)
		}
		n, err := io.Copy(io.Discard, reader)
		if err != nil || int(n)+len(line) != len(stream) {
			return 0, fmt.Errorf("incomplete stream: %v", err)
		}
		return first, nil
	}
	for _, key := range keys {
		if _, err := call(key); err != nil {
			b.Fatal(err)
		}
	}
	expected := len(keys)
	for _, workers := range []int{64, maxClients} {
		b.Run(fmt.Sprintf("%dClients", workers), func(b *testing.B) {
			first := make([]time.Duration, b.N)
			completed := make([]time.Duration, b.N)
			var wg sync.WaitGroup
			poolBefore := s.db.Stat()
			b.ResetTimer()
			for i := range workers {
				key := keys[i%len(keys)]
				wg.Go(func() {
					for j := i; j < b.N; j += workers {
						start := time.Now()
						ttft, err := call(key)
						if err != nil {
							b.Error(err)
							return
						}
						first[j] = ttft
						completed[j] = time.Since(start)
					}
				})
			}
			wg.Wait()
			b.StopTimer()
			poolAfter := s.db.Stat()
			expected += b.N
			slices.Sort(first)
			slices.Sort(completed)
			b.ReportMetric(float64(first[b.N/2])/1e6, "ms/p50-TTFT")
			b.ReportMetric(float64(first[b.N*95/100])/1e6, "ms/p95-TTFT")
			b.ReportMetric(float64(completed[b.N*95/100])/1e6, "ms/p95-complete")
			b.ReportMetric(float64(b.N)/b.Elapsed().Minutes(), "req/min")
			b.ReportMetric(float64(b.N*tokens)/b.Elapsed().Seconds(), "tokens/s")
			b.ReportMetric(float64(poolAfter.AcquireCount()-poolBefore.AcquireCount())/float64(b.N), "pool-acquires/req")
			b.ReportMetric(float64(poolAfter.AcquireDuration()-poolBefore.AcquireDuration())/1e6/float64(b.N), "ms/pool-acquire-per-req")
		})
	}
	s.background.close()
	var logs, settled int
	if err := s.db.QueryRow(ctx, `select count(*), count(*) filter (where u.status='settled' and u.completion_tokens=$1 and l.first_token_ms is not null
		and u.usage_facts = u.billing_snapshot->'usage' and u.cost = (40+$1)::numeric/1000000
		and w.user_id=l.user_id and w.amount=u.cost and charge.kind='charge' and charge.amount=-u.cost)
		from request_logs l left join usage_records u using(request_id) left join wallet_settlements w using(request_id)
		left join wallet_ledger charge on charge.id=w.ledger_id where l.model='bench'`, tokens).Scan(&logs, &settled); err != nil || logs != settled || logs != expected {
		b.Fatalf("logs=%d settled=%d expected=%d: %v", logs, settled, expected, err)
	}
	var mismatches int
	if err := s.db.QueryRow(ctx, `select count(*) from user_wallets w join (
		select user_id,sum(amount) as pending from wallet_settlements where status='pending' group by user_id
	) p using(user_id) where w.reserved<>p.pending`).Scan(&mismatches); err != nil || mismatches != 0 {
		b.Fatalf("wallet mismatches=%d: %v", mismatches, err)
	}
	var audits int
	if err := s.db.QueryRow(ctx, `select count(*) from request_content_audits where model='bench'`).Scan(&audits); err != nil {
		b.Fatal(err)
	}
	b.Logf("logs=%d settled=%d audits=%d", logs, settled, audits)
}
