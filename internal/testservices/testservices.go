// Package testservices connects tests to the services in
// build/docker/docker-compose.test.yaml.
package testservices

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/pkg/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	mongoURI        = "mongodb://localhost:27018"
	redisAddr       = "localhost:6380"
	redisPubSubAddr = "localhost:6381"

	connectTimeout = 3 * time.Second
	startHint      = "test services are not reachable, start them with: make start-test-services"
)

// NewMongoDatabase returns an empty database that is dropped after the test.
func NewMongoDatabase(t *testing.T) *mongodb.Database {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	client, err := mongo.NewClient(ctx, mongoURI)
	require.NoError(t, err, startHint)

	database := client.Database("test_" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		require.NoError(t, database.Drop(context.Background()))
		require.NoError(t, client.Close(context.Background()))
	})
	return database
}

func NewRedisClient(t *testing.T) *goredis.Client {
	t.Helper()
	return connectRedis(t, redisAddr)
}

// NewRedisPubSubClient returns a client of an emptied server reserved for the
// redispubsub tests. Tests using it must not run in parallel.
func NewRedisPubSubClient(t *testing.T) *goredis.Client {
	t.Helper()
	client := connectRedis(t, redisPubSubAddr)
	require.NoError(t, client.FlushAll(context.Background()).Err())
	return client
}

func connectRedis(t *testing.T, addr string) *goredis.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	client := goredis.NewClient(&goredis.Options{
		Addr: addr,
	})
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	require.NoError(t, client.Ping(ctx).Err(), startHint)
	return client
}
