package dashboard

import (
	"net/url"
	"strconv"
	"time"

	"spese/internal/finance"
)

func transactionRange(q url.Values, end time.Time) (time.Time, int, bool) {
	switch q.Get("kind") {
	case "", "cashflow", "withdrawal", "transfer", "deposit":
	default:
		return end, 0, false
	}
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return end, 0, false
		}
	}
	var err error
	if raw := q.Get("to"); raw != "" {
		end, err = time.ParseInLocation(time.DateOnly, raw, end.Location())
		if err != nil {
			return end, 0, false
		}
	}
	count := 1
	if raw := q.Get("from"); raw != "" {
		start, err := time.ParseInLocation(time.DateOnly, raw, end.Location())
		if err != nil || start.After(end) {
			return end, 0, false
		}
		count = (end.Year()-start.Year())*12 + int(end.Month()-start.Month()) + 1
	}
	return end, count, count <= 12
}

func (d dataset) transactions(q url.Values) any {
	f := finance.Filter{
		From: q.Get("from"), To: q.Get("to"), Kind: q.Get("kind"), Query: q.Get("q"),
		Category: q.Get("category"), Account: q.Get("account"), Merchant: q.Get("merchant"), Journal: q.Get("journal"),
	}
	rows := finance.Transactions(d.months, f)
	accounts := map[string]string{}
	merchants := map[string]string{}
	for _, month := range d.months {
		for _, tx := range month.Rows {
			if tx.Currency != "EUR" {
				continue
			}
			if tx.Kind == "withdrawal" || tx.Kind == "transfer" {
				accounts[tx.SourceID] = tx.Source
			}
			if tx.Kind == "deposit" || tx.Kind == "transfer" {
				accounts[tx.DestinationID] = tx.Destination
			}
			if tx.Kind == "withdrawal" {
				merchants[tx.DestinationID] = tx.Destination
			}
		}
	}
	const size = 30
	pages := max(1, (len(rows)+size-1)/size)
	page, _ := strconv.Atoi(q.Get("page"))
	page = max(1, min(pages, page))
	start := (page - 1) * size
	selection := finance.Month{Rows: rows, Through: d.months[len(d.months)-1].Through}
	return map[string]any{
		"rows": rows[start:min(start+size, len(rows))], "total": len(rows), "page": page, "pages": pages,
		"flow": selection.Flow(), "categories": d.categories, "accounts": accounts, "merchants": merchants,
	}
}
