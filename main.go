package main

import (
	"context"
	"log"
	"time"

	"github.com/Nihil-Yet/auth_service/internal/config"
	"github.com/Nihil-Yet/auth_service/internal/db"
	"github.com/Nihil-Yet/auth_service/internal/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log := logger.MustSetup(cfg.AppName, cfg.LogLevel)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbClient, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.WithError(err).Fatal("db connect failed")
	}
	defer dbClient.Close()

	if err := db.Migrate(ctx, dbClient); err != nil {
		log.WithError(err).Fatal("migrate failed")
	}
	log.Info("database connected and migrated")

	log.Info("Service Starting")
}
