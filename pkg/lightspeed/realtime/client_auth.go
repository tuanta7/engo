package realtime

import (
	"context"

	"github.com/coder/websocket"
	"github.com/tuanta7/engo/pkg/lightspeed/auth"
)

func (c *Client) Authenticate(ctx context.Context) (string, error) {
	signature, timestamp, nonce := auth.GenerateWebSocketSignature(c.config.APIKey, c.config.APISecret)
	payload := map[string]any{
		"action":    "auth",
		"api_key":   c.config.APIKey,
		"signature": signature,
		"timestamp": timestamp,
		"nonce":     nonce,
	}

	encoder := NewEncoder(c.config.Encoding)
	b, err := encoder.Encode(payload)
	if err != nil {
		return "", err
	}

	if err := c.conn.Write(ctx, websocket.MessageText, b); err != nil {
		return "", err
	}

	_, b, err = c.conn.Read(ctx)
	if err != nil {
		return "", err
	}

	return "", nil
}
