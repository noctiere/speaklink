package platform_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Environment string `envconfig:"ENVIRONMENT" default:"development"`
	Level       string `envconfig:"LEVEL" default:"debug"`
	Encoder     string `envconfig:"ENCODER" default:"json"`
	Dir         string `envconfig:"DIR" default:"./logs"`
	MaxSizeMB   int    `envconfig:"MAX_SIZE_MB" default:"100"`
	MaxBackups  int    `envconfig:"MAX_BACKUPS" default:"7"`
	MaxAgeDays  int    `envconfig:"MAX_AGE_DAYS" default:"30"`
}

func LoadConfig() (Config, error) {
	var cfg Config

	if err := envconfig.Process("LOGGER", &cfg); err != nil {
		return Config{}, fmt.Errorf("processing logger config: %w", err)
	}

	return cfg, nil
}

func LoadConfigOrPanic() Config {
	cfg, err := LoadConfig()
	if err != nil {
		panic(fmt.Errorf("loading logger config: %w", err))
	}

	return cfg
}
