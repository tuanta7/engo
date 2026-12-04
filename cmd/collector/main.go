package main

import (
	"context"

	"github.com/tuanta7/engo/pkg/mongo"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	mg, err := mongo.NewClient(context.Background(), cfg.Mongo.URI)
	if err != nil {
		panic(err)
	}
	defer mg.Close(context.Background())
}
