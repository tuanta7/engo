package ingest

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// Aggregator builds live OHLC from trades.
type Aggregator struct {
	resolutions []lightspeed.Resolution

	mu         sync.Mutex
	series     map[seriesKey]*series
	lastTrades map[string]domain.Trade // by symbol
}

type seriesKey struct {
	symbol     string
	resolution lightspeed.Resolution
}

type series struct {
	live           *domain.OHLC
	lastClosedOpen time.Time // open time of the last closed period
}

type AddResult struct {
	Updates []domain.OHLCUpdate
	// MissedShares is the volume traded since the previous trade of the day
	// that never reached us.
	MissedShares int64
}

func NewAggregator(resolutions ...lightspeed.Resolution) (*Aggregator, error) {
	if len(resolutions) == 0 {
		return nil, errors.New("at least one resolution is required")
	}
	for _, r := range resolutions {
		// Longer periods do not start at a multiple of their length.
		if !r.Valid() || r.Duration() > time.Hour {
			return nil, fmt.Errorf("unsupported resolution %q for trade aggregation", r)
		}
	}
	return &Aggregator{
		resolutions: resolutions,
		series:      make(map[seriesKey]*series),
		lastTrades:  make(map[string]domain.Trade),
	}, nil
}

// Add applies t to the live OHLC of every resolution. When t starts a new
// period, the update closing the previous one comes first. A trade that was
// already applied changes nothing.
func (a *Aggregator) Add(t domain.Trade) (AddResult, error) {
	if err := validate(t); err != nil {
		return AddResult{}, fmt.Errorf("aggregate trade: %w", err)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	last, hasLast := a.lastTrades[t.Symbol]
	day, lastDay := domain.TradingDay(t.Time), domain.TradingDay(last.Time)
	continuesDay := hasLast && day.Equal(lastDay)
	if hasLast && day.Before(lastDay) || continuesDay && t.DayVolume <= last.DayVolume {
		return AddResult{}, nil
	}
	a.lastTrades[t.Symbol] = t

	var result AddResult
	if continuesDay {
		result.MissedShares = max(0, t.DayVolume-t.Quantity-last.DayVolume)
	}

	for _, r := range a.resolutions {
		s := a.seriesOf(seriesKey{t.Symbol, r})
		openTime := t.Time.UTC().Truncate(r.Duration())
		if !openTime.After(s.lastClosedOpen) || s.live != nil && openTime.Before(s.live.OpenTime) {
			continue
		}

		if s.live != nil && openTime.After(s.live.OpenTime) {
			result.Updates = append(result.Updates, s.close())
		}
		if s.live == nil {
			s.live = openPeriod(t, r, openTime)
		}

		s.live.High = max(s.live.High, t.Price)
		s.live.Low = min(s.live.Low, t.Price)
		s.live.Close = t.Price
		s.live.Volume += t.Quantity
		if !last.Time.Before(openTime) {
			// Everything missed was traded within this period.
			s.live.Volume += result.MissedShares
		}
		result.Updates = append(result.Updates, domain.OHLCUpdate{OHLC: *s.live, State: domain.OHLCLive})
	}
	return result, nil
}

// Merge completes the live period with DNSE's own OHLC of it, after trades
// were missed. It reports false when o adds nothing or its period is over.
func (a *Aggregator) Merge(o domain.OHLC, now time.Time) (domain.OHLCUpdate, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	s := a.seriesOf(seriesKey{o.Symbol, lightspeed.Resolution(o.Resolution)})
	if !o.CloseTime.After(now) || !o.OpenTime.After(s.lastClosedOpen) {
		return domain.OHLCUpdate{}, false
	}
	if s.live == nil {
		s.live = &o
		return domain.OHLCUpdate{OHLC: o, State: domain.OHLCLive}, true
	}
	if !s.live.OpenTime.Equal(o.OpenTime) {
		return domain.OHLCUpdate{}, false
	}

	merged := *s.live
	merged.Open = o.Open
	merged.High = max(merged.High, o.High)
	merged.Low = min(merged.Low, o.Low)
	merged.Volume = max(merged.Volume, o.Volume)
	if merged.SameValues(*s.live) {
		return domain.OHLCUpdate{}, false
	}
	*s.live = merged
	return domain.OHLCUpdate{OHLC: merged, State: domain.OHLCLive}, true
}

// CloseEnded closes every live period that ended at or before now, so symbols
// without new trades still get their OHLC closed.
func (a *Aggregator) CloseEnded(now time.Time) []domain.OHLCUpdate {
	a.mu.Lock()
	defer a.mu.Unlock()

	var closed []domain.OHLCUpdate
	for _, s := range a.series {
		if s.live != nil && !s.live.CloseTime.After(now) {
			closed = append(closed, s.close())
		}
	}
	return closed
}

func (a *Aggregator) seriesOf(key seriesKey) *series {
	s := a.series[key]
	if s == nil {
		s = &series{}
		a.series[key] = s
	}
	return s
}

func (s *series) close() domain.OHLCUpdate {
	closed := domain.OHLCUpdate{OHLC: *s.live, State: domain.OHLCClosed}
	s.lastClosedOpen = s.live.OpenTime
	s.live = nil
	return closed
}

func openPeriod(t domain.Trade, r lightspeed.Resolution, openTime time.Time) *domain.OHLC {
	return &domain.OHLC{
		Symbol:     t.Symbol,
		Resolution: string(r),
		OpenTime:   openTime,
		CloseTime:  openTime.Add(r.Duration()),
		Open:       t.Price,
		High:       t.Price,
		Low:        t.Price,
	}
}

func validate(t domain.Trade) error {
	switch {
	case t.Symbol == "":
		return errors.New("missing symbol")
	case t.Price <= 0:
		return fmt.Errorf("invalid price %v", t.Price)
	case t.Quantity <= 0:
		return fmt.Errorf("invalid quantity %d", t.Quantity)
	case t.DayVolume < t.Quantity:
		return fmt.Errorf("day volume %d is below quantity %d", t.DayVolume, t.Quantity)
	case t.Time.IsZero():
		return errors.New("missing time")
	}
	return nil
}
