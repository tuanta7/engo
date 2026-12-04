package realtime

import (
	"context"
	"log"

	"github.com/coder/websocket"
)

type HandlerFunc func(ctx context.Context, message []byte) error

func (c *Client) Subscribe(
	ctx context.Context,
	channel string,
	symbols []string,
	handler HandlerFunc,
) error {
	payload := map[string]any{
		"action": "subscribe",
		"channels": []map[string]any{
			{
				"name":    channel,
				"symbols": symbols,
			},
		},
	}

	encoder := NewEncoder(c.config.Encoding)
	data, err := encoder.Encode(payload)
	if err != nil {
		return err
	}

	if err := c.conn.Write(ctx, websocket.MessageText, data); err != nil {
		return err
	}

	for {
		_, message, err := c.conn.Read(ctx)
		if err != nil {
			return err
		}

		if handler == nil {
			log.Printf("dnse websocket: received message: %s", string(message))
			continue
		}

		if err := handler(ctx, message); err != nil {
			return err
		}
	}
}

func (c *Client) Unsubscribe(ctx context.Context, channel string, symbols []string) error
