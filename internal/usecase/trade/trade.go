package trade

import (
	"fmt"
	"sync"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// UseCase aggregates trades into OHLC for a fixed set of intraday resolutions.
// It keeps the live OHLC of every symbol and resolution in memory and is safe
// for concurrent use.
type UseCase struct {
	resolutions []lightspeed.Resolution

	mu   sync.Mutex
	live map[ohlcKey]*domain.OHLC
}

type ohlcKey struct {
	symbol     string
	resolution lightspeed.Resolution
}

// NewUseCase supports resolutions up to 1H. Daily and weekly periods follow the
// exchange calendar, not fixed UTC boundaries; take those from DNSE instead.
func NewUseCase(resolutions ...lightspeed.Resolution) (*UseCase, error) {
	if len(resolutions) == 0 {
		return nil, fmt.Errorf("at least one resolution is required")
	}
	for _, r := range resolutions {
		if !r.Valid() || r.Duration() > lightspeed.Resolution1Hour.Duration() {
			return nil, fmt.Errorf("unsupported resolution %q for trade aggregation", r)
		}
	}

	return &UseCase{
		resolutions: resolutions,
		live:        make(map[ohlcKey]*domain.OHLC),
	}, nil
}
