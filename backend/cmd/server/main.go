// Command server is the Beautiful Plate backend. It only wires dependencies together;
// behaviour lives in internal/.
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

	"food-recipe/internal/api"
	"food-recipe/internal/auth"
	"food-recipe/internal/config"
	"food-recipe/internal/database"
	"food-recipe/internal/mailer"
	"food-recipe/internal/payments"
	"food-recipe/internal/recipes"
	"food-recipe/internal/storage"
	"food-recipe/internal/token"
)

func main() {
	// JSON logs on stdout; this also routes the standard `log` package through slog.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("fatal", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := config.InitFirebase(ctx, cfg)
	if err != nil {
		return err
	}
	objects, err := storage.New(ctx, app, cfg.FirebaseBucket)
	if err != nil {
		return err
	}

	tokens, err := token.NewManager(cfg.JWTSecret, cfg.JWTRefreshSecret)
	if err != nil {
		return err
	}
	db := database.New(cfg.HasuraEndpoint, cfg.HasuraAdminSecret)
	mail := mailer.New(cfg.SMTPHost, cfg.SMTPPort, cfg.EmailAddress, cfg.EmailPassword, cfg.FrontendURL)

	authSvc, err := auth.NewService(db, tokens, mail)
	if err != nil {
		return err
	}

	router := api.NewRouter(cfg, api.Deps{
		Auth: authSvc,
		Payments: payments.NewService(db, payments.Config{
			SecretKey:     cfg.ChapaSecretKey,
			WebhookSecret: cfg.ChapaWebhookSecret,
			CallbackURL:   cfg.ChapaCallbackURL,
			ReturnURL:     cfg.ChapaReturnURL,
		}),
		Recipes: recipes.NewService(db, objects),
		Tokens:  tokens,
		Mailer:  mail,
		DB:      db,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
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
		return err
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
	return nil
}
