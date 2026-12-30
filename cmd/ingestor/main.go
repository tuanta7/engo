// Command ingestor turns DNSE's trade stream into OHLC, stores it in MongoDB
// and publishes every update on Redis.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/otelx"
	"github.com/tuanta7/engo/pkg/redis"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ingestor:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	logger, err := otelx.NewLogger()
	if err != nil {
		return err
	}
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mg, err := mongo.NewClient(ctx, cfg.Mongo.URI)
	if err != nil {
		return err
	}
	defer mg.Close(context.Background())

	rd, err := redis.NewClient(ctx, cfg.Redis.URL)
	if err != nil {
		return err
	}
	defer rd.Close()

	ingestor := &ingestor{
		cfg:      cfg,
		database: mg.Database(cfg.Mongo.Database),
		redis:    rd.Client,
		logger:   logger,
		now:      time.Now,
	}
	err = ingestor.run(ctx)
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		logger.Info("stopped")
		return nil
	}
	return err
}
