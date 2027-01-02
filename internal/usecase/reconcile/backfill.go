package reconcile

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

var ErrNothingSettled = errors.New("the range has no settled periods yet")

type OHLCStore interface {
	ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error)
	SaveManyOHLC(ctx context.Context, ohlc []domain.OHLC) error
}

type BackfillResult struct {
	Fetched int
	Saved   int
}

// Backfill makes the stored periods opening in [from, to) equal to DNSE's own.
// It leaves out periods that are not settled, and does not move reconciledUntil:
// the range says nothing about what lies between the two.
func Backfill(
	ctx context.Context,
	store OHLCStore,
	history History,
	symbol string,
	resolution lightspeed.Resolution,
	from, to, now time.Time,
) (BackfillResult, error) {
	if settled := settledUntil(now, resolution); to.After(settled) {
		to = settled
	}
	if !from.Before(to) {
		return BackfillResult{}, ErrNothingSettled
	}
	fetched, corrections, err := correct(ctx, store, history, symbol, resolution, from, to)
	if err != nil {
		return BackfillResult{}, err
	}
	return BackfillResult{
		Fetched: fetched,
		Saved:   len(corrections),
	}, nil
}

// correct saves the DNSE periods that are not stored with the same values.
func correct(
	ctx context.Context,
	store OHLCStore,
	history History,
	symbol string,
	resolution lightspeed.Resolution,
	from, to time.Time,
) (fetched int, corrections []domain.OHLC, err error) {
	expected, err := history.ListOHLC(ctx, symbol, resolution, from, to)
	if err != nil {
		return 0, nil, fmt.Errorf("get DNSE OHLC: %w", err)
	}
	stored, err := store.ListOHLC(ctx, symbol, resolution, from, to)
	if err != nil {
		return 0, nil, fmt.Errorf("list stored OHLC: %w", err)
	}
	corrections = difference(expected, stored)
	if len(corrections) == 0 {
		return len(expected), nil, nil
	}
	if err := store.SaveManyOHLC(ctx, corrections); err != nil {
		return 0, nil, fmt.Errorf("save %d OHLC: %w", len(corrections), err)
	}
	return len(expected), corrections, nil
}
