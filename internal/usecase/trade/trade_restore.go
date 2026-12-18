package trade

import (
	"slices"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// Restore loads live OHLC saved before a restart.
//   - OHLC whose period is still running at now become live again.
//   - OHLC whose period has ended are returned, so the caller can save and publish them as closed.
//
// OHLC for a resolution this use case does not aggregate are ignored.
// If an OHLC is already live for the same symbol and resolution, the newer one is kept.
func (u *UseCase) Restore(saved []domain.OHLC, now time.Time) []domain.OHLC {
	u.mu.Lock()
	defer u.mu.Unlock()

	var closed []domain.OHLC
	for _, o := range saved {
		r := lightspeed.Resolution(o.Resolution)
		if o.Symbol == "" || o.OpenTime.IsZero() || !slices.Contains(u.resolutions, r) {
			continue
		}
		if !o.CloseTime.After(now) {
			closed = append(closed, o)
			continue
		}

		key := ohlcKey{symbol: o.Symbol, resolution: r}
		if current := u.live[key]; current != nil && !isNewer(o, *current) {
			continue
		}

		restored := o
		u.live[key] = &restored
	}
	return closed
}

// isNewer reports whether a is a later state than b: a later period, or the
// same period with more volume, since volume only grows within a period.
func isNewer(a, b domain.OHLC) bool {
	if !a.OpenTime.Equal(b.OpenTime) {
		return a.OpenTime.After(b.OpenTime)
	}
	return a.Volume > b.Volume
}
