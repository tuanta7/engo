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

	"github.com/gin-gonic/gin"
	"github.com/tuanta7/engo/internal/handler/httpapi"
	"github.com/tuanta7/engo/internal/handler/livews"
	"github.com/tuanta7/engo/internal/pubsub/redispubsub"
	"github.com/tuanta7/engo/internal/repository/mongorepo"
	"github.com/tuanta7/engo/internal/usecase/history"
	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/otelx"
	"github.com/tuanta7/engo/pkg/redis"
)

const shutdownTimeout = 10 * time.Second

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

	hub := livews.NewHub(livews.HubConfig{OriginPatterns: cfg.HTTP.AllowedOrigins}, logger)
	subscriber := redispubsub.NewOHLCSubscriber(rd.Client, logger)

	ohlcRepo := mongorepo.NewOHLCRepository(mg.Database(cfg.Mongo.Database))
	ohlcHandler := httpapi.NewOHLCHandler(history.NewUseCase(ohlcRepo), logger)
	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           routes(hub, ohlcHandler, logger),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 2)
	go func() {
		if err := subscriber.Run(ctx, hub); err != nil {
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

func routes(hub *livews.Hub, handler *httpapi.OHLCHandler, logger *otelx.Logger) http.Handler {
	router := httpapi.NewRouter(logger)
	router.GET("/ws", gin.WrapH(hub))
	router.GET("/api/symbols", handler.ListSymbols)
	router.GET("/api/ohlc", handler.GetHistory)
	return router
}
