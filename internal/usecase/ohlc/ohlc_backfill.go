package ohlc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

type BackfillRequest struct {
	Symbols     []string
	Resolutions []lightspeed.Resolution
	Now         time.Time
	Lookback    time.Duration // for a series with nothing stored yet
}

func (req BackfillRequest) validate() error {
	switch {
	case len(req.Symbols) == 0:
		return errors.New("at least one symbol is required")
	case len(req.Resolutions) == 0:
		return errors.New("at least one resolution is required")
	case req.Lookback <= 0:
		return errors.New("lookback must be positive")
	case req.Now.IsZero():
		return errors.New("now is required")
	}
	for _, r := range req.Resolutions {
		if !r.Valid() {
			return fmt.Errorf("invalid resolution %q", r)
		}
	}
	return nil
}

func (u *UseCase) Backfill(ctx context.Context, br BackfillRequest) error {
	if err := br.validate(); err != nil {
		return fmt.Errorf("backfill: %w", err)
	}

	var errs []error
	from := br.Now.Add(-br.Lookback)
	for _, symbol := range br.Symbols {
		for _, r := range br.Resolutions {
			err := u.backfill(ctx, symbol, r, from, br.Now)
			if ctx.Err() != nil {
				return fmt.Errorf("backfill: %w", ctx.Err())
			}
			if err != nil {
				// one symbol/resolution that fails does not stop the others
				errs = append(errs, fmt.Errorf("backfill %s %s: %w", symbol, r, err))
			}
		}
	}
	return errors.Join(errs...)
}

const candlesPerRequest = 1000

func (u *UseCase) backfill(
	ctx context.Context,
	symbol string,
	resolution lightspeed.Resolution,
	from, to time.Time,
) error {
	latest, ok, err := u.ohlc.GetLatestOHLC(ctx, symbol, resolution)
	if err != nil {
		return fmt.Errorf("get latest stored OHLC: %w", err)
	} else if ok {
		from = latest.OpenTime
	}

	window := candlesPerRequest * resolution.Duration()
	for start := from; start.Before(to); start = start.Add(window) {
		end := start.Add(window)
		if end.After(to) {
			end = to
		}

		result, err := u.source.GetOHLC(ctx, rest.GetOHLCParams{
			Symbol:     symbol,
			MarketType: lightspeed.MarketTypeStock,
			Resolution: resolution,
			From:       start,
			To:         end,
		})
		if err != nil {
			return fmt.Errorf("fetch %s to %s: %w", start.Format(time.RFC3339), end.Format(time.RFC3339), err)
		}

		candles, err := filterAndConvert(result.OHLC, start, end, to)
		if err != nil {
			return err
		} else if len(candles) == 0 {
			continue
		}

		if err := u.ohlc.SaveManyOHLC(ctx, candles); err != nil {
			return fmt.Errorf("save %d OHLC: %w", len(candles), err)
		}
	}
	return nil
}

// filterAndConvert does two things:
//  1. filter: keep only the OHLC that open in [start, end) and are closed by now.
//  2. convert: map them to the domain model, failing on any that does not open at the start of a period.
func filterAndConvert(in []lightspeed.OHLC, start, end, now time.Time) ([]domain.OHLC, error) {
	out := make([]domain.OHLC, 0, len(in))
	for _, ohlc := range in {
		o := domain.OHLC{
			Symbol:     ohlc.Symbol,
			Resolution: string(ohlc.Resolution),
			OpenTime:   ohlc.OpenTime(),
			CloseTime:  ohlc.CloseTime(),
			Open:       ohlc.Open,
			High:       ohlc.High,
			Low:        ohlc.Low,
			Close:      ohlc.Close,
			Volume:     int64(ohlc.Volume),
		}

		if o.OpenTime.Before(start) || !o.OpenTime.Before(end) || o.CloseTime.After(now) {
			continue
		}

		d := ohlc.Resolution.Duration()
		if d <= time.Hour && !o.OpenTime.Equal(o.OpenTime.Truncate(d)) {
			return nil, fmt.Errorf(
				"DNSE OHLC opening at %s is not at the start of a %s period",
				o.OpenTime.Format(time.RFC3339),
				ohlc.Resolution,
			)
		}

		out = append(out, o)
	}

	return out, nil
}
