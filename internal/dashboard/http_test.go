package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prodzombie/shored/fakeclock"

	"spese/internal/finance"
)

type sampleSource struct{ stubSource }

func (s *sampleSource) Transactions(_ context.Context, m time.Time) ([]finance.Transaction, error) {
	s.transactions.Add(1)
	return []finance.Transaction{
		{ID: "1", GroupID: "7", Date: m.Format(time.DateOnly), Kind: "deposit", Currency: "EUR", Cents: 10000, DestinationID: "a", Destination: "Banca"},
		{ID: "2", GroupID: "8", Date: m.Format(time.DateOnly), Kind: "withdrawal", Description: "Carta", CategoryID: "12", Currency: "EUR", Cents: 2700, SourceID: "a", Source: "Banca", DestinationID: "b", Destination: "Bar"},
		{ID: "3", Date: m.AddDate(0, 0, 20).Format(time.DateOnly), Kind: "withdrawal", Currency: "EUR", Cents: 2000},
		{ID: "4", Date: m.Format(time.DateOnly), Kind: "withdrawal", Currency: "CHF"},
	}, nil
}

func (s *sampleSource) Accounts(_ context.Context, date time.Time) ([]finance.Account, error) {
	return []finance.Account{
		{ID: "a", Name: "Banca", Currency: "EUR", Cents: int64(date.Month()) * 5000},
		{ID: "c", Name: "Estero", Currency: "USD"},
	}, nil
}

func testAPI(t *testing.T, source Source) http.Handler {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	clock := fakeclock.New(time.Date(2026, 1, 16, 23, 30, 0, 0, time.UTC))
	r := New(source, clock)
	t.Cleanup(r.Close)
	return r.Handler(loc, "https://money.example/firefly")
}

func fetch(t *testing.T, h http.Handler, path string, out any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/dashboard/"+path, nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s: %d %v %s", path, w.Code, w.Header(), w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		t.Fatal(err)
	}
}

func TestOverview(t *testing.T) {
	s := new(sampleSource)
	h := testAPI(t, s)
	var reply struct {
		Meta struct {
			Today, AsOf, UpdatedAt, FireflyURL string
			ExcludedCurrencies                 []string
			Stale                              bool
		}
		Data struct {
			Flow       finance.Flow
			Forecast   *finance.Estimate
			Daily      []finance.Point
			Categories []finance.Category
			Balances   []*finance.Balance
		}
	}
	fetch(t, h, "overview", &reply)
	m, d := reply.Meta, reply.Data
	if m.AsOf != "2026-01-17" || m.Today != m.AsOf || m.Stale || m.UpdatedAt != "2026-01-16T23:30:00Z" || m.FireflyURL != "https://money.example/firefly" || len(m.ExcludedCurrencies) != 2 || m.ExcludedCurrencies[0] != "CHF" || m.ExcludedCurrencies[1] != "USD" {
		t.Fatalf("meta: %+v", m)
	}
	if d.Flow.SavingsCents != 7300 || d.Forecast == nil || d.Forecast.MarginCents != 5300 || d.Categories[0].Name != "Casa" || len(d.Daily) != 31 || len(d.Balances) != 4 || d.Balances[3].NetCents != 5000 {
		t.Fatalf("overview: %+v", d)
	}
	fetch(t, h, "overview?month=2025-11", &reply)
	if reply.Meta.AsOf != "2025-11-30" || reply.Data.Flow.ExpenseCents != 4700 || s.transactions.Load() != 6 {
		t.Fatalf("past: %+v, calls %d", reply.Meta, s.transactions.Load())
	}
	fetch(t, h, "overview?month=2025-11&refresh=1", &reply)
	if s.transactions.Load() != 10 {
		t.Error("expected refresh of the four displayed months")
	}
}

func TestSpending(t *testing.T) {
	h := testAPI(t, new(sampleSource))
	var result struct {
		Data struct {
			Flows      []finance.Flow
			Categories []finance.Category
			Daily      []finance.Point
			Merchants  []finance.Total
			Largest    []finance.Transaction
			Forecast   *finance.Estimate
		}
	}
	fetch(t, h, "spending?month=2025-11", &result)
	d := result.Data
	if len(d.Flows) != 12 || d.Flows[0].Month != "2024-12" || d.Flows[11].ExpenseCents != 4700 || len(d.Categories[0].History) != 12 || d.Merchants[0].ID != "b" || len(d.Daily) != 30 || d.Largest[0].GroupID != "8" || d.Forecast.TypicalCents != 4700 {
		t.Errorf("spending: %+v", d)
	}
}

type oneOffSource struct{ stubSource }

func (*oneOffSource) Transactions(_ context.Context, m time.Time) ([]finance.Transaction, error) {
	expense := func(day int, cents int64) finance.Transaction {
		return finance.Transaction{
			Date: m.AddDate(0, 0, day-1).Format(time.DateOnly),
			Kind: "withdrawal", Currency: "EUR", Cents: cents,
		}
	}
	rows := []finance.Transaction{expense(5, 1000), expense(10, 2000), expense(21, 3000)}
	if m.Month() == time.October {
		rows = append(rows, expense(17, 100000), expense(18, 200000), expense(29, 300000))
	}
	return rows, nil
}

func TestForecastExclusions(t *testing.T) {
	h := testAPI(t, new(oneOffSource))
	for _, path := range []string{"overview", "spending"} {
		var reply struct {
			Data struct {
				Forecast struct {
					Samples []struct {
						Month                         string
						RemainingCents, ExcludedCents int64
					}
				}
			}
		}
		fetch(t, h, path, &reply)
		samples := reply.Data.Forecast.Samples
		if len(samples) != 3 || samples[0].Month != "2025-10" || samples[0].RemainingCents != 503000 ||
			samples[0].ExcludedCents != 500000 || samples[1].ExcludedCents != 0 || samples[2].ExcludedCents != 0 {
			t.Errorf("%s: %+v", path, samples)
		}
	}
}

func TestWealth(t *testing.T) {
	h := testAPI(t, new(sampleSource))
	for _, tc := range []struct {
		q, start string
		count    int
	}{
		{"", "2025-01-31", 12}, {"?months=3", "2025-10-31", 3}, {"?month=2025-09&months=6", "2025-03-31", 6},
	} {
		var result struct {
			Data struct {
				Flows    []finance.Flow
				Balances []*finance.Balance
			}
		}
		fetch(t, h, "wealth"+tc.q, &result)
		d := result.Data
		if len(d.Flows) != tc.count || len(d.Balances) != tc.count+1 || d.Balances[0].AsOf != tc.start || d.Balances[1].AsOf[:7] != d.Flows[0].Month {
			t.Fatalf("wealth: %+v", d)
		}
	}
}

func TestTransactions(t *testing.T) {
	h := testAPI(t, new(sampleSource))
	var result struct {
		Data struct {
			Rows                            []finance.Transaction
			Categories, Accounts, Merchants map[string]string
			Total, Page, Pages              int
			Flow                            finance.Flow
		}
	}
	fetch(t, h, "transactions?from=2025-01-01&to=2025-12-31&page=2", &result)
	d := result.Data
	if len(d.Rows) != 6 || d.Total != 36 || d.Page != 2 || d.Pages != 2 || d.Flow.ExpenseCents != 56400 || d.Categories["12"] != "Casa" || d.Accounts["a"] != "Banca" || d.Merchants["b"] != "Bar" {
		t.Fatalf("page: %+v", d)
	}
	fetch(t, h, "transactions?from=2025-11-02&to=2026-01-10&kind=withdrawal&account=a&category=12&q=car&merchant=b", &result)
	d = result.Data
	if len(d.Rows) != 2 || d.Rows[0].Date != "2026-01-01" || d.Rows[1].Date != "2025-12-01" || d.Flow.ExpenseCents != 5400 || d.Flow.IncomeCents != 0 || d.Total != 2 {
		t.Fatalf("selection: %+v", d)
	}
	fetch(t, h, "transactions?month=2026-01&journal=1", &result)
	if len(result.Data.Rows) != 1 || result.Data.Rows[0].Kind != "deposit" {
		t.Errorf("single journal: %+v", result.Data)
	}
}

func TestBadInput(t *testing.T) {
	s := new(sampleSource)
	h := testAPI(t, s)
	for _, path := range []string{"overview?month=2026-02", "spending?month=2025-13", "wealth?months=8", "transactions?from=2024-01-01", "transactions?to=2026-01-18", "transactions?from=2025-12-11&to=2025-12-01", "transactions?kind=void", "transactions?page=zero", "transactions?page=-2"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/dashboard/"+path, nil))
		var body struct{ Message string }
		if w.Code != 400 || w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Message == "" {
			t.Errorf("%s: %d / %s", path, w.Code, w.Header().Get("Content-Type"))
		}
	}
	if s.transactions.Load() != 0 {
		t.Error("contacted Firefly")
	}
}

type unavailable struct{ stubSource }

func (*unavailable) Categories(context.Context) (map[string]string, error) {
	return nil, context.DeadlineExceeded
}
func TestUnavailable(t *testing.T) {
	h := testAPI(t, new(unavailable))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/dashboard/overview", nil))
	var body struct {
		Message string
		Data    any
	}
	if w.Code != 503 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Message != "Firefly non disponibile" || body.Data != nil {
		t.Errorf("%d: %s", w.Code, w.Body.String())
	}
}

func TestReadContract(t *testing.T) {
	h := testAPI(t, &sampleSource{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/openapi.yaml", nil))
	doc := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "yaml") || strings.Contains(doc, "post:") {
		t.Fatalf("missing read-only contract: %d", w.Code)
	}
	for _, view := range []string{"overview", "spending", "wealth", "transactions"} {
		if !strings.Contains(doc, "/api/v1/dashboard/"+view+":") {
			t.Error(view)
		}
	}
}
