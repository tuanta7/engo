package main

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DNSE  DNSEConfig
	Mongo MongoConfig
}

type DNSEConfig struct {
	APIKey    string
	APISecret string
}

type MongoConfig struct {
	URI string
}

func LoadConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	return Config{
		DNSE: DNSEConfig{
			APIKey:    os.Getenv("DNSE_API_KEY"),
			APISecret: os.Getenv("DNSE_API_SECRET"),
		},
		Mongo: MongoConfig{
			URI: os.Getenv("MONGO_URI"),
		},
	}, nil
}
