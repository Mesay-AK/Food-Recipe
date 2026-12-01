package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"food-recipe/cmd/routes"
	"food-recipe/config"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/payments"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	handler.Configure(cfg)
	database.Configure(cfg)
	payments.Configure(cfg)

	ctx := context.Background()
	app, err := config.InitFirebase(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := handler.InitStorage(ctx, app, cfg.FirebaseBucket); err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.SetupRoutes(cfg),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
