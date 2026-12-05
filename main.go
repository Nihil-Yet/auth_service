package main

import (
	"log"

	"github.com/Nihil-Yet/auth_service/internal/config"
	"github.com/Nihil-Yet/auth_service/internal/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log := logger.MustSetup(cfg.AppName, cfg.LogLevel)
	log.Info("service Starting")
}
