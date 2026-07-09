package config

import (
	"github.com/caarlos0/env/v11"
)

type Config struct {
	DATABASE_URL   string `env:"DATABASE_URL,required"`
	PORT           string `env:"PORT,required"`
	CLOUDINARY_URL string `env:"CLOUDINARY_URL,required"`
	JWT_SECRET     string `env:"JWT_SECRET, required"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
