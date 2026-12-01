package main

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DNSE DNSEConfig
}

type DNSEConfig struct {
	APIKey    string
	APISecret string
}

func LoadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	return Config{
		DNSE: DNSEConfig{
			APIKey:    os.Getenv("DNSE_API_KEY"),
			APISecret: os.Getenv("DNSE_API_SECRET"),
		},
	}, nil
}
