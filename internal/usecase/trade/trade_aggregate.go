package trade

import (
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type LiveOHLC struct {
	OHLC   domain.OHLC
	Closed bool
}

// Aggregate adds t to the live OHLC of every resolution. For each resolution it returns
// the OHLC that t closed, if t starts a new period, also include the OHLC t was added to.
func (u *UseCase) Aggregate(t domain.Trade) ([]LiveOHLC, error) {
	if err := validate(t); err != nil {
		return nil, fmt.Errorf("aggregate trade: %w", err)
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	liveCandles := make([]LiveOHLC, 0, len(u.resolutions))
	for _, r := range u.resolutions {
		key := ohlcKey{symbol: t.Symbol, resolution: r}
		openTime := t.Time.UTC().Truncate(r.Duration())

		latest := u.live[key]
		switch {
		case latest == nil:
		case openTime.Before(latest.OpenTime):
			continue // a trade older than the live period is ignored.
		case openTime.After(latest.OpenTime):
			liveCandles = append(liveCandles, LiveOHLC{OHLC: *latest, Closed: true})
			latest = nil
		}

		if latest == nil {
			latest = &domain.OHLC{
				Symbol:     t.Symbol,
				Resolution: string(r),
				OpenTime:   openTime,
				CloseTime:  openTime.Add(r.Duration()),
				Open:       t.Price,
				High:       t.Price,
				Low:        t.Price,
			}
			u.live[key] = latest
		}

		latest.High = max(latest.High, t.Price)
		latest.Low = min(latest.Low, t.Price)
		latest.Close = t.Price
		latest.Volume += t.Quantity

		liveCandles = append(liveCandles, LiveOHLC{OHLC: *latest})
	}
	return liveCandles, nil
}

// CloseExpired closes and returns every live OHLC whose period ended at or before now.
// Call it on a timer so that symbols without new trades still get their OHLC closed.
func (u *UseCase) CloseExpired(now time.Time) []domain.OHLC {
	u.mu.Lock()
	defer u.mu.Unlock()

	var closed []domain.OHLC
	for key, o := range u.live {
		if !o.CloseTime.After(now) {
			closed = append(closed, *o)
			delete(u.live, key)
		}
	}
	return closed
}

func (u *UseCase) Live(symbol string, resolution lightspeed.Resolution) (domain.OHLC, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()

	o, ok := u.live[ohlcKey{symbol: symbol, resolution: resolution}]
	if !ok {
		return domain.OHLC{}, false
	}
	return *o, true
}

func validate(t domain.Trade) error {
	switch {
	case t.Symbol == "":
		return errors.New("missing symbol")
	case t.Price <= 0:
		return fmt.Errorf("invalid price %v", t.Price)
	case t.Quantity <= 0:
		return fmt.Errorf("invalid quantity %d", t.Quantity)
	case t.Time.IsZero():
		return errors.New("missing time")
	}
	return nil
}
