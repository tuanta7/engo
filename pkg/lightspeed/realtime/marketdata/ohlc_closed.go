package marketdata

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
)

type OHLCClosedHandler func(context.Context, OHLCClosedMessage) error

type OHLCClosedMessage struct {
	Time        int64                 `json:"time"`
	Open        float64               `json:"open"`
	High        float64               `json:"high"`
	Low         float64               `json:"low"`
	Close       float64               `json:"close"`
	Volume      int64                 `json:"volume"`
	Symbol      string                `json:"symbol"`
	Resolution  lightspeed.Resolution `json:"resolution"`
	LastUpdated int64                 `json:"lastUpdated"`
	Type        string                `json:"type"`
}

func OHLCClosedChannel(resolution string, encoding realtime.Encoding) string {
	return fmt.Sprintf("ohlc_closed.%s.%s", resolution, encoding)
}

func RegisterOHLCClosedHandler(c *realtime.Client, handler OHLCClosedHandler) error {
	return c.RegisterHandler(realtime.ChannelTypeOHLCClosed, onOHLCClosed(handler))
}

func onOHLCClosed(handler OHLCClosedHandler) realtime.HandlerFunc {
	return func(ctx context.Context, message []byte) error {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(message, &fields); err != nil {
			return fmt.Errorf("decode OHLC message: %w", err)
		}
		if _, ok := fields["symbol"]; !ok {
			// The stream can include subscription status messages alongside candle data.
			return nil
		}

		var m OHLCClosedMessage
		if err := json.Unmarshal(message, &m); err != nil {
			return fmt.Errorf("decode OHLC message: %w", err)
		}
		if m.Symbol == "" {
			return fmt.Errorf("decode OHLC message: missing symbol")
		}
		if !m.Resolution.Valid() {
			return fmt.Errorf("decode OHLC message: invalid resolution %q", m.Resolution)
		}
		if m.Time <= 0 {
			return fmt.Errorf("decode OHLC message: invalid candle time %d", m.Time)
		}

		return handler(ctx, m)
	}
}
