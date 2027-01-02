// Command backfill loads DNSE's OHLC for a range of days into MongoDB.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/tuanta7/engo/internal/gateway/dnse"
	"github.com/tuanta7/engo/internal/repository/mongorepo"
	"github.com/tuanta7/engo/internal/usecase/reconcile"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
	"github.com/tuanta7/engo/pkg/mongo"
	mongooptions "go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "backfill:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	opts, err := parseOptions(args, os.Stderr)
	if err != nil {
		return err
	}
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	restClient, err := rest.NewClient(
		rest.WithBaseURL(cfg.DNSE.RESTURL),
		rest.WithCredentials(cfg.DNSE.APIKey, cfg.DNSE.APISecret),
	)
	if err != nil {
		return err
	}
	mg, err := mongo.NewClient(ctx, cfg.Mongo.URI)
	if err != nil {
		return err
	}
	defer mg.Close(context.Background())
	hosts := mongooptions.Client().ApplyURI(cfg.Mongo.URI).Hosts
	fmt.Printf("writing to database %s on %s\n", cfg.Mongo.Database, strings.Join(hosts, ","))

	repository := mongorepo.NewOHLCRepository(mg.Database(cfg.Mongo.Database))
	if err := repository.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("ensure OHLC indexes: %w", err)
	}
	history := dnse.NewOHLCHistory(restClient)

	var errs []error
	for _, symbol := range opts.symbols {
		result, err := reconcile.Backfill(ctx, repository, history, symbol, opts.resolution, opts.from, opts.to, time.Now())
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s: %w", symbol, opts.resolution, err))
			continue
		}
		fmt.Printf("%s %s: %d from DNSE, %d new or changed\n", symbol, opts.resolution, result.Fetched, result.Saved)
	}
	return errors.Join(errs...)
}
