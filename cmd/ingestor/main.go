package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	mongorepo "github.com/tuanta7/engo/internal/repository/mongo"
	"github.com/tuanta7/engo/internal/usecase/ohlc"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/redis"
	"go.uber.org/zap"
)

const ohlcCollection = "ohlc"

var backfillResolutions = []lightspeed.Resolution{
	lightspeed.Resolution1Minute,
	lightspeed.Resolution3Minutes,
	lightspeed.Resolution5Minutes,
	lightspeed.Resolution15Minutes,
	lightspeed.Resolution30Minutes,
	lightspeed.Resolution1Hour,
}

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

	logger, err := zap.NewProduction()
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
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

	dnse, err := rest.NewClient(rest.WithCredentials(cfg.DNSE.APIKey, cfg.DNSE.APISecret))
	if err != nil {
		return err
	}

	ohlcRepo := mongorepo.NewOHLCRepository(mg.Database(cfg.Mongo.Database).Collection(ohlcCollection))
	if err := ohlcRepo.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("ensure OHLC indexes: %w", err)
	}
	ohlcUseCase := ohlc.NewUseCase(ohlcRepo, dnse)

	logger.Info("backfill started", zap.Strings("symbols", cfg.Symbols))
	if err := ohlcUseCase.Backfill(ctx, ohlc.BackfillRequest{
		Symbols:     cfg.Symbols,
		Resolutions: backfillResolutions,
		Now:         time.Now(),
		Lookback:    cfg.Backfill.Lookback,
	}); err != nil {
		return err
	}
	logger.Info("backfill finished")
	return nil
}
