package main

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// The backfill writes what the ingestor would, so it shares its settings.
const envPrefix = "INGESTOR"

type Config struct {
	DNSE  DNSEConfig
	Mongo MongoConfig
}

type DNSEConfig struct {
	APIKey    string `split_words:"true" required:"true"`
	APISecret string `split_words:"true" required:"true"`
	RESTURL   string `envconfig:"REST_URL" default:"https://openapi.dnse.com.vn"`
}

type MongoConfig struct {
	URI      string `split_words:"true" required:"true"`
	Database string `split_words:"true" default:"engo"`
}

func LoadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	var cfg Config
	if err := envconfig.Process(envPrefix, &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
