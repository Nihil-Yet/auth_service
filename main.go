package main

import (
	"context"
	"log"
	"time"

	"github.com/Nihil-Yet/auth_service/internal/config"
	"github.com/Nihil-Yet/auth_service/internal/db"
	"github.com/Nihil-Yet/auth_service/internal/handlers"
	"github.com/Nihil-Yet/auth_service/internal/logger"
	"github.com/Nihil-Yet/auth_service/internal/security"
	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log := logger.MustSetup(cfg.AppName, cfg.LogLevel)

	// подключаем сервер
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.ErrorHandler(log),
	})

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

	privateKey, err := security.LoadPrivateKey(cfg.PrivateKeyPath)
	if err != nil {
		log.WithError(err).Fatal("load private key failed")
	}
	lifetime, err := time.ParseDuration(cfg.LifeTimeToken)
	if err != nil {
		log.WithError(err).Fatal("invalid token lifetime")
	}

	log.Info("Service Starting")

	// запускаем сервер + ловим ошибку
	if err := app.Listen(":" + cfg.HTTP_Port); err != nil {
		log.WithError(err).Fatal("http server failed")
	}
}
