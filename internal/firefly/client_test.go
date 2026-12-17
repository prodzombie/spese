package firefly

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	loc, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(server.URL+"/firefly", "private-token", loc)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSplitPages(t *testing.T) {
	const split = `{"transaction_journal_id":"101","type":"withdrawal","date":"2024-02-28T23:30:00Z","amount":"12.99","currency_code":"EUR","description":"Frutta","source_id":"1","source_name":"Conto","destination_id":"4","destination_name":"Mercato","category_id":"9"}`
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/firefly/api/v1/transactions" || r.Header.Get("Authorization") != "Bearer private-token" || r.Header.Get("Accept") != "application/json" || q.Get("start") != "2024-02-01" || q.Get("end") != "2024-02-29" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		page := q.Get("page")
		var rows string
		switch page {
		case "1":
			rows = split + `,{"transaction_journal_id":"102","type":"withdrawal","date":"2024-02-29T00:30:00+01:00","amount":"10","currency_code":"EUR","category_id":null}`
		case "2":
			rows = split + `,{"transaction_journal_id":"104","type":"deposit","date":"2024-02-29T13:00:00+01:00","amount":"100","currency_code":"EUR"}`
		default:
			t.Error("bad page")
			w.WriteHeader(400)
			return
		}
		fmt.Fprintf(w, `{"data":[{"id":"7","attributes":{"transactions":[%s]}}],"meta":{"pagination":{"current_page":%s,"total_pages":2}}}`, rows, page)
	})
	rows, err := c.Transactions(t.Context(), time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows: %+v, %v", rows, err)
	}
	a := rows[0]
	if a.ID != "101" || a.GroupID != "7" || a.Kind != "withdrawal" || a.Description != "Frutta" || a.Date != "2024-02-29" || a.Cents != 1299 || a.Currency != "EUR" || a.CategoryID != "9" || a.SourceID != "1" || a.Source != "Conto" || a.DestinationID != "4" || a.Destination != "Mercato" || rows[1].CategoryID != "" || rows[2].Kind != "deposit" {
		t.Fatalf("rows: %+v", rows)
	}
}

func TestIncompletePages(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"api error", 503, `{"data":[],"meta":{"pagination":{"current_page":2,"total_pages":2}},"private":"test"}`},
		{"invalid json", 200, `{"data":[]`},
		{"missing pagination", 200, `{"data":[]}`},
		{"missing data", 200, `{"meta":{"pagination":{"current_page":2,"total_pages":2}}}`},
		{"duplicate page", 200, `{"data":[],"meta":{"pagination":{"current_page":1,"total_pages":2}}}`},
		{"missing journal", 200, `{"data":[{"id":"7","attributes":{}}],"meta":{"pagination":{"current_page":2,"total_pages":2}}}`},
		{"missing journal ID", 200, `{"data":[{"id":"7","attributes":{"transactions":[{"amount":"5"}]}}],"meta":{"pagination":{"current_page":2,"total_pages":2}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("page") == "1" {
					fmt.Fprint(w, `{"data":[{"id":"1","attributes":{"transactions":[{"transaction_journal_id":"2","type":"withdrawal","date":"2026-03-01T10:00:00Z","amount":"2","currency_code":"EUR"}]}}],"meta":{"pagination":{"current_page":1,"total_pages":2}}}`)
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			rows, err := c.Transactions(t.Context(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
			if err == nil || rows != nil {
				t.Errorf("want error, got %+v, %v", rows, err)
			}
		})
	}
}

func TestEndpoint(t *testing.T) {
	for _, base := range []string{"file:///tmp/ledger", "http://user:password@host/", "/local", "http://server?token=secret", "https://host/#x"} {
		if _, err := New(base, "token", time.UTC); err == nil {
			t.Errorf("accepted %q", base)
		}
	}
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			t.Error("followed redirect")
			return
		}
		http.Redirect(w, r, "/redirect", 302)
	})
	if _, err := c.Transactions(t.Context(), time.Now()); err == nil {
		t.Error("accepted redirect")
	}
}

func TestMonthlyScope(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"7","attributes":{"transactions":[
  {"transaction_journal_id":"1","type":"withdrawal","date":"2026-03-31T23:00:00Z","amount":"5","currency_code":"EUR"},
  {"transaction_journal_id":"2","type":"deposit","date":"2026-03-12T10:00:00Z","amount":"3.123","currency_code":"KWD"},
  {"transaction_journal_id":"3","type":"transfer","date":"2026-03-13T10:00:00Z","amount":"4.90","currency_code":"EUR","foreign_currency_code":"USD","foreign_amount":"6.50"}
  ]}}],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
	})
	got, err := c.Transactions(t.Context(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(got) != 2 || got[0].Currency != "KWD" || got[0].Cents != 0 || got[1].Cents != 490 || got[1].Kind != "transfer" {
		t.Fatalf("rows: %+v, %v", got, err)
	}
}

func TestAccountBalances(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/firefly/api/v1/accounts" || r.URL.Query().Get("date") != "2025-03-31" {
			t.Errorf("url %s", r.URL)
		}
		fmt.Fprint(w, `{"data":[
   {"id":"1","attributes":{"name":"Banca","type":"asset","currency_code":"EUR","current_balance":"1200.99","virtual_balance":"50.00"}},
   {"id":"2","attributes":{"name":"Mutuo","type":"liabilities","currency_code":"EUR","current_balance":"-500"}},
   {"id":"3","attributes":{"name":"Prestito","type":"liability","currency_code":"EUR","current_balance":"30"}},
   {"id":"4","attributes":{"name":"Mercato","type":"expense"}},
   {"id":"5","attributes":{"name":"Estero","type":"asset","currency_code":"USD","current_balance":"8.50"}}
  ],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
	})
	got, err := c.Accounts(t.Context(), time.Date(2025, 3, 31, 0, 0, 0, 0, time.UTC))
	if err != nil || len(got) != 4 || got[0].ID != "1" || got[0].Name != "Banca" || got[0].Cents != 120099 || got[0].Liability || !got[1].Liability || got[1].Cents != -50000 || !got[2].Liability || got[2].Cents != 3000 || got[3].Currency != "USD" || got[3].Cents != 0 {
		t.Fatalf("accounts: %+v, %v", got, err)
	}
}

func TestCategories(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/firefly/api/v1/categories" {
			t.Errorf("url %s", r.URL)
		}
		fmt.Fprint(w, `{"data":[{"id":"13","attributes":{"name":"Treno"}},{"id":"14","attributes":{"name":"Treno"}}],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
	})
	got, err := c.Categories(t.Context())
	if err != nil || len(got) != 2 || got["13"] != "Treno" || got["14"] != "Treno" {
		t.Fatalf("categories: %+v, %v", got, err)
	}
}
