package finance

import (
	"testing"
	"time"
)

func entry(kind string, cents int64) Transaction {
	return Transaction{Kind: kind, Currency: "EUR", Cents: cents}
}

func TestCashFlow(t *testing.T) {
	for _, tc := range []struct {
		name           string
		rows           []Transaction
		in, out, saved int64
		rate           float64
	}{
		{"monthly", []Transaction{entry("deposit", 240000), entry("withdrawal", 100000), entry("withdrawal", 38000), entry("transfer", 100000), entry("opening balance", 50000), entry("reconciliation", 1640), {Kind: "deposit", Currency: "USD", Cents: 2100}}, 240000, 138000, 102000, 42.5},
		{"negative savings", []Transaction{entry("deposit", 200), entry("withdrawal", 250)}, 200, 250, -50, -25},
		{"no income", []Transaction{entry("withdrawal", 5500)}, 0, 5500, -5500, 0},
		{"empty", nil, 0, 0, 0, 0},
	} {
		got := Month{Through: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Rows: tc.rows}.Flow()
		if got.Month != "2026-01" || got.IncomeCents != tc.in || got.ExpenseCents != tc.out || got.SavingsCents != tc.saved || (tc.in == 0) != (got.Rate == nil) || got.Rate != nil && *got.Rate != tc.rate {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
}
