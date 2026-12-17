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
