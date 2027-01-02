// Command backtester runs user strategies on the OHLC history in MongoDB.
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

	"github.com/tuanta7/engo/internal/handler/httpapi"
	"github.com/tuanta7/engo/internal/repository/mongorepo"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/mongo"
	"github.com/tuanta7/engo/pkg/otelx"
)

const (
	readTimeout     = 10 * time.Second
	shutdownTimeout = 35 * time.Second // lets a running backtest finish
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "backtester:", err)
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

	database := mg.Database(cfg.Mongo.Database)
	runs := mongorepo.NewBacktestRepository(database)
	if err := runs.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("ensure backtest indexes: %w", err)
	}
	useCase := backtest.NewUseCase(mongorepo.NewOHLCRepository(database), runs)
	server := &http.Server{
		Addr:        cfg.HTTP.Addr,
		Handler:     routes(httpapi.NewBacktestHandler(useCase, logger), logger),
		ReadTimeout: readTimeout,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("listening", otelx.String("addr", cfg.HTTP.Addr))
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		logger.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http shutdown: %w", err)
	}
	return nil
}

func routes(handler *httpapi.BacktestHandler, logger *otelx.Logger) http.Handler {
	router := httpapi.NewRouter(logger)
	router.GET("/api/indicators", handler.ListIndicators)
	router.POST("/api/backtests", handler.Create)
	router.GET("/api/backtests", handler.List)
	router.GET("/api/backtests/:id", handler.Get)
	return router
}
