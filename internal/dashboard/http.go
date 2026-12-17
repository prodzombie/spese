package dashboard

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"time"

	"spese/internal/finance"
)

type metadata struct {
	AsOf               string    `json:"asOf"`
	Today              string    `json:"today"`
	UpdatedAt          time.Time `json:"updatedAt"`
	Stale              bool      `json:"stale"`
	FireflyURL         string    `json:"fireflyUrl"`
	ExcludedCurrencies []string  `json:"excludedCurrencies"`
}

func (d dataset) excludedCurrencies() []string {
	codes := make(map[string]bool)
	for _, m := range d.months {
		for _, tx := range m.Rows {
			codes[tx.Currency] = true
		}
		for _, a := range m.Accounts {
			codes[a.Currency] = true
		}
	}
	delete(codes, "EUR")
	return slices.Sorted(maps.Keys(codes))
}

func (d dataset) overview() any {
	last := d.months[len(d.months)-1]
	balances := make([]*finance.Balance, len(d.months))
	for i, m := range d.months {
		balances[i] = m.Balance()
	}
	return map[string]any{
		"flow": last.Flow(), "forecast": finance.Forecast(d.months), "daily": finance.Daily(d.months),
		"categories": finance.Categories(d.months, d.categories), "balances": balances,
	}
}

func (r *Reader) Handler(loc *time.Location, base string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/dashboard/overview", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		today := r.transactions.now().In(loc)
		end := today
		if raw := q.Get("month"); raw != "" && raw != today.Format("2006-01") {
			m, err := time.ParseInLocation("2006-01", raw, loc)
			if err != nil {
				http.Error(w, "Mese non valido", 400)
				return
			}
			end = m.AddDate(0, 1, -1)
		}
		d, err := r.read(req.Context(), end, 4, true, q.Get("refresh") == "1")
		if err != nil {
			http.Error(w, "Firefly non disponibile", 503)
			return
		}
		meta := metadata{
			AsOf: end.Format(time.DateOnly), Today: today.Format(time.DateOnly), UpdatedAt: d.updatedAt, Stale: d.stale,
			FireflyURL: base, ExcludedCurrencies: d.excludedCurrencies(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{"meta": meta, "data": d.overview()})
	})
	return mux
}
