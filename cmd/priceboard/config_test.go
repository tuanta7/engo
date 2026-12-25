package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ConfigSuite struct {
	suite.Suite
}

func TestConfigSuite(t *testing.T) {
	suite.Run(t, new(ConfigSuite))
}

func (s *ConfigSuite) SetupTest() {
	s.T().Setenv("PRICEBOARD_REDIS_URL", "redis://localhost:6379/0")
	s.T().Setenv("PRICEBOARD_MONGO_URI", "mongodb://localhost:27017")
	s.T().Setenv("PRICEBOARD_MONGO_DATABASE", "")
	s.Require().NoError(os.Unsetenv("PRICEBOARD_MONGO_DATABASE"))
	s.T().Setenv("PRICEBOARD_HTTP_ADDR", "")
	s.Require().NoError(os.Unsetenv("PRICEBOARD_HTTP_ADDR"))
	s.T().Setenv("PRICEBOARD_HTTP_ALLOWED_ORIGINS", "")
	s.Require().NoError(os.Unsetenv("PRICEBOARD_HTTP_ALLOWED_ORIGINS"))
}

func (s *ConfigSuite) TestLoadDefaults() {
	cfg, err := LoadConfig()
	s.Require().NoError(err)

	s.Equal(Config{
		HTTP:  HTTPConfig{Addr: ":8080"},
		Mongo: MongoConfig{URI: "mongodb://localhost:27017", Database: "engo"},
		Redis: RedisConfig{URL: "redis://localhost:6379/0"},
	}, cfg)
}

func (s *ConfigSuite) TestLoad() {
	s.T().Setenv("PRICEBOARD_HTTP_ADDR", ":9000")
	s.T().Setenv("PRICEBOARD_HTTP_ALLOWED_ORIGINS", "localhost:3000,*.example.com")

	cfg, err := LoadConfig()
	s.Require().NoError(err)

	s.Equal(HTTPConfig{Addr: ":9000", AllowedOrigins: []string{"localhost:3000", "*.example.com"}}, cfg.HTTP)
}

func (s *ConfigSuite) TestRedisURLRequired() {
	s.Run("unset", func() {
		s.T().Setenv("PRICEBOARD_REDIS_URL", "")
		s.Require().NoError(os.Unsetenv("PRICEBOARD_REDIS_URL"))

		_, err := LoadConfig()
		s.ErrorContains(err, "PRICEBOARD_REDIS_URL")
	})
	s.Run("empty", func() {
		s.T().Setenv("PRICEBOARD_REDIS_URL", "")

		_, err := LoadConfig()
		s.ErrorContains(err, "PRICEBOARD_REDIS_URL")
	})
}

func (s *ConfigSuite) TestIgnoresIngestorNames() {
	s.T().Setenv("PRICEBOARD_REDIS_URL", "")
	s.Require().NoError(os.Unsetenv("PRICEBOARD_REDIS_URL"))
	s.T().Setenv("INGESTOR_REDIS_URL", "redis://other-service")

	_, err := LoadConfig()
	s.ErrorContains(err, "PRICEBOARD_REDIS_URL")
}
