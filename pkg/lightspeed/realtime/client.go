package realtime

import (
	"context"
	"fmt"
	"log"

	"github.com/coder/websocket"
)

// Client: https://developers.dnse.com.vn/docs/sdk/build_websocket
type Client struct {
	config ClientConfig
	conn   *websocket.Conn

	sessionID string
	streams   map[string]Stream
}

func NewClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		BaseURL:           baseURL,
		Encoding:          EncodingJSON,
		AutoReconnect:     true,
		MaxRetries:        defaultMaxRetries,
		HeartbeatInterval: defaultHeartbeatInterval,
		Timeout:           defaultTimeout,
	}

	for _, opt := range opts {
		opt(&config)
	}

	return &Client{
		config:  config,
		streams: make(map[string]Stream),
	}
}

func NewSandboxClient(opts ...ClientOption) *Client {
	overrideOpts := append(opts, WithBaseURL(sandboxBaseURL))
	return NewClient(overrideOpts...)
}

func (c *Client) Connect(ctx context.Context) error {
	conn, _, err := websocket.Dial(ctx, c.config.BaseURL, &websocket.DialOptions{})
	if err != nil {
		return err
	}

	isDone := false
	defer func() {
		if !isDone {
			conn.Close(websocket.StatusInternalError, "internal error")
		}
	}()

	_, b, err := conn.Read(ctx)
	if err != nil {
		return fmt.Errorf("dnse websocket: welcome: %w", err)
	}

	var welcome map[string]any
	decoder := NewDecoder(c.config.Encoding)
	if err := decoder.Decode(b, &welcome); err != nil {
		return fmt.Errorf("dnse websocket: welcome decode: %w", err)
	}

	log.Printf("dnse websocket: welcome: %+v", welcome)
	for _, key := range []string{"session_id", "sid"} {
		if sessionID, ok := welcome[key].(string); ok && sessionID != "" {
			c.sessionID = sessionID
		}
	}

	if c.sessionID == "" {
		return fmt.Errorf("dnse websocket: welcome: missing session_id")
	}

	isDone = true
	c.conn = conn
	return nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close(websocket.StatusNormalClosure, "closing connection")
	}
	return nil
}
