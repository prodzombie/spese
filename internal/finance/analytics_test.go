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

func period(year, month, day int, rows ...Transaction) Month {
	m := Month{Through: time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), Rows: rows}
	for i := range m.Rows {
		if m.Rows[i].Date == "" {
			m.Rows[i].Date = m.Through.Format(time.DateOnly)
		}
	}
	return m
}

func spent(date string, value int64, category string) Transaction {
	row := entry("withdrawal", value)
	row.Date = date
	row.CategoryID = category
	return row
}

func sampleMonths() []Month {
	return []Month{
		period(2026, 9, 30, spent("2026-09-11", 110000, "a"), spent("2026-09-18", 38000, "a")),
		period(2026, 10, 31, spent("2026-10-17", 100000, "a"), spent("2026-10-31", 900000, "a")),
		period(2026, 11, 30, spent("2026-11-15", 130000, "a"), spent("2026-11-25", 35000, "b")),
		period(2026, 12, 17, entry("deposit", 240000), entry("withdrawal", 138000), entry("transfer", 100000)),
	}
}

func TestMonthEndMargin(t *testing.T) {
	months := sampleMonths()
	got := Forecast(months)
	if got == nil || got.ToDateCents != 110000 || got.TypicalCents != 165000 || got.RemainingCents != 38000 || got.MarginCents != 64000 || len(got.Samples) != 3 || got.Samples[1].Month != "2026-10" || got.Samples[1].RemainingCents != 900000 || got.Samples[1].ToDateCents != 100000 {
		t.Fatalf("forecast: %+v", got)
	}
	if Forecast(months[1:]) != nil {
		t.Error("short history")
	}
	months[1].Rows = nil
	if Forecast(months) != nil {
		t.Error("missing month")
	}
}

func TestLeapDay(t *testing.T) {
	months := []Month{
		period(2023, 11, 30, entry("withdrawal", 2100)),
		period(2023, 12, 31, entry("withdrawal", 5000)),
		period(2024, 1, 31, entry("withdrawal", 4000)),
		period(2024, 2, 28, entry("withdrawal", 2999)),
	}
	if e := Forecast(months); e.RemainingCents != 4000 {
		t.Errorf("February 28: %+v", e)
	}
	months[3].Through = months[3].Through.AddDate(0, 0, 1)
	if e := Forecast(months); e.RemainingCents != 0 || e.ToDateCents != 4000 || e.MarginCents != -2999 {
		t.Errorf("February 29: %+v", e)
	}
}
