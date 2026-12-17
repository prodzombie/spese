package dashboard

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"time"

	"spese/internal/finance"
)

//go:embed openapi.yaml
var contract []byte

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

func (d dataset) balances() []*finance.Balance {
	balances := make([]*finance.Balance, len(d.months))
	for i, m := range d.months {
		balances[i] = m.Balance()
	}
	return balances
}

func (d dataset) overview() any {
	last := d.months[len(d.months)-1]
	return map[string]any{
		"flow": last.Flow(), "forecast": finance.Forecast(d.months), "daily": finance.Daily(d.months),
		"categories": finance.Categories(d.months, d.categories), "balances": d.balances(),
	}
}

func (d dataset) flows() []finance.Flow {
	flows := make([]finance.Flow, len(d.months))
	for i, m := range d.months {
		flows[i] = m.Flow()
	}
	return flows
}

func (d dataset) wealth() any {
	return map[string]any{"balances": d.balances(), "flows": d.flows()[1:]}
}

func (d dataset) spending() any {
	last := d.months[len(d.months)-1]
	expenses := finance.Transactions([]finance.Month{last}, finance.Filter{Kind: "withdrawal"})
	slices.SortStableFunc(expenses, func(a, b finance.Transaction) int { return cmp.Compare(b.Cents, a.Cents) })
	return map[string]any{
		"flows": d.flows(), "forecast": finance.Forecast(d.months), "daily": finance.Daily(d.months),
		"categories": finance.Categories(d.months, d.categories), "merchants": last.Merchants(),
		"largest": expenses[:min(5, len(expenses))],
	}
}

func (r *Reader) Handler(loc *time.Location, base string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(contract)
	})
	mux.HandleFunc("GET /api/v1/dashboard/{view}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		fail := func(status int, message string) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
		}
		q := req.URL.Query()
		today := r.transactions.now().In(loc)
		end := today
		if raw := q.Get("month"); raw != "" && raw != today.Format("2006-01") {
			m, err := time.ParseInLocation("2006-01", raw, loc)
			if err != nil || m.After(today) || m.Year() < 2 {
				fail(400, "Mese non valido")
				return
			}
			end = m.AddDate(0, 1, -1)
		}
		var render func(dataset) any
		var months int
		var balances bool
		switch req.PathValue("view") {
		case "overview":
			months, balances, render = 4, true, dataset.overview
		case "transactions":
			var ok bool
			end, months, ok = transactionRange(q, end)
			if !ok || end.After(today) || end.Year() < 2 {
				fail(400, "Controlla i filtri. Seleziona un massimo di 12 mesi fino a oggi.")
				return
			}
			render = func(d dataset) any { return d.transactions(q) }
		case "wealth":
			months, balances, render = 13, true, dataset.wealth
			switch q.Get("months") {
			case "3":
				months = 4
			case "6":
				months = 7
			case "", "12":
			default:
				fail(400, "Scegli 3, 6 o 12 mesi.")
				return
			}
		case "spending":
			months, render = 12, dataset.spending
		default:
			http.NotFound(w, req)
			return
		}
		d, err := r.read(req.Context(), end, months, balances, q.Get("refresh") == "1")
		if err != nil {
			fail(503, "Firefly non disponibile")
			return
		}
		meta := metadata{
			AsOf: end.Format(time.DateOnly), Today: today.Format(time.DateOnly), UpdatedAt: d.updatedAt, Stale: d.stale,
			FireflyURL: base, ExcludedCurrencies: d.excludedCurrencies(),
		}

		_ = json.NewEncoder(w).Encode(map[string]any{"meta": meta, "data": render(d)})
	})
	return mux
}
