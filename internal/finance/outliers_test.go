package finance

import "testing"

func payment(date string, cents int64, payee string) Transaction {
	row := spent(date, cents, "")
	row.DestinationID = payee
	return row
}

func TestRecurringWithdrawal(t *testing.T) {
	history := []Month{
		period(2026, 9, 30, payment("2026-09-10", 80000, "bank"), payment("2026-09-11", 80000, "")),
		period(2026, 10, 31, payment("2026-10-25", 800000, "other"),
			Transaction{Kind: "deposit", Currency: "EUR", DestinationID: "shop", Cents: 80000},
			Transaction{Kind: "withdrawal", Currency: "USD", DestinationID: "shop", Cents: 80000}),
		period(2026, 11, 30, payment("2026-11-18", 80000, "venue")),
	}
	for _, tc := range []struct {
		name, payee string
		cents       int64
		want        bool
	}{
		{"same instalment", "bank", 80000, true},
		{"twenty percent higher", "bank", 96000, true},
		{"one cent over", "bank", 96001, false},
		{"smaller instalment", "bank", 75000, true},
		{"lump sum at the same bank", "bank", 800000, false},
		{"same month only", "venue", 80000, false},
		{"unknown payees", "", 80000, false},
		{"no matching euro withdrawal", "shop", 80000, false},
	} {
		row := payment("2026-11-20", tc.cents, tc.payee)
		if got := row.recurs(history, 2); got != tc.want {
			t.Errorf("%s: recurs = %v, want %v", tc.name, got, tc.want)
		}
	}
}
