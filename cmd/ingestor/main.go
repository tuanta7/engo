package main

import (
	"context"

	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/redis"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	mg, err := mongo.NewClient(ctx, cfg.Mongo.URI)
	if err != nil {
		panic(err)
	}
	defer mg.Close(context.Background())

	rd, err := redis.NewClient(ctx, cfg.Redis.URL)
	if err != nil {
		panic(err)
	}
	defer rd.Close()
}
