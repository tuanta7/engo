package realtime

import (
	"context"
	"fmt"
)

type Channel struct {
	Name    string   `json:"name"`
	Symbols []string `json:"symbols"`
}

func (c *Client) RegisterHandler(t ChannelType, handler HandlerFunc) error {
	if !t.IsValid() {
		return fmt.Errorf("dnse websocket: unsupported channel type %q", t)
	}
	if handler == nil {
		return fmt.Errorf("dnse websocket: nil handler for channel type %q", t)
	}
	c.handlers[t] = handler
	return nil
}

func (c *Client) Subscribe(ctx context.Context, channels []Channel) error {
	return c.write(ctx, map[string]any{
		"action":   "subscribe",
		"channels": channels,
	})
}

func (c *Client) Unsubscribe(ctx context.Context, channels []Channel) error {
	return c.write(ctx, map[string]any{
		"action":   "unsubscribe",
		"channels": channels,
	})
}

func (c *Client) Resubscribe(ctx context.Context) error {
	channels := []Channel{}
	return c.write(ctx, map[string]any{
		"action":   "subscribe",
		"channels": channels,
	})
}
