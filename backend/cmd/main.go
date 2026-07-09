package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"

	"github.com/daniel-ojo-williams/FDA/backend/internal/config"
	"github.com/daniel-ojo-williams/FDA/backend/internal/db"
	"github.com/daniel-ojo-williams/FDA/backend/internal/server"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

func main() {
	err := run()

	if err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	config, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error starting server: could not load config: %s", err)
	}

	dbPool, err := db.Connect(config)
	if err != nil {
		log.Fatalf("Error starting server: could not connect db: %s", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	mediaUploader, err := shared.NewCloudinaryProvider(*config)

	if err != nil {
		return err
	}

	tokenManager := shared.NewTokenManager(config.JWT_SECRET)

	server := server.NewServer(dbPool, config, logger, mediaUploader, tokenManager)

	return server.Start(ctx)
}
