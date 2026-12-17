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

func TestDailySpending(t *testing.T) {
	months := sampleMonths()
	got := Daily(months)
	if len(got) != 31 || got[16].Day != 17 || *got[16].SpentCents != 138000 || *got[16].TypicalCents != 110000 || got[17].SpentCents != nil || *got[14].TypicalCents != 110000 || *got[30].TypicalCents != 165000 {
		t.Fatalf("curve: %+v", got)
	}
	if p := Daily(months[3:])[0]; p.TypicalCents != nil || p.SpentCents == nil || *p.SpentCents != 0 {
		t.Errorf("first day: %+v", p)
	}
	months[3] = period(2024, 2, 29, entry("withdrawal", 100))
	if curve := Daily(months); len(curve) != 29 || *curve[28].TypicalCents != 165000 {
		t.Errorf("February: %+v", curve)
	}
}

func TestCategoryComparison(t *testing.T) {
	months := sampleMonths()
	months[3].Rows = []Transaction{
		spent("2026-12-10", 150000, "a"), spent("2026-12-17", 1000, "a"),
		spent("2026-12-11", 5000, ""), entry("deposit", 240000), entry("transfer", 1000),
	}
	months[2].Rows = append(months[2].Rows, spent("2026-11-02", 20000, "c"))
	months[0].Rows = append(months[0].Rows, spent("2026-09-10", 30000, "c"))
	got := Categories(months, map[string]string{"a": "Casa", "b": "Bus", "c": "Cinema"})
	if len(got) != 4 || got[0].ID != "a" || got[0].Name != "Casa" || got[0].Count != 2 || got[0].Cents != 151000 || *got[0].TypicalCents != 110000 || len(got[0].History) != 4 || *got[0].History[1] != 1000000 || got[1].Name != "Senza categoria" || got[1].Cents != 5000 {
		t.Fatalf("categories: %+v", got)
	}
	var total int64
	for _, c := range got {
		total += c.Cents
		if c.ID == "c" && (c.Cents != 0 || *c.TypicalCents != 20000) {
			t.Errorf("dropped spending: %+v", c)
		}
	}
	if total != months[3].Flow().ExpenseCents {
		t.Fatalf("total: %d", total)
	}
	months[0].Rows = nil
	if c := Categories(months, nil)[0]; c.TypicalCents != nil || c.History[0] != nil || c.Name == "" {
		t.Errorf("missing history: %+v", c)
	}
}

func TestMerchants(t *testing.T) {
	m := Month{Rows: []Transaction{
		{DestinationID: "3", Destination: "Conad", Kind: "withdrawal", Currency: "EUR", Cents: 4000},
		{DestinationID: "4", Destination: "Coop", Kind: "withdrawal", Currency: "EUR", Cents: 3000},
		{DestinationID: "4", Destination: "Coop", Kind: "withdrawal", Currency: "EUR", Cents: 2500},
		entry("deposit", 1200), entry("transfer", 5000),
	}}
	got := m.Merchants()
	if len(got) != 2 || got[0] != (Total{ID: "4", Name: "Coop", Cents: 5500, Count: 2}) || got[1].Name != "Conad" {
		t.Fatalf("merchants: %+v", got)
	}
}

func TestNetWorth(t *testing.T) {
	m := period(2026, 1, 31, entry("transfer", 100000))
	m.Accounts = []Account{
		{ID: "a", Name: "Banca", Currency: "EUR", Cents: 230000},
		{ID: "b", Name: "Mutuo", Currency: "EUR", Cents: -140000, Liability: true},
		{ID: "c", Name: "Contanti", Currency: "EUR", Cents: 5000},
		{ID: "d", Name: "Estero", Currency: "GBP", Cents: 4000},
	}
	v := m.Balance()
	if v == nil || v.AsOf != "2026-01-31" || v.AssetsCents != 235000 || v.LiabilitiesCents != -140000 || v.NetCents != 95000 || len(v.Accounts) != 3 || v.Accounts[1].ID != "b" {
		t.Fatalf("balance: %+v", v)
	}
	m.Accounts[0].Cents -= 100000
	m.Accounts[2].Cents += 100000
	if m.Balance().NetCents != 95000 {
		t.Error("transfer changed net worth")
	}
	m.Accounts = m.Accounts[3:]
	if m.Balance() != nil {
		t.Error("no euro balance should not display zero")
	}
}
