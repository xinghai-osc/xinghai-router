package app

import (
	"math/big"
	"strconv"
	"testing"
	"time"
)

func TestCalculateBillExactTokenAmounts(t *testing.T) {
	decimal := func(value float64) *big.Rat {
		r, ok := new(big.Rat).SetString(strconv.FormatFloat(value, 'f', -1, 64))
		if !ok {
			t.Fatal(value)
		}
		return r
	}
	rates := []float64{0, 1, 2, 0.005, 0.014999999999999998, 2e-18, 12.3456789, maxPricingRate}
	for i, input := range rates {
		for j, output := range rates {
			p := billingTestPricing()
			p.input, p.output = input, output
			p.exchangeRate, p.multiplier = []float64{1, 7.2}[i%2], []float64{1, 0, 0.85}[j%3]
			group := []float64{1, 1.25}[(i+j)%2]
			facts := UsageFacts{InputTokens: int64(j * 1447), OutputTokens: int64(i * 197), CacheReadTokens: int64(i + j)}
			total := new(big.Rat)
			for _, term := range []struct {
				count int64
				rate  float64
			}{{facts.InputTokens, p.input}, {facts.OutputTokens, p.output}, {facts.CacheReadTokens, p.cachedInput}} {
				total.Add(total, new(big.Rat).Mul(big.NewRat(term.count, 1_000_000), decimal(term.rate)))
			}
			for _, factor := range []float64{p.exchangeRate, p.multiplier, group} {
				total.Mul(total, decimal(factor))
			}
			total.Mul(total, big.NewRat(100_000_000, 1)).Add(total, big.NewRat(1, 2))
			units := new(big.Int).Quo(total.Num(), total.Denom())
			want := new(big.Rat).SetFrac(units, big.NewInt(100_000_000)).FloatString(billingScale)
			bill, err := calculateBill(facts, p, group)
			if err != nil || bill.Amount != want || bill.ComputedAmount != want {
				t.Fatalf("rates %v/%v: got %q, %v; want %q", input, output, bill.Amount, err, want)
			}
		}
	}
}

func TestCalculateBillNumericLimitAfterRounding(t *testing.T) {
	p := billingTestPricing()
	p.input = 1_000_000
	facts := UsageFacts{InputTokens: 999_999_999_999, OutputTokens: 1}
	p.output = 999_999.9949
	bill, err := calculateBill(facts, p, 1)
	if err != nil || bill.Amount != "999999999999.99999999" {
		t.Fatalf("below rounding threshold: %q, %v", bill.Amount, err)
	}
	p.output = 999_999.995
	bill, err = calculateBill(facts, p, 1)
	if err == nil || err.Error() != "billing amount exceeds numeric(20,8)" || bill.Status != "unpriced" || bill.Amount != "0.00000000" || bill.Usage.PricingVersion == "" {
		t.Fatalf("rounded overflow: %+v, %v", bill, err)
	}
}

func TestCalculateBillFreeStillValidatesTariffs(t *testing.T) {
	p := freezePricing(billingTestPricing(), time.Now())
	p.dimensions.CacheWritePerMillion = billingTestRate(3)
	bill, err := calculateBill(UsageFacts{ToolCalls: 1}, p, 0)
	if err == nil || bill.Error != "tool_per_call is not configured" || bill.Status != "unpriced" || bill.Usage.PricingVersion == "" {
		t.Fatalf("missing tariff: %+v, %v", bill, err)
	}
	*p.dimensions.CacheWritePerMillion = -1
	if *bill.Pricing.DimensionPrices.CacheWritePerMillion != 3 {
		t.Fatal("failed snapshot shares rates with pricing rule")
	}
	if _, err := bill.Recompute(); err == nil || err.Error() != bill.Error {
		t.Fatalf("replay missing tariff: %v", err)
	}
	if _, err := calculateBill(UsageFacts{}, p, 0); err == nil || err.Error() != "invalid cache_write_per_million" {
		t.Fatalf("unused tariff: %v", err)
	}
}

func BenchmarkCalculateBill(b *testing.B) {
	base := billingTestPricing()
	cached := base
	cached.input, cached.cachedInput, cached.output = 2.5, 0.25, 12.5
	cached.currency, cached.exchangeRate, cached.multiplier = "USD", 7.2, 1.1
	cached.dimensions.CacheWrite5mPerMillion = billingTestRate(3.125)
	for _, test := range []struct {
		name    string
		pricing pricingRule
		usage   UsageFacts
		group   float64
	}{
		{"Preflight", base, UsageFacts{}, 1},
		{"Reservation", base, UsageFacts{InputTokens: 4096, OutputTokens: 2048, UsageSource: "request_estimate"}, 1},
		{"CachedSettlement", cached, UsageFacts{InputTokens: 1301, OutputTokens: 701, CacheReadTokens: 21092, CacheWriteTokens: 150, CacheWrite5mTokens: 150}, 0.85},
	} {
		b.Run(test.name, func(b *testing.B) {
			pricing := freezePricing(test.pricing, time.Now())
			b.ReportAllocs()
			for b.Loop() {
				if _, err := calculateBill(test.usage, pricing, test.group); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
