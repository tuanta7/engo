package marketdata

import (
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
)

type OHLCClosedMessage struct {
	Time        int64   `json:"time"`
	Open        float64 `json:"open"`
	High        float64 `json:"high"`
	Low         float64 `json:"low"`
	Close       float64 `json:"close"`
	Volume      int64   `json:"volume"`
	Symbol      string  `json:"symbol"`
	Resolution  string  `json:"resolution"`
	LastUpdated int64   `json:"lastUpdated"`
	Type        string  `json:"type"`
}

func OHLCClosedChannel(resolution string, encoding realtime.Encoding) string {
	return fmt.Sprintf("ohlc_closed.%s.%s", resolution, encoding)
}
