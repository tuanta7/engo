package main

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

const envPrefix = "INGESTOR"

type Config struct {
	Symbols  []string `split_words:"true" required:"true"`
	DNSE     DNSEConfig
	Mongo    MongoConfig
	Redis    RedisConfig
	Backfill BackfillConfig
}

type BackfillConfig struct {
	Lookback time.Duration `split_words:"true" default:"24h"`
}

type DNSEConfig struct {
	APIKey    string `split_words:"true" required:"true"`
	APISecret string `split_words:"true" required:"true"`
}

type MongoConfig struct {
	URI      string `split_words:"true" required:"true"`
	Database string `split_words:"true" default:"engo"`
}

type RedisConfig struct {
	URL string `split_words:"true" required:"true"`
}

func LoadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	var cfg Config
	if err := envconfig.Process(envPrefix, &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	var errs []error
	if len(c.Symbols) == 0 {
		errs = append(errs, fmt.Errorf("%s_SYMBOLS must not be empty", envPrefix))
	}
	if c.Backfill.Lookback <= 0 {
		errs = append(errs, fmt.Errorf("%s_BACKFILL_LOOKBACK must be positive", envPrefix))
	}
	for name, value := range map[string]string{
		envPrefix + "_DNSE_API_KEY":    c.DNSE.APIKey,
		envPrefix + "_DNSE_API_SECRET": c.DNSE.APISecret,
		envPrefix + "_MONGO_URI":       c.Mongo.URI,
		envPrefix + "_MONGO_DATABASE":  c.Mongo.Database,
		envPrefix + "_REDIS_URL":       c.Redis.URL,
	} {
		if value == "" {
			errs = append(errs, fmt.Errorf("%s must not be empty", name))
		}
	}
	return errors.Join(errs...)
}
