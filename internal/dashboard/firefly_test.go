package dashboard

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prodzombie/shored/fakeclock"

	"spese/internal/firefly"
)

func TestFireflyOutage(t *testing.T) {
	var offline atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test" {
			t.Errorf("unexpected request %s", r.Method)
		}
		switch r.URL.Path {
		case "/api/v1/categories":
			fmt.Fprint(w, `{"data":[],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
		case "/api/v1/transactions":
			page := r.URL.Query().Get("page")
			if page == "2" && offline.Load() {
				w.WriteHeader(503)
				return
			}
			fmt.Fprintf(w, `{"data":[{"id":"%[1]s","attributes":{"transactions":[{"transaction_journal_id":"%[1]s","type":"withdrawal","date":"2026-03-01T10:00:00Z","amount":"2.55","currency_code":"EUR"}]}}],"meta":{"pagination":{"current_page":%[1]s,"total_pages":2}}}`, page)
		default:
			t.Errorf("unexpected endpoint %s", r.URL)
		}
	}))
	defer server.Close()
	client, err := firefly.New(server.URL, "test", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 3, 12, 10, 0, 0, 0, time.UTC)
	clock := fakeclock.New(start)
	reader := New(client, clock)
	defer reader.Close()
	read := func(stale bool) {
		t.Helper()
		d, err := reader.read(t.Context(), clock.Now(), 1, false, false)
		if err != nil || len(d.months[0].Rows) != 2 || d.stale != stale || !d.updatedAt.Equal(start) {
			t.Fatalf("got %+v, %v", d, err)
		}
	}
	read(false)
	offline.Store(true)
	clock.Advance(6 * time.Minute)
	read(true)
	clock.Advance(24 * time.Hour)
	if _, err := reader.read(t.Context(), clock.Now(), 1, false, false); err == nil {
		t.Error("expected error after max age")
	}
}
