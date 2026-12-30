package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/tuanta7/engo/internal/gateway/dnse"
	"github.com/tuanta7/engo/internal/pubsub/redispubsub"
	"github.com/tuanta7/engo/internal/repository/mongorepo"
	"github.com/tuanta7/engo/internal/usecase/ingest"
	"github.com/tuanta7/engo/internal/usecase/reconcile"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
	"github.com/tuanta7/engo/pkg/lightspeed/websocket"
	"github.com/tuanta7/engo/pkg/otelx"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
)

const liveResolution = lightspeed.Resolution1Minute

// ingestor runs the trade stream, ingestion and reconciliation until ctx is
// done or the stream fails for good.
type ingestor struct {
	cfg      Config
	database *mongodb.Database
	redis    *goredis.Client
	logger   *otelx.Logger
	now      func() time.Time
}

func (i *ingestor) run(ctx context.Context) error {
	restClient, err := rest.NewClient(
		rest.WithBaseURL(i.cfg.DNSE.RESTURL),
		rest.WithCredentials(i.cfg.DNSE.APIKey, i.cfg.DNSE.APISecret),
	)
	if err != nil {
		return err
	}
	repository := mongorepo.NewOHLCRepository(i.database)
	if err := repository.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("ensure OHLC indexes: %w", err)
	}
	aggregator, err := ingest.NewAggregator(liveResolution)
	if err != nil {
		return err
	}
	history := dnse.NewOHLCHistory(restClient)
	publisher := redispubsub.NewOHLCPublisher(i.redis)
	ingestion := ingest.NewUseCase(i.cfg.Symbols, aggregator, repository, publisher, history, i.logger, i.now)
	reconciliation := reconcile.NewUseCase(i.cfg.Symbols, i.cfg.History.Lookback, repository, history, publisher, i.logger, i.now)

	stream, err := websocket.NewClient(ctx,
		websocket.WithBaseURL(i.cfg.DNSE.WebSocketURL),
		websocket.WithCredentials(i.cfg.DNSE.APIKey, i.cfg.DNSE.APISecret),
		websocket.WithLogger(i.logger),
		websocket.WithOnReconnect(func() {
			ingestion.CatchUp()
			reconciliation.Request()
		}),
	)
	if err != nil {
		return err
	}
	defer stream.Close()

	addTrade := func(ctx context.Context, t lightspeed.Trade) error {
		trade, err := dnse.ToTrade(t)
		if err != nil {
			i.logger.Warn("skip trade", otelx.Error(err))
			return nil
		}
		return ingestion.AddTrade(ctx, trade)
	}
	if err := stream.SubscribeTrades(ctx, i.cfg.Symbols, lightspeed.BoardG1, addTrade); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	var loops sync.WaitGroup
	defer loops.Wait()
	defer cancel()
	loops.Go(func() { ingestion.Run(ctx) })
	loops.Go(func() { reconciliation.Run(ctx) })
	ingestion.CatchUp()

	i.logger.Info("ingesting", otelx.Strings("symbols", i.cfg.Symbols))
	return stream.Run(ctx)
}
