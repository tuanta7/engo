package lightspeed

import (
	"fmt"
	"time"
)

// Resolution is the OHLC timeframe, as used in the "ohlc.{resolution}" channels
// and the "resolution" query parameter of the OHLC history API.
type Resolution string

const (
	Resolution1Minute   Resolution = "1"
	Resolution3Minutes  Resolution = "3"
	Resolution5Minutes  Resolution = "5"
	Resolution15Minutes Resolution = "15"
	Resolution30Minutes Resolution = "30"
	Resolution1Hour     Resolution = "1H"
	Resolution1Day      Resolution = "1D"
	Resolution1Week     Resolution = "1W"
)

// Resolutions lists every supported resolution, shortest first.
var Resolutions = []Resolution{
	Resolution1Minute,
	Resolution3Minutes,
	Resolution5Minutes,
	Resolution15Minutes,
	Resolution30Minutes,
	Resolution1Hour,
	Resolution1Day,
	Resolution1Week,
}

// ParseResolution converts s into a Resolution, rejecting unsupported values.
func ParseResolution(s string) (Resolution, error) {
	r := Resolution(s)
	if !r.Valid() {
		return "", fmt.Errorf("lightspeed: invalid resolution %q, must be one of %v", s, Resolutions)
	}
	return r, nil
}

func (r Resolution) Valid() bool {
	return r.Duration() > 0
}

// Duration returns the length of one OHLC period, or 0 for an unsupported resolution.
func (r Resolution) Duration() time.Duration {
	switch r {
	case Resolution1Minute:
		return time.Minute
	case Resolution3Minutes:
		return 3 * time.Minute
	case Resolution5Minutes:
		return 5 * time.Minute
	case Resolution15Minutes:
		return 15 * time.Minute
	case Resolution30Minutes:
		return 30 * time.Minute
	case Resolution1Hour:
		return time.Hour
	case Resolution1Day:
		return 24 * time.Hour
	case Resolution1Week:
		return 7 * 24 * time.Hour
	default:
		return 0
	}
}
