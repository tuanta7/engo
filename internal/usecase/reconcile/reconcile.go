// Package reconcile makes stored OHLC equal to DNSE's own, whatever was missed.
package reconcile

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

const (
	interval = 2 * time.Minute
	// settleDelay keeps away from periods DNSE may still be updating.
	settleDelay = time.Minute
)

type Repository interface {
	ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error)
	SaveManyOHLC(ctx context.Context, ohlc []domain.OHLC) error
	// GetReconciledUntil returns the zero time for a series never reconciled.
	GetReconciledUntil(ctx context.Context, symbol string, resolution lightspeed.Resolution) (time.Time, error)
	SaveReconciledUntil(ctx context.Context, symbol string, resolution lightspeed.Resolution, until time.Time) error
}

type History interface {
	ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error)
}

type Publisher interface {
	PublishOHLC(ctx context.Context, update domain.OHLCUpdate) error
}

type UseCase struct {
	symbols    []string
	lookbacks  map[lightspeed.Resolution]time.Duration
	repository Repository
	history    History
	publisher  Publisher
	logger     *otelx.Logger
	now        func() time.Time

	requests chan struct{}
}

// NewUseCase keeps every resolution in lookbacks, starting that far back.
func NewUseCase(
	symbols []string,
	lookbacks map[lightspeed.Resolution]time.Duration,
	repository Repository,
	history History,
	publisher Publisher,
	logger *otelx.Logger,
	now func() time.Time,
) *UseCase {
	return &UseCase{
		symbols:    symbols,
		lookbacks:  lookbacks,
		repository: repository,
		history:    history,
		publisher:  publisher,
		logger:     logger,
		now:        now,
		requests:   make(chan struct{}, 1),
	}
}

// Request asks Run to reconcile now instead of at the next interval.
func (u *UseCase) Request() {
	select {
	case u.requests <- struct{}{}:
	default: // one is already pending
	}
}

// Run reconciles at once, then on every interval and request, until ctx is done.
func (u *UseCase) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := u.ReconcileAll(ctx); err != nil && ctx.Err() == nil {
			u.logger.Error("reconcile, will retry", otelx.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-u.requests:
		}
	}
}

// ReconcileAll continues with the other series when one fails.
func (u *UseCase) ReconcileAll(ctx context.Context) error {
	var errs []error
	for _, symbol := range u.symbols {
		for resolution := range u.lookbacks {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err := u.reconcile(ctx, symbol, resolution); err != nil {
				errs = append(errs, fmt.Errorf("reconcile %s %s: %w", symbol, resolution, err))
			}
		}
	}
	return errors.Join(errs...)
}

func (u *UseCase) reconcile(ctx context.Context, symbol string, resolution lightspeed.Resolution) error {
	reconciledUntil, err := u.repository.GetReconciledUntil(ctx, symbol, resolution)
	if err != nil {
		return fmt.Errorf("get reconciled until: %w", err)
	}
	isFirst := reconciledUntil.IsZero()
	until := settledUntil(u.now(), resolution)
	if !isFirst && until.Sub(reconciledUntil) < resolution.Duration() {
		return nil
	}

	// DNSE rewrites past prices after dividends and splits, so the whole
	// history is compared again on every new trading day.
	isNewDay := domain.TradingDay(until).After(domain.TradingDay(reconciledUntil))
	from := reconciledUntil
	if isFirst || isNewDay {
		from = u.now().Add(-u.lookbacks[resolution])
	}
	expected, err := u.history.ListOHLC(ctx, symbol, resolution, from, until)
	if err != nil {
		return fmt.Errorf("get DNSE OHLC: %w", err)
	}
	stored, err := u.repository.ListOHLC(ctx, symbol, resolution, from, until)
	if err != nil {
		return fmt.Errorf("list stored OHLC: %w", err)
	}

	corrections := difference(expected, stored)
	if len(corrections) > 0 {
		if err := u.repository.SaveManyOHLC(ctx, corrections); err != nil {
			return fmt.Errorf("save %d OHLC: %w", len(corrections), err)
		}
		u.logger.Info("OHLC corrected",
			otelx.String("symbol", symbol),
			otelx.String("resolution", string(resolution)),
			otelx.Int("count", len(corrections)),
			otelx.Bool("first", isFirst),
		)
	}
	if err := u.repository.SaveReconciledUntil(ctx, symbol, resolution, until); err != nil {
		return fmt.Errorf("save reconciled until: %w", err)
	}

	if !isFirst {
		u.publish(ctx, corrections, reconciledUntil)
	}
	return nil
}

// publish skips periods before since: thousands of adjusted prices would flood
// clients that mostly look at the current day.
func (u *UseCase) publish(ctx context.Context, corrections []domain.OHLC, since time.Time) {
	for _, o := range corrections {
		if o.OpenTime.Before(since) {
			continue
		}
		if err := u.publisher.PublishOHLC(ctx, domain.OHLCUpdate{OHLC: o, State: domain.OHLCCorrected}); err != nil {
			u.logger.Warn("publish corrected OHLC", otelx.String("symbol", o.Symbol), otelx.Error(err))
			return
		}
	}
}

// settledUntil returns the time before which every period is closed and settled.
func settledUntil(now time.Time, resolution lightspeed.Resolution) time.Time {
	settled := now.UTC().Add(-settleDelay)
	if resolution.Duration() <= time.Hour {
		return settled.Truncate(resolution.Duration())
	}
	// Longer periods do not open at a multiple of their length.
	return settled.Add(-resolution.Duration()).Truncate(time.Second)
}

// difference returns the expected OHLC that are not stored with the same values.
func difference(expected, stored []domain.OHLC) []domain.OHLC {
	storedByOpen := make(map[int64]domain.OHLC, len(stored))
	for _, o := range stored {
		storedByOpen[o.OpenTime.Unix()] = o
	}
	var missing []domain.OHLC
	for _, o := range expected {
		if s, ok := storedByOpen[o.OpenTime.Unix()]; !ok || !s.SameValues(o) {
			missing = append(missing, o)
		}
	}
	return missing
}
