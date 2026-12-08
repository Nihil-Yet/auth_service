package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Settings struct {
	AppName  string `env:"APP_NAME" env-default:"auth_service"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	HTTP_Port   string `env:"HTTP_PORT" env-required:"true"`
	DatabaseURL string `env:"PG_URL" env-required:"true"`

	PrivateKeyPath string `env:"PRIVATE_KEY_PATH" env-required:"true"`
	PublicKeyPath  string `env:"PUBLIC_KEY_PATH" env-required:"true"`
	LifeTimeToken  string `env:"LIFE_TIME_TOKEN" env-required:"true"`
	GcInterval     string `env:"GC_INTERVAL" env-required:"true"`
	ServiceToken   string `env:"SERVICE_TOKEN" env-required:"true"`
}

func Load() (*Settings, error) {
	var cfg Settings
	environment := os.Environ()

	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	// cleanenv.ReadConfig сначала переносит значения из .env в окружение.
	// Возвращаем переданные процессу значения, чтобы они имели приоритет.
	for _, entry := range environment {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			if err := os.Setenv(name, value); err != nil {
				return nil, fmt.Errorf("restore environment variable %s: %w", name, err)
			}
		}
	}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("load environment: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (s *Settings) Validate() error {
	if err := validateDuration("LIFE_TIME_TOKEN", s.LifeTimeToken); err != nil {
		return err
	}
	if err := validatePort("HTTP_PORT", s.HTTP_Port); err != nil {
		return err
	}
	gcSeconds, err := strconv.Atoi(s.GcInterval)
	if err != nil || gcSeconds <= 0 || int64(gcSeconds) > (1<<63-1)/int64(time.Second) {
		return fmt.Errorf("config: GC_INTERVAL must be a positive number of seconds")
	}
	return nil
}

func validateDuration(name, value string) error {
	d, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("config: %s=%q is not a valid duration: %w", name, value, err)
	}
	if d <= 0 {
		return fmt.Errorf("config: %s must be positive, got %s", name, d)
	}
	return nil
}

func validatePort(name, value string) error {
	port, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("config: %s=%q is not a valid port: %w", name, value, err)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("config: %s=%d is out of range 1..65535", name, port)
	}
	return nil
}
