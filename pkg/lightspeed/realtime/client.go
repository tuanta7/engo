package realtime

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type HandlerFunc func(ctx context.Context, message []byte) error

// Client: https://developers.dnse.com.vn/docs/sdk/build_websocket
type Client struct {
	mu       sync.RWMutex
	cfg      ClientConfig
	conn     *websocket.Conn
	subs     Subscription
	handlers map[ChannelType]HandlerFunc
}

func NewClient(ctx context.Context, opts ...ClientOption) (*Client, error) {
	client := newClient(opts...)
	if err := client.connect(ctx); err != nil {
		return nil, err
	}

	if _, err := client.authenticate(ctx); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.mu.Unlock()

	if conn != nil {
		return conn.Close(websocket.StatusNormalClosure, "closing connection")
	}
	return nil
}

func (c *Client) connection() *websocket.Conn {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn
}

func newClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		BaseURL:           BaseURL,
		Encoding:          DefaultEncoding,
		HeartbeatInterval: DefaultHeartbeatInterval,
		Timeout:           DefaultTimeout,
	}

	for _, opt := range opts {
		opt(&config)
	}

	return &Client{
		cfg:      config,
		handlers: make(map[ChannelType]HandlerFunc),
		subs: Subscription{
			ch: make(map[string]Channel),
		},
	}
}

func (c *Client) connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return fmt.Errorf("dnse websocket: client is already connected")
	}

	connectCtx, cancel := c.withTimeout(ctx)
	defer cancel()

	endpoint, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("dnse websocket: parse endpoint: %w", err)
	}
	query := endpoint.Query()
	query.Set("encoding", string(c.cfg.Encoding))
	endpoint.RawQuery = query.Encode()

	conn, _, err := websocket.Dial(connectCtx, endpoint.String(), &websocket.DialOptions{})
	if err != nil {
		return err
	}

	connected := false
	defer func() {
		if !connected {
			conn.Close(websocket.StatusInternalError, "internal error")
		}
	}()

	msgType, b, err := conn.Read(connectCtx)
	if err != nil {
		return fmt.Errorf("dnse websocket: welcome: %w", err)
	}
	if msgType != messageType(c.cfg.Encoding) {
		return fmt.Errorf("dnse websocket: welcome: unexpected frame type %v for %s encoding", msgType, c.cfg.Encoding)
	}

	var welcome map[string]any
	decoder := NewDecoder(c.cfg.Encoding)
	if err := decoder.Decode(b, &welcome); err != nil {
		return fmt.Errorf("dnse websocket: welcome decode: %w", err)
	}

	if action, _ := welcome["action"].(string); action != "welcome" {
		return fmt.Errorf("dnse websocket: expected welcome message, got %q", action)
	}
	sessionID, _ := welcome["session_id"].(string)
	if sessionID == "" {
		sessionID, _ = welcome["sid"].(string)
	}
	if sessionID == "" {
		return fmt.Errorf("dnse websocket: welcome: missing session_id")
	}

	log.Printf("dnse websocket: welcome: %+v", welcome)
	connected = true
	c.conn = conn
	return nil
}

func (c *Client) heartbeat(ctx context.Context) error {
	interval := c.cfg.HeartbeatInterval
	if interval <= 0 {
		interval = DefaultHeartbeatInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			err := c.write(ctx, map[string]any{
				"action":    "ping",
				"timestamp": time.Now().UnixMilli(),
			})
			if err != nil {
				return err
			}
		}
	}
}

func (c *Client) read(ctx context.Context) error {
	conn := c.connection()
	if conn == nil {
		return fmt.Errorf("dnse websocket: cannot read before connection is established")
	}

	msgType, raw, err := conn.Read(ctx)
	if err != nil {
		return err
	} else if msgType != messageType(c.cfg.Encoding) {
		return fmt.Errorf("dnse websocket: unexpected frame type %v for %s encoding", msgType, c.cfg.Encoding)
	}

	log.Printf("dnse websocket: received message: %s", string(raw))

	var message map[string]any
	if err := NewDecoder(c.cfg.Encoding).Decode(raw, &message); err != nil {
		return fmt.Errorf("dnse websocket: decode message: %w", err)
	}

	if _, exists := message["T"]; !exists {
		action, _ := message["action"].(string)
		switch action {
		case "ping":
			pong := map[string]any{"action": "pong"}
			if timestamp, exists := message["timestamp"]; exists {
				pong["timestamp"] = timestamp
			}
			return c.write(ctx, pong)
		case "pong", "welcome", "auth_success":
			return nil
		case "connection_expired":
			return fmt.Errorf("dnse websocket: connection expired")
		case "subscribed":
			return c.handleSubscribed(raw)
		case "unsubscribed":
		case "error":
			code, _ := message["code"].(string)
			text, _ := message["message"].(string)
			if code != "" || text != "" {
				return fmt.Errorf("dnse websocket: server error %s: %s", code, text)
			}
			return fmt.Errorf("dnse websocket: server error")
		}
	}

	t, ok := message["T"].(string)
	if !ok {
		return nil
	}

	c.mu.RLock()
	handler := c.handlers[ChannelType(t)]
	c.mu.RUnlock()
	if handler != nil {
		if err := handler(ctx, raw); err != nil {
			return fmt.Errorf("dnse websocket: message handler: %w", err)
		}
	}
	return nil
}

func (c *Client) write(ctx context.Context, payload any) error {
	data, err := NewEncoder(c.cfg.Encoding).Encode(payload)
	if err != nil {
		return err
	}

	conn := c.connection()
	if conn == nil {
		return fmt.Errorf("dnse websocket: cannot write before connection is established")
	}

	writeCtx, cancel := c.withTimeout(ctx)
	defer cancel()
	return conn.Write(writeCtx, messageType(c.cfg.Encoding), data)
}

func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.cfg.Timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, c.cfg.Timeout)
}
