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

// backfillBarsPerRequest bounds the time range of one history request. DNSE
// does not document a page size, so each request stays small enough to come
// back whole.
const backfillBarsPerRequest = 1000

type BackfillRequest struct {
	Symbols     []string
	Resolutions []lightspeed.Resolution
	// Lookback is how far back to start for a series with nothing stored yet.
	Lookback time.Duration
	Now      time.Time
}

// Backfill stores the closed OHLC from DNSE for every symbol and resolution
// that Mongo is missing. Each series starts at its latest stored OHLC, which
// is fetched again because the ingestor may have saved it with trades missing
// after an outage. It stops at the last period that closed before Now; the
// live period is left to trade aggregation.
//
// Saving is an upsert, so running Backfill again is safe. A series that fails
// does not stop the others: its error is joined into the result. Backfill
// returns how many OHLC it saved.
func (u *UseCase) Backfill(ctx context.Context, req BackfillRequest) (int, error) {
	if err := req.validate(); err != nil {
		return 0, fmt.Errorf("backfill: %w", err)
	}

	var (
		saved int
		errs  []error
	)
	for _, symbol := range req.Symbols {
		for _, r := range req.Resolutions {
			n, err := u.backfillSeries(ctx, symbol, r, req.Lookback, req.Now)
			saved += n
			if ctx.Err() != nil {
				return saved, fmt.Errorf("backfill: %w", ctx.Err())
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("backfill %s %s: %w", symbol, r, err))
			}
		}
	}
	return saved, errors.Join(errs...)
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

func (u *UseCase) backfillSeries(
	ctx context.Context,
	symbol string,
	resolution lightspeed.Resolution,
	lookback time.Duration,
	now time.Time,
) (int, error) {
	from := now.Add(-lookback)
	latest, ok, err := u.ohlc.LatestOHLC(ctx, symbol, resolution)
	if err != nil {
		return 0, fmt.Errorf("get latest stored OHLC: %w", err)
	}
	if ok {
		from = latest.OpenTime
	}

	saved := 0
	window := backfillBarsPerRequest * resolution.Duration()
	for start := from; start.Before(now); start = start.Add(window) {
		end := start.Add(window)
		if end.After(now) {
			end = now
		}

		result, err := u.history.GetOHLC(ctx, rest.GetOHLCParams{
			Symbol:     symbol,
			Resolution: resolution,
			From:       start,
			To:         end,
		})
		if err != nil {
			return saved, fmt.Errorf("fetch %s to %s: %w", start.Format(time.RFC3339), end.Format(time.RFC3339), err)
		}

		candles, err := closedInWindow(result.OHLC, start, end, now)
		if err != nil {
			return saved, err
		}
		if len(candles) == 0 {
			continue
		}
		if err := u.ohlc.SaveManyOHLC(ctx, candles); err != nil {
			return saved, fmt.Errorf("save %d OHLC: %w", len(candles), err)
		}
		saved += len(candles)
	}
	return saved, nil
}

// closedInWindow converts the OHLC that open in [start, end) and closed by now.
// Keeping only that window stops the edges of neighbouring requests from
// overlapping, whether DNSE treats "to" as inclusive or not.
func closedInWindow(in []lightspeed.OHLC, start, end, now time.Time) ([]domain.OHLC, error) {
	out := make([]domain.OHLC, 0, len(in))
	for _, o := range in {
		c := toDomain(o)
		if c.OpenTime.Before(start) || !c.OpenTime.Before(end) || c.CloseTime.After(now) {
			continue
		}
		if err := checkAligned(c, o.Resolution); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// checkAligned rejects intraday OHLC whose period does not start where trade
// aggregation would start it. Mixing the two would put overlapping periods in
// the backtest data. Daily and weekly periods follow the exchange calendar and
// are not checked.
func checkAligned(c domain.OHLC, resolution lightspeed.Resolution) error {
	d := resolution.Duration()
	if d > time.Hour || c.OpenTime.Equal(c.OpenTime.Truncate(d)) {
		return nil
	}
	return fmt.Errorf("DNSE OHLC opening at %s is not aligned to %s periods",
		c.OpenTime.Format(time.RFC3339), resolution)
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
