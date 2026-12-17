package dashboard

import (
	"testing"
	"time"

	"github.com/prodzombie/shored/fakeclock"

	"spese/internal/finance"
)

func TestDemoHistory(t *testing.T) {
	start := time.Date(2026, 1, 16, 12, 30, 0, 0, time.UTC)
	demo := Demo{Today: start}
	reader := New(demo, fakeclock.New(start))
	defer reader.Close()
	d, err := reader.read(t.Context(), start, 13, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.months[0].Rows) != 0 || finance.Forecast(d.months) == nil {
		t.Fatal("expected 12 months of history")
	}
	ids := map[string]bool{}
	for i, month := range d.months[1:] {
		if month.Balance() == nil || d.months[i].Balance() == nil || month.Balance().NetCents-d.months[i].Balance().NetCents != month.Flow().SavingsCents {
			t.Fatalf("balances do not reconcile for %v", month.Through)
		}
		if month.Flow().IncomeCents == 0 || month.Flow().ExpenseCents == 0 || len(month.Merchants()) < 5 {
			t.Errorf("incomplete %v", month.Through)
		}
		for _, r := range month.Rows {
			if ids[r.ID] || r.GroupID == "" || r.CategoryID != "" && d.categories[r.CategoryID] == "" || r.SourceID == "" || r.DestinationID == "" || r.Description == "" || r.Currency != "EUR" || r.Date > month.Through.Format(time.DateOnly) {
				t.Fatalf("bad journal %+v", r)
			}
			ids[r.ID] = true
		}
	}
	if len(finance.Categories(d.months, d.categories)) < 6 {
		t.Error("expected category comparisons")
	}
}
