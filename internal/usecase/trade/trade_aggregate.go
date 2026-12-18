package trade

import (
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// OHLCUpdate is an OHLC that changed. Closed is true when its period is over
// and it will not change again.
type OHLCUpdate struct {
	OHLC   domain.OHLC
	Closed bool
}

// Aggregate adds t to the live OHLC of every resolution. For each resolution it
// returns the OHLC that t closed, if t starts a new period, followed by the OHLC
// t was added to. A trade older than the live period is ignored.
func (u *UseCase) Aggregate(t domain.Trade) ([]OHLCUpdate, error) {
	if err := validate(t); err != nil {
		return nil, fmt.Errorf("aggregate trade: %w", err)
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	updates := make([]OHLCUpdate, 0, len(u.resolutions))
	for _, r := range u.resolutions {
		key := ohlcKey{symbol: t.Symbol, resolution: r}
		openTime := t.Time.UTC().Truncate(r.Duration())

		current := u.live[key]
		switch {
		case current == nil:
		case openTime.Before(current.OpenTime):
			continue // late trade for a period that is already closed
		case openTime.After(current.OpenTime):
			updates = append(updates, OHLCUpdate{OHLC: *current, Closed: true})
			current = nil
		}

		if current == nil {
			current = &domain.OHLC{
				Symbol:     t.Symbol,
				Resolution: string(r),
				OpenTime:   openTime,
				CloseTime:  openTime.Add(r.Duration()),
				Open:       t.Price,
				High:       t.Price,
				Low:        t.Price,
			}
			u.live[key] = current
		}

		current.High = max(current.High, t.Price)
		current.Low = min(current.Low, t.Price)
		current.Close = t.Price
		current.Volume += t.Quantity

		updates = append(updates, OHLCUpdate{OHLC: *current})
	}
	return updates, nil
}

// CloseExpired closes and returns every live OHLC whose period ended at or
// before now. Call it on a timer so that symbols without new trades still get
// their OHLC closed.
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

// Live returns the live OHLC for symbol and resolution, if there is one.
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
