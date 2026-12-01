package main

import (
	"context"
	"log"

	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
	"github.com/tuanta7/engo/pkg/lightspeed/realtime/marketdata"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	realtimeClient := realtime.NewClient(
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

	realtimeClient.Subscribe(
		ctx,
		marketdata.OHCLClosedChannel("1m", "json"),
		[]string{"VN30F1M", "VN30", "VPX", "SSI"},
		nil,
	)
}
