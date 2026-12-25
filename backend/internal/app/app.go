// Package app is the composition root: it builds every adapter and service from the
// configuration, wires them together and runs the HTTP server until shutdown. It is the
// only package that knows about all the concrete types.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"food-recipe/internal/config"
	"food-recipe/internal/infrastructure/chapa"
	"food-recipe/internal/infrastructure/cloudinary"
	"food-recipe/internal/infrastructure/hasura"
	"food-recipe/internal/infrastructure/jwt"
	"food-recipe/internal/infrastructure/mailer"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/service/payment"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/transport/rest"
)

const shutdownTimeout = 20 * time.Second

// Build wires the application and returns its HTTP handler.
func Build(ctx context.Context, cfg *config.Config) (http.Handler, error) {
	// Infrastructure adapters.
	objects, err := cloudinary.New(cloudinary.Config{
		CloudName: cfg.CloudinaryCloudName, APIKey: cfg.CloudinaryAPIKey, APISecret: cfg.CloudinaryAPISecret,
	})
	if err != nil {
		return nil, err
	}
	tokens, err := jwt.NewManager(cfg.JWTSecret, cfg.JWTRefreshSecret)
	if err != nil {
		return nil, err
	}
	db := hasura.New(cfg.HasuraEndpoint, cfg.HasuraAdminSecret)
	mail := mailer.New(mailer.Config{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.EmailAddress, Password: cfg.EmailPassword, FrontendURL: cfg.FrontendURL,
	})
	gateway := chapa.New(chapa.Config{SecretKey: cfg.ChapaSecretKey, WebhookSecret: cfg.ChapaWebhookSecret})

	// Services.
	authSvc, err := auth.NewService(db, tokens, mail)
	if err != nil {
		return nil, err
	}
	paymentSvc := payment.NewService(db, gateway, payment.Config{CallbackURL: cfg.ChapaCallbackURL, ReturnURL: cfg.ChapaReturnURL})

	// Transport.
	return rest.NewRouter(rest.Options{
		TrustedProxies:      cfg.TrustedProxies,
		CORSAllowedOrigins:  cfg.CORSAllowedOrigins,
		HasuraWebhookSecret: cfg.HasuraWebhookSecret,
	}, rest.Deps{
		Auth:          authSvc,
		Payments:      paymentSvc,
		Recipes:       recipe.NewService(db, objects),
		Notifications: notification.NewService(mail, db),
		Tokens:        tokens,
		Ready:         db,
	})
}

// Run serves the application until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, cfg *config.Config) error {
	handler, err := Build(ctx, cfg)
	if err != nil {
		return fmt.Errorf("building application: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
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
	}

	// Stop accepting connections and let in-flight requests (payments, uploads) finish.
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Warn("graceful shutdown incomplete", "error", err)
	}
	slog.Info("stopped")
	return nil
}
