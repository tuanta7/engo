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
			err := u.backfillOne(ctx, symbol, r, from, br.Now)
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

func (u *UseCase) backfillOne(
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
			Resolution: resolution,
			From:       start,
			To:         end,
		})
		if err != nil {
			return fmt.Errorf("fetch %s to %s: %w", start.Format(time.RFC3339), end.Format(time.RFC3339), err)
		}

		candles, err := closedInWindow(result.OHLC, start, end, to)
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

// closedInWindow converts the OHLC that open in [start, end) and closed by now to domain model.
func closedInWindow(in []lightspeed.OHLC, start, end, now time.Time) ([]domain.OHLC, error) {
	out := make([]domain.OHLC, 0, len(in))
	for _, ohlc := range in {
		c := toDomain(ohlc)
		if c.OpenTime.Before(start) || !c.OpenTime.Before(end) || c.CloseTime.After(now) {
			continue
		}

		d := ohlc.Resolution.Duration()
		if d <= time.Hour && !c.OpenTime.Equal(c.OpenTime.Truncate(d)) {
			return nil, fmt.Errorf(
				"DNSE OHLC opening at %s is not aligned to %s periods",
				c.OpenTime.Format(time.RFC3339),
				ohlc.Resolution,
			)
		}

		out = append(out, c)
	}

	return out, nil
}

func toDomain(o lightspeed.OHLC) domain.OHLC {
	return domain.OHLC{
		Symbol:     o.Symbol,
		Resolution: string(o.Resolution),
		OpenTime:   o.OpenTime(),
		CloseTime:  o.CloseTime(),
		Open:       o.Open,
		High:       o.High,
		Low:        o.Low,
		Close:      o.Close,
		Volume:     int64(o.Volume),
	}
}
