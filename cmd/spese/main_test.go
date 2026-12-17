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

func TestBrowserURL(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"data":[],"meta":{"pagination":{"current_page":1,"total_pages":1}}}`)
	}))
	defer upstream.Close()
	t.Setenv("SPESE_DEMO", "false")
	t.Setenv("FIREFLY_BASE_URL", upstream.URL)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("test-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FIREFLY_TOKEN_FILE", path)
	for _, raw := range []string{"javascript:alert(1)", "https://x:pass@example.org", "https://example.org/?token=test"} {
		t.Setenv("FIREFLY_PUBLIC_URL", raw)
		if _, err := config.DashboardFromEnv(); err == nil {
			t.Error("unsafe browser URL accepted")
		}
	}
	for raw, expected := range map[string]string{"": upstream.URL, "https://money.example/firefly/": "https://money.example/firefly"} {
		t.Setenv("FIREFLY_PUBLIC_URL", raw)
		cfg, err := config.DashboardFromEnv()
		if err != nil {
			t.Fatal(err)
		}
		handler, closeApp, err := application(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer closeApp()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/dashboard/overview", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"fireflyUrl":"`+expected+`"`) {
			t.Error("browser did not receive the configured Firefly URL")
		}
	}
}

func TestServeIdentity(t *testing.T) {
	t.Setenv("SPESE_DEMO", "1")
	t.Setenv("SPESE_TAILSCALE_USER", "owner@example.org")
	t.Setenv("SPESE_HOST", "0.0.0.0")
	if _, err := config.DashboardFromEnv(); err == nil {
		t.Error("trusting identity headers on a public listener")
	}
	t.Setenv("SPESE_HOST", "127.0.0.1")
	cfg, err := config.DashboardFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	h, closeApp, err := application(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeApp()
	for _, path := range []string{"/", "/api/v1/dashboard/overview"} {
		for _, user := range []string{"", "another@example.org", "owner@example.org"} {
			req := httptest.NewRequest("GET", path, nil)
			req.Header.Set("Tailscale-User-Login", user)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			want := http.StatusForbidden
			if user == "owner@example.org" {
				want = http.StatusOK
			}
			if w.Code != want {
				t.Errorf("%s, user %q: got %d, want %d", path, user, w.Code, want)
			}
		}
	}
}
