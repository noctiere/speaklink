package database

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DB       string `envconfig:"DB" required:"true"`
	Host     string `envconfig:"HOST" required:"true"`
	Password string `envconfig:"PASSWORD" required:"true"`
	Port     string `envconfig:"PORT" default:"5432"`
	User     string `envconfig:"USER" required:"true"`
}

func LoadPostgresConfig() (Config, error) {
	var cfg Config

	if err := envconfig.Process("POSTGRES", &cfg); err != nil {
		return Config{}, fmt.Errorf("processing postgres db config: %w", err)
	}

	return cfg, nil
}

func LoadPostgresConfigOrPanic() Config {
	cfg, err := LoadPostgresConfig()
	if err != nil {
		panic(fmt.Errorf("loading postgres db config: %w", err))
	}

	return cfg
}
