package trade

import (
	"fmt"
	"sync"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type UseCase struct {
	resolutions []lightspeed.Resolution

	mu   sync.Mutex
	live map[ohlcKey]*domain.OHLC
}

type ohlcKey struct {
	symbol     string
	resolution lightspeed.Resolution
}

func NewUseCase(resolutions ...lightspeed.Resolution) (*UseCase, error) {
	if len(resolutions) == 0 {
		return nil, fmt.Errorf("at least one resolution is required")
	}
	for _, r := range resolutions {
		// supports resolutions up to 1H, longer ones should use candles
		if !r.Valid() || r.Duration() > lightspeed.Resolution1Hour.Duration() {
			return nil, fmt.Errorf("unsupported resolution %q for trade aggregation", r)
		}
	}

	return &UseCase{
		resolutions: resolutions,
		live:        make(map[ohlcKey]*domain.OHLC),
	}, nil
}
