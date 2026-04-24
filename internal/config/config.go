package config

import (
	"time"

	env "github.com/caarlos0/env/v11"
)

type Config struct {
	Server ServerConfig
	API    APIConfig
}

type ServerConfig struct {
	Port            string        `env:"PORT" envDefault:"8080"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"5s"`
}

type APIConfig struct {
	Timeout time.Duration `env:"API_TIMEOUT" envDefault:"30s"`
	BaseURL string        `env:"API_BASE_URL" envDefault:"https://api.green-api.com"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
