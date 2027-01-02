package main

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/websocket"
)

const envPrefix = "INGESTOR"

type Config struct {
	DNSE    DNSEConfig
	Mongo   MongoConfig
	Redis   RedisConfig
	History HistoryConfig
	Symbols []string `split_words:"true" required:"true"`
}

type HistoryConfig struct {
	// Lookback lists the resolutions to store and how far back each one starts.
	// DNSE itself keeps about 3 months of resolutions below 1H.
	Lookback map[lightspeed.Resolution]time.Duration `split_words:"true" default:"1:2160h,15:2160h,1H:17520h,1D:87600h"`
}

type DNSEConfig struct {
	APIKey    string `split_words:"true" required:"true"`
	APISecret string `split_words:"true" required:"true"`

	RESTURL      string `envconfig:"REST_URL" default:"https://openapi.dnse.com.vn"`
	WebSocketURL string `envconfig:"WEBSOCKET_URL" default:"wss://ws-openapi.dnse.com.vn/v1/stream"`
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
	if _, ok := c.History.Lookback[liveResolution]; !ok {
		errs = append(errs, fmt.Errorf("%s_HISTORY_LOOKBACK must include resolution %s", envPrefix, liveResolution))
	}
	for resolution, lookback := range c.History.Lookback {
		if !resolution.Valid() || lookback <= 0 {
			errs = append(errs, fmt.Errorf("%s_HISTORY_LOOKBACK: invalid entry %s:%s", envPrefix, resolution, lookback))
		}
	}
	if len(c.Symbols) > websocket.MaxSubscriptionsPerConn {
		errs = append(errs, fmt.Errorf("%s_SYMBOLS must not exceed %d symbols", envPrefix, websocket.MaxSubscriptionsPerConn))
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
