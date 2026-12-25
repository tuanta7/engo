// Command priceboard serves OHLC history from MongoDB over HTTP and live OHLC
// over WebSocket. It consumes the updates the ingestor publishes on Redis.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tuanta7/engo/internal/handler/rest"
	"github.com/tuanta7/engo/internal/handler/websocket"
	redispubsub "github.com/tuanta7/engo/internal/pubsub/redis"
	mongorepo "github.com/tuanta7/engo/internal/repository/mongo"
	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/otelx"
	"github.com/tuanta7/engo/pkg/redis"
)

const (
	ohlcCollection  = "ohlc"
	shutdownTimeout = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "priceboard:", err)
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

	hub := websocket.NewHub(websocket.HubConfig{OriginPatterns: cfg.HTTP.AllowedOrigins}, logger)
	subscriber := redispubsub.NewOHLCSubscriber(rd.Client, logger)

	ohlcRepo := mongorepo.NewOHLCRepository(mg.Database(cfg.Mongo.Database).Collection(ohlcCollection))
	ohlcHandler := rest.NewOHLCHandler(ohlcRepo, logger)

	mux := http.NewServeMux()
	mux.Handle("GET /ws", hub)
	mux.HandleFunc("GET /api/symbols", ohlcHandler.ListSymbols)
	mux.HandleFunc("GET /api/ohlc", ohlcHandler.GetHistory)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 2)
	go func() {
		if err := subscriber.Run(ctx, hub.PublishOHLC); err != nil {
			errc <- fmt.Errorf("redis subscriber: %w", err)
		}
	}()
	go func() {
		logger.Info("listening", otelx.String("addr", cfg.HTTP.Addr))
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errc <- fmt.Errorf("http server: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down")
	case err = <-errc:
		logger.Error("stopping", otelx.Error(err))
	}
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	// Shutdown does not wait for WebSocket connections, so the hub closes
	// them itself.
	if serr := server.Shutdown(shutdownCtx); serr != nil {
		logger.Warn("http shutdown", otelx.Error(serr))
	}
	hub.Close()
	return err
}
