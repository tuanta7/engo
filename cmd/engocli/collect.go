package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	clihandler "github.com/tuanta7/engo/internal/handler/cli"
	mongorepo "github.com/tuanta7/engo/internal/repository/mongo"
	"github.com/tuanta7/engo/internal/usecase/ohlc"
	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
	"github.com/urfave/cli/v3"
)

func collectCmd() *cli.Command {
	return &cli.Command{
		Name:  "collect",
		Usage: "collect market data",
		Commands: []*cli.Command{
			{
				Name:  "ohlc",
				Usage: "collect closed OHLC candles",
				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name:     "symbols",
						Aliases:  []string{"s"},
						Usage:    "symbols to collect (comma-separated or repeated)",
						Required: true,
						Config:   cli.StringConfig{TrimSpace: true},
					},
					&cli.StringFlag{
						Name:     "interval",
						Aliases:  []string{"i"},
						Usage:    "candle interval: 1, 3, 5, 15, 30, 1H, 1D, or 1W",
						Required: true,
					},
				},
				Action: collectOHLC,
			},
		},
	}
}

func collectOHLC(ctx context.Context, cmd *cli.Command) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	password, err := promptSecret("Password: ")
	if err != nil {
		return err
	}

	profile := clihandler.NewProfileHandler()
	apiKey, apiSecret, err := profile.LoadCredentials(password)
	if err != nil {
		return err
	}

	ws := realtime.NewSandboxClient(realtime.WithCredentials(string(apiKey), string(apiSecret)))
	if err := ws.Connect(ctx); err != nil {
		return err
	}
	defer ws.Close()

	userID, err := ws.Authenticate(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("User ID: %s", userID)

	useCase := ohlc.NewUseCase(mongorepo.NewOHLCRepository(nil))
	handler := clihandler.NewCollector(useCase, ws)
	if err := handler.CollectOHLC(ctx, cmd); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
