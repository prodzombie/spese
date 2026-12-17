package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDashboardSettings(t *testing.T) {
	for _, key := range []string{"SPESE_HOST", "SPESE_PORT", "SPESE_TAILSCALE_USER", "FIREFLY_PUBLIC_URL", "SPESE_DEMO", "SPESE_TIMEZONE", "FIREFLY_BASE_URL", "FIREFLY_TOKEN_FILE"} {
		t.Setenv(key, "")
	}
	if _, err := DashboardFromEnv(); err == nil {
		t.Error("missing configuration accepted")
	}
	t.Setenv("SPESE_DB_PATH", "/must-not-open")
	t.Setenv("SPESE_DEMO", "true")
	t.Setenv("FIREFLY_TOKEN_FILE", "/not-present")
	t.Setenv("FIREFLY_BASE_URL", "https://example.test/firefly/")
	cfg, err := DashboardFromEnv()
	if err != nil || !cfg.Demo || cfg.BaseURL != "" || cfg.Token != "" || cfg.Location.String() != "Europe/Rome" || cfg.Address != "127.0.0.1:8080" {
		t.Fatalf("demo settings: %v", err)
	}
	t.Setenv("SPESE_DEMO", "false")
	if _, err := DashboardFromEnv(); err == nil {
		t.Error("missing token file accepted")
	}
	path := filepath.Join(t.TempDir(), "token")
	t.Setenv("FIREFLY_TOKEN_FILE", path)
	for _, raw := range []string{"  ", "x\ny"} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := DashboardFromEnv(); err == nil {
			t.Error("invalid token accepted")
		}
	}
	if err := os.WriteFile(path, []byte("token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPESE_HOST", "::1")
	t.Setenv("SPESE_PORT", "8090")
	cfg, err = DashboardFromEnv()
	if err != nil || cfg.Demo || cfg.Token != "token" || cfg.BaseURL != "https://example.test/firefly" || cfg.Address != "[::1]:8090" {
		t.Fatalf("live settings: %v", err)
	}
	t.Setenv("SPESE_TIMEZONE", "bad/zone")
	if _, err := DashboardFromEnv(); err == nil {
		t.Error("bad timezone accepted")
	}
}
