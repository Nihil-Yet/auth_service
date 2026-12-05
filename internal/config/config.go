package config

import (
	"fmt"
	"os"
	"strconv"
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

	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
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
	if err := validateDuration("GC_INTERVAL", s.GcInterval); err != nil {
		return err
	}
	if err := validatePort("HTTP_PORT", s.HTTP_Port); err != nil {
		return err
	}
	if err := validatePrivateKeyFile(s.PrivateKeyPath); err != nil {
		return err
	}
	if err := validatePublicKeyFile(s.PublicKeyPath); err != nil {
		return err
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

func validatePrivateKeyFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("config: PRIVATE_KEY_PATH %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("config: PRIVATE_KEY_PATH %q is not a regular file", path)
	}

	perm := info.Mode().Perm()
	if perm&0o077 != 0 {
		return fmt.Errorf(
			"config: PRIVATE_KEY_PATH %q has insecure permissions %#o: group/other must have no access (run `chmod 600 %s`)",
			path, perm, path,
		)
	}
	if perm&0o400 == 0 {
		return fmt.Errorf("config: PRIVATE_KEY_PATH %q is not readable by owner (perms %#o)", path, perm)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("config: PRIVATE_KEY_PATH %q is not readable: %w", path, err)
	}
	_ = f.Close()
	return nil
}

func validatePublicKeyFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("config: PUBLIC_KEY_PATH %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("config: PUBLIC_KEY_PATH %q is not a regular file", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("config: PUBLIC_KEY_PATH %q is not readable: %w", path, err)
	}
	_ = f.Close()
	return nil
}
