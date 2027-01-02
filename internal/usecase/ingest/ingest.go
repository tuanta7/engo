// Package ingest turns the trade stream into live and closed OHLC.
package ingest

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

const (
	tradeQueueSize  = 8192
	closedQueueSize = 1024
	maxTradeBatch   = 512

	closeCheckInterval = time.Second
	// closeGrace leaves time for a period's last trades to arrive.
	closeGrace = 2 * time.Second
	// minCatchUpInterval bounds REST calls when many gaps follow each other.
	minCatchUpInterval = 5 * time.Second
	saveTimeout        = 10 * time.Second
)

type Repository interface {
	SaveManyOHLC(ctx context.Context, ohlc []domain.OHLC) error
}

type Publisher interface {
	PublishOHLC(ctx context.Context, update domain.OHLCUpdate) error
}

type History interface {
	ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error)
}

type UseCase struct {
	symbols    []string
	aggregator *Aggregator
	repository Repository
	publisher  Publisher
	history    History
	logger     *otelx.Logger
	now        func() time.Time

	trades   chan domain.Trade
	closed   chan domain.OHLCUpdate
	catchUps chan string // symbols
}

func NewUseCase(
	symbols []string,
	aggregator *Aggregator,
	repository Repository,
	publisher Publisher,
	history History,
	logger *otelx.Logger,
	now func() time.Time,
) *UseCase {
	return &UseCase{
		symbols:    symbols,
		aggregator: aggregator,
		repository: repository,
		publisher:  publisher,
		history:    history,
		logger:     logger,
		now:        now,
		trades:     make(chan domain.Trade, tradeQueueSize),
		closed:     make(chan domain.OHLCUpdate, closedQueueSize),
		catchUps:   make(chan string, 2*len(symbols)),
	}
}

// AddTrade queues t. It blocks while the queue is full, which slows down the
// stream instead of losing the trade.
func (u *UseCase) AddTrade(ctx context.Context, t domain.Trade) error {
	select {
	case u.trades <- t:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CatchUp completes the live period of every symbol from DNSE's OHLC. Call it
// whenever trades may have been missed without a later trade revealing it.
func (u *UseCase) CatchUp() {
	for _, symbol := range u.symbols {
		u.requestCatchUp(symbol)
	}
}

// requestCatchUp never blocks. A dropped request leaves the period incomplete
// only until reconciliation replaces it.
func (u *UseCase) requestCatchUp(symbol string) {
	select {
	case u.catchUps <- symbol:
	default:
		u.logger.Warn("catch-up queue is full", otelx.String("symbol", symbol))
	}
}

func (u *UseCase) Run(ctx context.Context) {
	var loops sync.WaitGroup
	loops.Go(func() { u.aggregateLoop(ctx) })
	loops.Go(func() { u.saveLoop(ctx) })
	loops.Go(func() { u.catchUpLoop(ctx) })
	loops.Wait()
}

func (u *UseCase) aggregateLoop(ctx context.Context) {
	ticker := time.NewTicker(closeCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-u.trades:
			u.aggregate(ctx, u.takeBatch(t))
		case <-ticker.C:
			for _, update := range u.aggregator.CloseEnded(u.now().Add(-closeGrace)) {
				u.queueClosed(update)
			}
		}
	}
}

func (u *UseCase) takeBatch(first domain.Trade) []domain.Trade {
	batch := []domain.Trade{first}
	for len(batch) < maxTradeBatch {
		select {
		case t := <-u.trades:
			batch = append(batch, t)
		default:
			return batch
		}
	}
	return batch
}

// aggregate publishes only the newest live state of each OHLC in the batch, so
// a burst of trades cannot pile up behind Redis.
func (u *UseCase) aggregate(ctx context.Context, batch []domain.Trade) {
	live := make(map[seriesKey]domain.OHLCUpdate)
	for _, t := range batch {
		result, err := u.aggregator.Add(t)
		if err != nil {
			u.logger.Warn("skip invalid trade", otelx.String("symbol", t.Symbol), otelx.Error(err))
			continue
		}
		if result.MissedShares > 0 {
			u.logger.Warn("trades missed", otelx.String("symbol", t.Symbol), otelx.Int64("shares", result.MissedShares))
			u.requestCatchUp(t.Symbol)
		}
		for _, update := range result.Updates {
			if update.State == domain.OHLCClosed {
				u.queueClosed(update)
				continue
			}
			live[seriesKey{update.Symbol, lightspeed.Resolution(update.Resolution)}] = update
		}
	}
	for _, update := range live {
		u.publish(ctx, update)
	}
}

// queueClosed never blocks aggregation on MongoDB. Reconciliation restores an
// OHLC dropped here.
func (u *UseCase) queueClosed(update domain.OHLCUpdate) {
	select {
	case u.closed <- update:
	default:
		u.logger.Error("closed OHLC queue is full", otelx.String("symbol", update.Symbol))
	}
}

// saveLoop saves each closed OHLC before publishing it, so a client that
// refetches history after the message always finds it.
func (u *UseCase) saveLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case first := <-u.closed:
			batch := []domain.OHLCUpdate{first}
			for range len(u.closed) {
				batch = append(batch, <-u.closed)
			}
			if err := u.save(ctx, batch); err != nil {
				u.logger.Error("closed OHLC left to reconciliation", otelx.Int("count", len(batch)), otelx.Error(err))
			}
			for _, update := range batch {
				u.publish(ctx, update)
			}
		}
	}
}

func (u *UseCase) save(ctx context.Context, updates []domain.OHLCUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, saveTimeout)
	defer cancel()

	ohlc := make([]domain.OHLC, len(updates))
	for i, update := range updates {
		ohlc[i] = update.OHLC
	}
	return u.repository.SaveManyOHLC(ctx, ohlc)
}

func (u *UseCase) publish(ctx context.Context, update domain.OHLCUpdate) {
	if err := u.publisher.PublishOHLC(ctx, update); err != nil {
		u.logger.Warn("publish OHLC", otelx.String("symbol", update.Symbol), otelx.Error(err))
	}
}

func (u *UseCase) catchUpLoop(ctx context.Context) {
	caughtUpAt := make(map[string]time.Time)
	for {
		select {
		case <-ctx.Done():
			return
		case symbol := <-u.catchUps:
			if u.now().Sub(caughtUpAt[symbol]) < minCatchUpInterval {
				continue
			}
			caughtUpAt[symbol] = u.now()
			if err := u.catchUp(ctx, symbol); err != nil {
				u.logger.Warn("live OHLC may be incomplete until reconciled", otelx.String("symbol", symbol), otelx.Error(err))
			}
		}
	}
}

func (u *UseCase) catchUp(ctx context.Context, symbol string) error {
	for _, r := range u.aggregator.resolutions {
		now := u.now()
		periods, err := u.history.ListOHLC(ctx, symbol, r, now.UTC().Truncate(r.Duration()), now)
		if err != nil {
			return fmt.Errorf("get live %s OHLC: %w", r, err)
		}
		for _, o := range periods {
			if update, changed := u.aggregator.Merge(o, u.now()); changed {
				u.publish(ctx, update)
			}
		}
	}
	return nil
}
