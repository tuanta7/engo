package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("BACKTESTER_MONGO_URI", "mongodb://mongo:27017")

	cfg, err := LoadConfig()

	require.NoError(t, err)
	require.Equal(t, ":8090", cfg.HTTP.Addr)
	require.Equal(t, "mongodb://mongo:27017", cfg.Mongo.URI)
}

func TestLoadConfigRequiresMongoURI(t *testing.T) {
	t.Setenv("BACKTESTER_MONGO_URI", "")

	_, err := LoadConfig()

	require.ErrorContains(t, err, "BACKTESTER_MONGO_URI")
}
