package websocket

import (
	"context"
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

// TradeChannel returns the "tick.{board}.{encoding}" channel name.
func TradeChannel(board lightspeed.BoardID, enc Encoding) string {
	return fmt.Sprintf("tick.%s.%s", board, enc)
}

// TradeExtraChannel returns the "tick_extra.{board}.{encoding}" channel name.
func TradeExtraChannel(board lightspeed.BoardID, enc Encoding) string {
	return fmt.Sprintf("tick_extra.%s.%s", board, enc)
}

// SubscribeTrades streams matched trades for symbols on board. The handler
// receives trades of every board subscribed through this client; it replaces
// any handler set by an earlier SubscribeTrades call.
func (c *Client) SubscribeTrades(ctx context.Context, symbols []string, board lightspeed.BoardID, h Handler[lightspeed.Trade]) error {
	if err := validateBoard(symbols, board); err != nil {
		return err
	}
	if err := setHandler(c, MessageTypeTrade, h); err != nil {
		return err
	}
	return c.Subscribe(ctx, Channel{Name: TradeChannel(board, c.cfg.Encoding), Symbols: symbols})
}

// SubscribeTradeExtra streams trades with side and average price.
func (c *Client) SubscribeTradeExtra(ctx context.Context, symbols []string, board lightspeed.BoardID, h Handler[lightspeed.TradeExtra]) error {
	if err := validateBoard(symbols, board); err != nil {
		return err
	}
	if err := setHandler(c, MessageTypeTradeExtra, h); err != nil {
		return err
	}
	return c.Subscribe(ctx, Channel{Name: TradeExtraChannel(board, c.cfg.Encoding), Symbols: symbols})
}

func validateBoard(symbols []string, board lightspeed.BoardID) error {
	if len(symbols) == 0 {
		return fmt.Errorf("%s at least one symbol is required", errPrefix)
	}
	if !board.Valid() {
		return fmt.Errorf("%s invalid board %q", errPrefix, board)
	}
	return nil
}
