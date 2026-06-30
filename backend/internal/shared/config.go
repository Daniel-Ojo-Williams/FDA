package shared

import (
	"github.com/caarlos0/env/v11"
)

type Config struct {
	DATABASE_URL string `env:"DATABASE_URL,required"`
	PORT         string `env:"PORT,required"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
