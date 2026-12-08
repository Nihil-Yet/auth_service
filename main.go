package main

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/Nihil-Yet/auth_service/graph"
	"github.com/Nihil-Yet/auth_service/internal/config"
	"github.com/Nihil-Yet/auth_service/internal/db"
	"github.com/Nihil-Yet/auth_service/internal/handlers"
	"github.com/Nihil-Yet/auth_service/internal/logger"
	"github.com/Nihil-Yet/auth_service/internal/oauth"
	"github.com/Nihil-Yet/auth_service/internal/security"
	"github.com/Nihil-Yet/auth_service/internal/service"
	"github.com/Nihil-Yet/auth_service/internal/store"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/recover"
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
	app.Use(recover.New())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbClient, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.WithError(err).Fatal("db connect failed")
	}
	defer func() {
		err := dbClient.Close()
		if err != nil {
			log.WithError(err).Error("failed to close database client")
		}
	}()

	if err := db.Migrate(ctx, dbClient); err != nil {
		log.WithError(err).Fatal("migrate failed")
	}
	log.Info("database connected and migrated")

	privateKey, err := security.LoadPrivateKey(cfg.PrivateKeyPath)
	if err != nil {
		log.WithError(err).Fatal("load private key failed")
	}
	publicKey, err := security.LoadPublicKey(cfg.PublicKeyPath)
	if err != nil {
		log.WithError(err).Fatal("load public key failed")
	}
	if !privateKey.PublicKey.Equal(publicKey) {
		log.Fatal("private and public keys do not match")
	}
	lifetime, err := time.ParseDuration(cfg.LifeTimeToken)
	if err != nil {
		log.WithError(err).Fatal("invalid token lifetime")
	}
	gcSeconds, err := strconv.Atoi(cfg.GcInterval)
	if err != nil {
		log.WithError(err).Fatal("invalid GC interval")
	}

	users := service.NewUserService(store.NewUserStore(dbClient))
	appStore := store.NewAppStore(dbClient)
	apps := service.NewAppService(appStore)
	tokenStore := store.NewTokenStore(dbClient)
	oauthTokens := store.NewOAuthTokenStore(tokenStore)
	oauthServer := oauth.NewServer(oauthTokens, store.NewOAuthClientStore(appStore), users, privateKey, lifetime)
	tokenHandler := handlers.TokenHandler(oauthServer, log)
	app.Get("/token", tokenHandler)
	app.Post("/token", tokenHandler)

	graphqlServer := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{Users: users, Apps: apps, Log: log},
	}))
	auth := handlers.AuthMiddleware(publicKey, oauthTokens, users)
	app.Post("/query", func(c *fiber.Ctx) error {
		if handlers.IsRegistrationRequest(c.Body()) {
			return c.Next()
		}
		return auth(c)
	}, adaptor.HTTPHandler(graphqlServer))
	app.Get("/playground", adaptor.HTTPHandler(playground.Handler("GraphQL playground", "/query")))

	go func() {
		ticker := time.NewTicker(time.Duration(gcSeconds) * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			removed, err := tokenStore.HardDeleteExpiredBefore(context.Background(), time.Now().Unix())
			if err != nil {
				log.WithError(err).Error("token cleanup failed")
			} else if removed > 0 {
				log.WithField("removed", removed).Info("tokens cleaned")
			}
		}
	}()

	log.Info("Service Starting")

	// запускаем сервер + ловим ошибку
	if err := app.Listen(":" + cfg.HTTP_Port); err != nil {
		log.WithError(err).Fatal("http server failed")
	}
}
