package main

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type ConfigSuite struct {
	suite.Suite
}

func TestConfigSuite(t *testing.T) {
	suite.Run(t, new(ConfigSuite))
}

func (s *ConfigSuite) SetupTest() {
	s.T().Setenv("INGESTOR_SYMBOLS", "HPG,FPT")
	s.T().Setenv("INGESTOR_DNSE_API_KEY", "key")
	s.T().Setenv("INGESTOR_DNSE_API_SECRET", "secret")
	s.T().Setenv("INGESTOR_MONGO_URI", "mongodb://localhost:27017")
	s.T().Setenv("INGESTOR_REDIS_URL", "redis://localhost:6379/0")
}

func (s *ConfigSuite) TestLoad() {
	cfg, err := LoadConfig()
	s.Require().NoError(err)

	s.Equal(Config{
		Symbols:  []string{"HPG", "FPT"},
		DNSE:     DNSEConfig{APIKey: "key", APISecret: "secret"},
		Mongo:    MongoConfig{URI: "mongodb://localhost:27017", Database: "engo"},
		Redis:    RedisConfig{URL: "redis://localhost:6379/0"},
		Backfill: BackfillConfig{Lookback: 24 * time.Hour},
	}, cfg)
}

var requiredVars = []string{"INGESTOR_DNSE_API_KEY", "INGESTOR_DNSE_API_SECRET", "INGESTOR_MONGO_URI", "INGESTOR_REDIS_URL"}

func (s *ConfigSuite) TestUnsetRequired() {
	for _, name := range requiredVars {
		s.Run(name, func() {
			s.T().Setenv(name, "") // restores the value after the subtest
			s.Require().NoError(os.Unsetenv(name))

			_, err := LoadConfig()
			s.ErrorContains(err, name)
		})
	}
}

func (s *ConfigSuite) TestIgnoresUnprefixedNames() {
	s.T().Setenv("INGESTOR_MONGO_URI", "")
	s.Require().NoError(os.Unsetenv("INGESTOR_MONGO_URI"))
	s.T().Setenv("MONGO_URI", "mongodb://other-service")
	s.T().Setenv("URI", "mongodb://wrong")

	_, err := LoadConfig()
	s.ErrorContains(err, "INGESTOR_MONGO_URI")
}

func (s *ConfigSuite) TestEmptyRequired() {
	for _, name := range requiredVars {
		s.Run(name, func() {
			s.T().Setenv(name, "")

			_, err := LoadConfig()
			s.ErrorContains(err, name)
		})
	}
}
