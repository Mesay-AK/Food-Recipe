// Command server is the Beautiful Plate backend. It loads configuration, installs
// logging and signal handling, and hands over to internal/app.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"food-recipe/internal/app"
	"food-recipe/internal/config"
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

	// The first SIGINT/SIGTERM starts a graceful shutdown; a second one kills the process.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); stop() }()

	return app.Run(ctx, cfg)
}
