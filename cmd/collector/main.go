package main

import (
	"context"
	"log"

	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	realtimeClient := realtime.NewSandboxClient(
		realtime.WithCredentials(cfg.DNSE.APIKey, cfg.DNSE.APISecret),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = realtimeClient.Connect(ctx)
	if err != nil {
		panic(err)
	}
	defer realtimeClient.Close()

	userID, err := realtimeClient.Authenticate(ctx)
	if err != nil {
		panic(err)
	}

	log.Printf("Authenticated user: %s", userID)
}
