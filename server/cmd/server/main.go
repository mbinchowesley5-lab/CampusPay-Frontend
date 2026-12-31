package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"campuspay/server/internal/config"
	"campuspay/server/internal/fees"
	"campuspay/server/internal/httpx"
	"campuspay/server/internal/mtn"
	"campuspay/server/internal/payments"
	"campuspay/server/internal/ratelimit"
	"campuspay/server/internal/storage"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	config.LoadDotEnv(".env")
	cfg, err := config.Load()
	if err != nil {
		log.Error("configuration error", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	store, err := newStore(ctx, cfg)
	if err != nil {
		log.Error("cannot open storage", "env", cfg.Env, "err", err)
		os.Exit(1)
	}
	defer store.Close()

	var collector mtn.Collector
	if cfg.MTN.Mock {
		log.Warn("MTN_MOCK=true: payments are simulated, no real MTN calls")
		collector = mtn.NewMock()
	} else {
		collector = mtn.NewClient(cfg.MTN)
	}
	if cfg.IsProduction() && cfg.MTN.IsSandbox() {
		log.Warn("APP_ENV=production but MTN_TARGET_ENV=sandbox: no real money will move")
	}

	catalog, err := fees.Load(cfg.FeesFile)
	if err != nil {
		log.Error("cannot load fee catalog", "err", err)
		os.Exit(1)
	}

	svc := &payments.Service{
		Store: store, MTN: collector, Fees: catalog, Currency: cfg.MTN.Currency,
		Sandbox: cfg.MTN.IsSandbox() || cfg.MTN.Mock, PublicBaseURL: cfg.PublicBaseURL,
		Limiter: ratelimit.New(), Log: log, Now: time.Now,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	(&payments.Handler{Svc: svc, Log: log}).Register(mux)

	srv := &http.Server{
		Addr:              ":" + cfg.Port, // Cloud Run provides PORT
		Handler:           httpx.Logging(log, httpx.CORS(cfg.AllowedOrigins, mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info("CampusPay server started", "port", cfg.Port, "env", cfg.Env,
			"mtn_target", cfg.MTN.TargetEnv, "currency", cfg.MTN.Currency)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	// Cloud Run sends SIGTERM before stopping an instance: finish in-flight requests first.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}

func newStore(ctx context.Context, cfg config.Config) (storage.Store, error) {
	if cfg.IsProduction() {
		return newFirestoreStore(ctx, cfg)
	}
	return storage.NewLocal(cfg.DataFile)
}
