package finance

import (
	"math"
	"testing"
)

func TestOutlierThreshold(t *testing.T) {
	for _, tc := range []struct {
		name    string
		amounts []int64
		want    int64
	}{
		// Q1 = 2000, Q3 = 6001. The first cent above the fence is 12003.
		{"fractional cent", []int64{80000, 2000, 1000, 900000, 4000, 2000, 6001, 3000}, 12002},
		{"sparse history", []int64{1000, 2000, 2000, 3000, 4000, 6001, 900000}, math.MaxInt64},
		{"equal quartiles", []int64{2000, 2000, 2000, 2000, 2000, 2000, 2000, 900000}, 2000},
		{"beyond int64", []int64{1, 1, 1, 1, 1, 1 << 62, 1 << 62, 1 << 62}, math.MaxInt64},
	} {
		history := make([]Month, 3)
		history[0].Rows = []Transaction{
			entry("deposit", 300000), entry("transfer", 100000),
			entry("withdrawal", 0), entry("withdrawal", -1),
			{Kind: "withdrawal", Currency: "USD", Cents: 500000},
		}
		for i, cents := range tc.amounts {
			m := &history[i%3]
			m.Rows = append(m.Rows, entry("withdrawal", cents))
		}
		if got := outlierThreshold(history); got != tc.want {
			t.Errorf("%s: threshold = %d, want %d", tc.name, got, tc.want)
		}
	}
}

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

func TestMarginExcludesLargeOneOffs(t *testing.T) {
	months := []Month{
		period(2026, 9, 30, payment("2026-09-20", 80000, "bank"), entry("withdrawal", 3000),
			payment("2026-09-25", 500000, "venue")),
		period(2026, 10, 31, payment("2026-10-20", 80000, "bank"), entry("withdrawal", 4000),
			payment("2026-10-25", 800000, "bank")),
		period(2026, 11, 30, payment("2026-11-20", 80000, "bank"), entry("withdrawal", 5000)),
		period(2026, 12, 17, entry("deposit", 300000), payment("2026-12-17", 150000, "shop")),
	}
	// Earlier purchases establish usual amounts even late in the month.
	for i := range months[:3] {
		m := &months[i]
		for _, cents := range []int64{1000, 2000, 3000, 4000} {
			m.Rows = append(m.Rows, payment(m.Through.Format("2006-01")+"-17", cents, "market"))
		}
	}

	got := Forecast(months)
	// Actual savings of €1,500 minus the median of €830, €840 and €850.
	if got == nil || got.RemainingCents != 84000 || got.MarginCents != 66000 {
		t.Fatalf("forecast: %+v", got)
	}
	if got.ToDateCents != 10000 || got.TypicalCents != 593000 ||
		got.Samples[0].RemainingCents != 583000 || got.Samples[1].RemainingCents != 884000 {
		t.Errorf("historical spending changed: %+v", got)
	}
}
