package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"spese/internal/config"
	"spese/internal/dashboard"
	"spese/internal/firefly"
	"spese/internal/spa"
	"spese/web"
)

func main() {
	_ = godotenv.Load()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("spese", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.DashboardFromEnv()
	if err != nil {
		return err
	}
	handler, closeApp, err := application(cfg)
	if err != nil {
		return err
	}
	defer closeApp()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Addr: cfg.Address, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	result := make(chan error, 1)
	go func() {
		slog.Info("listening", "address", cfg.Address, "demo", cfg.Demo)
		result <- srv.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	case err := <-result:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func application(cfg config.Dashboard) (http.Handler, func(), error) {
	var source dashboard.Source
	if cfg.Demo {
		source = dashboard.Demo{Today: time.Now().In(cfg.Location)}
	} else {
		client, err := firefly.New(cfg.BaseURL, cfg.Token, cfg.Location)
		if err != nil {
			return nil, nil, err
		}
		source = client
	}
	frontend, err := spa.New(web.AppFS)
	if err != nil {
		return nil, nil, err
	}
	reader := dashboard.New(source, nil)
	mux := http.NewServeMux()
	for _, path := range []string{"GET /healthz", "GET /readyz"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	}
	mux.Handle("/api/", reader.Handler(cfg.Location, cfg.PublicURL))
	mux.Handle("/", frontend)
	var handler http.Handler = mux
	if cfg.TailscaleUser != "" {
		// Serve removes client-supplied identity headers before proxying to loopback.
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			users := r.Header.Values("Tailscale-User-Login")
			if len(users) != 1 || users[0] != cfg.TailscaleUser {
				http.Error(w, "Accesso negato", http.StatusForbidden)
				return
			}
			mux.ServeHTTP(w, r)
		})
	}
	return securityHeaders(handler), reader.Close, nil
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if requestID == "" || len(requestID) > 100 {
			requestID = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}
