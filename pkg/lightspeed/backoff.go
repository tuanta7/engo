package lightspeed

import (
	"context"
	"math/rand/v2"
	"time"
)

// Backoff grows exponentially from Base to Max, with jitter so that clients
// disconnected together do not come back together.
type Backoff struct {
	Base time.Duration
	Max  time.Duration
}

// Delay returns how long to wait before retry number attempt, starting at 1.
func (b Backoff) Delay(attempt int) time.Duration {
	if attempt < 1 || b.Base <= 0 {
		return 0
	}
	delay := b.Base
	for range attempt - 1 {
		if delay >= b.Max {
			break
		}
		delay *= 2
	}
	delay = min(delay, b.Max)
	return delay/2 + rand.N(delay/2+1)
}

func (b Backoff) Wait(ctx context.Context, attempt int) error {
	timer := time.NewTimer(b.Delay(attempt))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
