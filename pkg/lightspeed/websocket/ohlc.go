package websocket

import (
	"context"
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

// OHLCChannel returns the "ohlc.{resolution}.{encoding}" channel name.
func OHLCChannel(res lightspeed.Resolution, enc Encoding) string {
	return fmt.Sprintf("ohlc.%s.%s", res, enc)
}

// OHLCClosedChannel returns the "ohlc_closed.{resolution}.{encoding}" channel name.
func OHLCClosedChannel(res lightspeed.Resolution, enc Encoding) string {
	return fmt.Sprintf("ohlc_closed.%s.%s", res, enc)
}

// SubscribeOHLC streams updates of the current, still open, period.
// The handler replaces any handler set by an earlier SubscribeOHLC call.
func (c *Client) SubscribeOHLC(ctx context.Context, symbols []string, res lightspeed.Resolution, h Handler[lightspeed.OHLC]) error {
	if err := validateResolution(symbols, res); err != nil {
		return err
	}
	if err := setHandler(c, MessageTypeOHLC, h); err != nil {
		return err
	}
	return c.Subscribe(ctx, Channel{Name: OHLCChannel(res, c.cfg.Encoding), Symbols: symbols})
}

// SubscribeOHLCClosed streams each period once, when it closes.
// The handler replaces any handler set by an earlier SubscribeOHLCClosed call.
func (c *Client) SubscribeOHLCClosed(ctx context.Context, symbols []string, res lightspeed.Resolution, h Handler[lightspeed.OHLC]) error {
	if err := validateResolution(symbols, res); err != nil {
		return err
	}
	if err := setHandler(c, MessageTypeOHLCClosed, h); err != nil {
		return err
	}
	return c.Subscribe(ctx, Channel{Name: OHLCClosedChannel(res, c.cfg.Encoding), Symbols: symbols})
}

func validateResolution(symbols []string, res lightspeed.Resolution) error {
	if len(symbols) == 0 {
		return fmt.Errorf("%s at least one symbol is required", errPrefix)
	}
	if !res.Valid() {
		return fmt.Errorf("%s invalid resolution %q", errPrefix, res)
	}
	return nil
}
