package finance

import "testing"

func TestTransactionFilters(t *testing.T) {
	m := Month{Rows: []Transaction{
		{ID: "1", Kind: "withdrawal", Description: "Pranzo", SourceID: "a", Source: "Carta", DestinationID: "b", Destination: "Caffè", Currency: "EUR", CategoryID: "10", Date: "2026-03-16"},
		{ID: "2", Kind: "deposit", SourceID: "x", Source: "ACME", DestinationID: "a", Destination: "Carta", Currency: "EUR", Date: "2026-03-18"},
		{ID: "3", Kind: "transfer", SourceID: "a", Source: "Carta", DestinationID: "c", Destination: "Conto", Currency: "EUR", Date: "2026-03-11"},
		{ID: "4", Kind: "withdrawal", SourceID: "c", Source: "Conto", DestinationID: "b", Currency: "EUR", Date: "2026-03-12"},
		{ID: "5", Kind: "withdrawal", Currency: "USD", Date: "2026-03-19"},
		{ID: "6", Kind: "opening balance", Currency: "EUR", Date: "2026-03-10"},
	}}
	for _, tc := range []struct {
		filter Filter
		ids    string
	}{
		{Filter{}, "2143"}, {Filter{Account: "c"}, "43"}, {Filter{Category: "none", Kind: "withdrawal"}, "4"},
		{Filter{Kind: "transfer"}, "3"}, {Filter{Query: "PRANZO"}, "1"}, {Filter{Query: "caffè"}, "1"}, {Filter{Query: "acme"}, "2"},
		{Filter{Merchant: "b"}, "14"}, {Filter{From: "2026-03-12", To: "2026-03-16"}, "14"},
		{Filter{Category: "10", Account: "a", Kind: "withdrawal", Query: "caffè"}, "1"},
		{Filter{Category: "10", Account: "c"}, ""}, {Filter{Kind: "cashflow"}, "214"},
	} {
		got := ""
		for _, tx := range Transactions([]Month{m}, tc.filter) {
			got += tx.ID
		}
		if got != tc.ids {
			t.Errorf("%+v => %q, want %q", tc.filter, got, tc.ids)
		}
	}
	if m.Rows[0].ID != "1" {
		t.Error("sorted shared rows in place")
	}
}
