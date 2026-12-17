package finance

import (
	"cmp"
	"slices"
	"strings"
)

type Filter struct {
	From, To, Kind, Query, Category, Account, Merchant, Journal string
}

func (f Filter) matches(t Transaction) bool {
	if t.Currency != "EUR" || (t.Kind != "withdrawal" && t.Kind != "deposit" && t.Kind != "transfer") {
		return false
	}
	if f.Journal != "" && t.ID != f.Journal {
		return false
	}
	if t.Date < f.From || (f.To != "" && t.Date > f.To) {
		return false
	}
	if f.Kind != "" && t.Kind != f.Kind && !(f.Kind == "cashflow" && t.Kind != "transfer") {
		return false
	}
	if f.Account != "" && t.SourceID != f.Account && t.DestinationID != f.Account {
		return false
	}
	if f.Category != "" && f.Category != t.CategoryID && !(f.Category == "none" && t.CategoryID == "") {
		return false
	}
	if f.Merchant != "" && (t.Kind != "withdrawal" || t.DestinationID != f.Merchant) {
		return false
	}
	return f.Query == "" || strings.Contains(strings.ToLower(t.Description+" "+t.Source+" "+t.Destination), f.Query)
}

func Transactions(months []Month, f Filter) []Transaction {
	f.Query = strings.ToLower(strings.TrimSpace(f.Query))
	rows := []Transaction{}
	for _, month := range months {
		for _, r := range month.Rows {
			if f.matches(r) {
				rows = append(rows, r)
			}
		}
	}
	slices.SortFunc(rows, func(a, b Transaction) int { return cmp.Or(cmp.Compare(b.Date, a.Date), cmp.Compare(b.ID, a.ID)) })
	return rows
}
