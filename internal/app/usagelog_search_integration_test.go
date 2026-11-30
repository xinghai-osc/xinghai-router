package app

import (
	"context"
	"fmt"
	"net/url"
	"testing"
)

func TestUsageLogSearchModelCardinalityAndPrefix(t *testing.T) {
	f := newUsageRatesFixture(t)
	ctx := context.Background()
	for i, model := range []string{`AcMe_100%\x`, `acme_100%\xyz`, "acmeX100qq", "模型-甲"} {
		row := f.record(fmt.Sprintf("case-%d", i))
		row.model = model
		f.insert(t, row)
	}
	check := func(key, value string, want int) {
		t.Helper()
		q := url.Values{key: {value}}
		logs := fetchUsageRates(t, f.s.listUsageLogs, q, accountContext{})
		assertUsageRatesNumbers(t, logs, map[string]float64{"total": float64(want)})
		stats := fetchUsageRates(t, f.s.usageStats, q, accountContext{})
		assertUsageRatesNumbers(t, stats, map[string]float64{"total_requests": float64(want)})
	}
	check("model", `ME_100%\X`, 2)
	check("model", "模型", 1)
	check("model", "absent", 0)
	check("request_id", "case-", 4)
	check("request_id", "CASE-", 0)
	check("request_id", "case_1", 1)
	check("request_id", `case\_1`, 0)
	_, err := f.s.db.Exec(ctx, `insert into request_logs(id,request_id,model,status_code,duration_ms,created_at) select gen_random_uuid(),'extra-'||i,'model-'||i,200,1,$1 from generate_series(1,$2::int) i`, f.start, usageModelSearchLimit)
	if err != nil {
		t.Fatal(err)
	}
	check("model", "模型", 1)
	check("model", "model-", usageModelSearchLimit)
}
