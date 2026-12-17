package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

type Dashboard struct {
	Address                   string
	Location                  *time.Location
	Demo                      bool
	BaseURL, PublicURL, Token string
}

func DashboardFromEnv() (Dashboard, error) {
	loc, err := time.LoadLocation(envOr("SPESE_TIMEZONE", "Europe/Rome"))
	if err != nil {
		return Dashboard{}, errors.New("invalid SPESE_TIMEZONE")
	}
	cfg := Dashboard{
		Address:  net.JoinHostPort(envOr("SPESE_HOST", "127.0.0.1"), envOr("SPESE_PORT", "8080")),
		Location: loc, Demo: truthy(os.Getenv("SPESE_DEMO")),
	}
	if cfg.Demo {
		return cfg, nil
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(os.Getenv("FIREFLY_BASE_URL")), "/")
	path := strings.TrimSpace(os.Getenv("FIREFLY_TOKEN_FILE"))
	if cfg.BaseURL == "" || path == "" {
		return Dashboard{}, errors.New("set FIREFLY_BASE_URL and FIREFLY_TOKEN_FILE, or SPESE_DEMO=true")
	}
	cfg.PublicURL = strings.TrimRight(envOr("FIREFLY_PUBLIC_URL", cfg.BaseURL), "/")
	u, err := url.Parse(cfg.PublicURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Dashboard{}, errors.New("invalid Firefly browser URL")
	}
	secret, err := os.ReadFile(path)
	if err != nil {
		return Dashboard{}, errors.New("cannot read FIREFLY_TOKEN_FILE")
	}
	cfg.Token = strings.TrimSpace(string(secret))
	if cfg.Token == "" || strings.ContainsAny(cfg.Token, " \t\r\n") {
		return Dashboard{}, errors.New("invalid Firefly token file")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "t", "yes", "y", "on":
		return true
	default:
		return false
	}
}
