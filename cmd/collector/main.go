package main

import (
	"context"
	"os"

	"github.com/tuanta7/engo/pkg/mongo"
)

func main() {
	_, _ = LoadConfig()

	mg, err := mongo.NewClient(context.Background(), os.Getenv("MONGO_URI"))
	if err != nil {
		panic(err)
	}
	defer mg.Close(context.Background())
}
