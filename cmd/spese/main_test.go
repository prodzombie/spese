package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"spese/internal/config"
)

func TestDashboardRuntime(t *testing.T) {
	db := filepath.Join(t.TempDir(), "spese.db")
	t.Setenv("SPESE_DB_PATH", db)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Error("expected authenticated GET")
		}
		fmt.Fprint(w, `{"data":[],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
	}))
	defer upstream.Close()
	for _, cfg := range []config.Dashboard{
		{Demo: true, Location: time.UTC},
		{BaseURL: upstream.URL, Token: "test-secret", Location: time.UTC},
	} {
		handler, closeApp, err := application(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer closeApp()
		for _, tc := range []struct {
			method, path string
			status       int
		}{
			{"GET", "/healthz", 200}, {"GET", "/readyz", 200}, {"GET", "/patrimonio", 200},
			{"GET", "/api/v1/dashboard/overview", 200}, {"GET", "/api/v1/movements", 404},
			{"POST", "/api/v1/dashboard/transactions", 405}, {"POST", "/api/v1/movements", 404},
			{"GET", "/api/v1/dictation", 404},
		} {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status || strings.Contains(w.Body.String(), "test-secret") || w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("X-Request-ID") == "" {
				t.Errorf("%s %s => %d", tc.method, tc.path, w.Code)
			}
			if tc.path == "/api/v1/dashboard/overview" && strings.Contains(w.Body.String(), `"incomeCents":0`) != !cfg.Demo {
				t.Errorf("unexpected source")
			}
		}
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Error("touched SQLite")
	}
}
