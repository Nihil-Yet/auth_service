package db

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"

	"github.com/Nihil-Yet/auth_service/ent"
)

// Connect открывает пул соединений к PostgreSQL и возвращает готовый ent.Client.
// Вызывается ровно один раз при старте сервиса.
func Connect(ctx context.Context, databaseURL string) (*ent.Client, error) {
	// Открываем пул соединений через lib/pq.
	drv, err := sql.Open(dialect.Postgres, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	// Настройки пула
	db := drv.DB()
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Проверяем, что БД реально доступна
	if err := db.PingContext(ctx); err != nil {
		_ = drv.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return ent.NewClient(ent.Driver(drv)), nil
}

func Migrate(ctx context.Context, client *ent.Client) error {
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("ent migrate: %w", err)
	}
	return nil
}
