package main

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

const envPrefix = "PRICEBOARD"

type Config struct {
	HTTP  HTTPConfig
	Mongo MongoConfig
	Redis RedisConfig
}

type HTTPConfig struct {
	Addr           string   `split_words:"true" default:":8080"`
	AllowedOrigins []string `split_words:"true"`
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
	for name, value := range map[string]string{
		envPrefix + "_HTTP_ADDR":      c.HTTP.Addr,
		envPrefix + "_MONGO_URI":      c.Mongo.URI,
		envPrefix + "_MONGO_DATABASE": c.Mongo.Database,
		envPrefix + "_REDIS_URL":      c.Redis.URL,
	} {
		if value == "" {
			errs = append(errs, fmt.Errorf("%s must not be empty", name))
		}
	}
	return errors.Join(errs...)
}
