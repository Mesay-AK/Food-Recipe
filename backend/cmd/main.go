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

	"food-recipe/cmd/routes"
	"food-recipe/config"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/payments"
)

func main() {
	// JSON logs on stdout; this also routes the standard `log` package through slog.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		fatal("startup failed", err)
	}

	handler.Configure(cfg)
	database.Configure(cfg)
	payments.Configure(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := config.InitFirebase(ctx, cfg)
	if err != nil {
		fatal("startup failed", err)
	}
	if err := handler.InitStorage(ctx, app, cfg.FirebaseBucket); err != nil {
		fatal("startup failed", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.SetupRoutes(cfg),
		ReadHeaderTimeout: 10 * time.Second,
		// Uploads can be ~50 MB, so the body read/response windows are generous.
		ReadTimeout:  2 * time.Minute,
		WriteTimeout: 2 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- srv.ListenAndServe() }()
	slog.Info("server started", "addr", srv.Addr)

	select {
	case err := <-serverErr:
		fatal("server failed", err)
	case <-ctx.Done():
		stop() // a second signal now kills the process immediately
	}

	// Stop accepting connections and let in-flight requests (payments, uploads) finish.
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Warn("graceful shutdown incomplete", "error", err)
	}
	slog.Info("stopped")
}

// fatal logs at ERROR level (log.Fatal would be emitted as INFO through slog) and exits.
func fatal(msg string, err error) {
	slog.Error(msg, "error", err.Error())
	os.Exit(1)
}
