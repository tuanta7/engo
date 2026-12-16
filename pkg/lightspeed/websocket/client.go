// Package websocket is the DNSE OpenAPI real-time market data client,
// mirroring dnse/websocket in the Python SDK:
// https://developers.dnse.com.vn/docs/guide/market-data/connect/
//
// The client does not reconnect. After Run returns an error, create a new
// Client and subscribe again.
package websocket

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	ws "github.com/coder/websocket"
	"go.uber.org/zap"
)

const errPrefix = "lightspeed/websocket:"

var (
	ErrNotConnected      = errors.New(errPrefix + " not connected")
	ErrConnectionExpired = errors.New(errPrefix + " connection expired")
)

// ServerError is an {"action":"error"} message from the server.
type ServerError struct {
	Code    string
	Message string
}

func (e *ServerError) Error() string {
	return fmt.Sprintf("%s server error %s: %s", errPrefix, e.Code, e.Message)
}

type Client struct {
	cfg Config

	mu       sync.RWMutex
	conn     *ws.Conn
	handlers map[MessageType]rawHandler

	subs subscriptions
}

// NewClient connects, waits for the welcome message and authenticates.
// Call Run to start receiving messages.
func NewClient(ctx context.Context, opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	if !cfg.Encoding.Valid() {
		return nil, fmt.Errorf("%s unsupported encoding %q", errPrefix, cfg.Encoding)
	}

	c := &Client{
		cfg:      cfg,
		handlers: make(map[MessageType]rawHandler),
		subs:     subscriptions{channels: make(map[string]map[string]struct{})},
	}
	if err := c.connect(ctx); err != nil {
		return nil, err
	}
	if err := c.authenticate(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) Encoding() Encoding {
	return c.cfg.Encoding
}

func (c *Client) Close() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.mu.Unlock()

	if conn == nil {
		return nil
	}
	return conn.Close(ws.StatusNormalClosure, "closing connection")
}

// Run sends heartbeats and dispatches messages to the registered handlers
// until ctx is done, the connection fails, or a handler returns an error.
// It closes the connection before returning.
func (c *Client) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
		if err := c.Close(); err != nil {
			c.cfg.Logger.Debug("close connection", zap.Error(err))
		}
	}()

	wg.Go(func() {
		if err := c.heartbeat(runCtx); err != nil && runCtx.Err() == nil {
			c.cfg.Logger.Error("heartbeat failed", zap.Error(err))
			if conn := c.connection(); conn != nil {
				_ = conn.CloseNow() // unblocks the read loop
			}
		}
	})

	for {
		if err := c.readAndDispatch(runCtx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
	}
}

func (c *Client) connection() *ws.Conn {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn
}

type welcomeMessage struct {
	Action    string `json:"action" msgpack:"action"`
	SessionID string `json:"session_id" msgpack:"session_id"`
	SID       string `json:"sid" msgpack:"sid"`
}

func (c *Client) connect(ctx context.Context) error {
	endpoint, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("%s parse base URL: %w", errPrefix, err)
	}
	query := endpoint.Query()
	query.Set("encoding", string(c.cfg.Encoding))
	endpoint.RawQuery = query.Encode()

	dialCtx, cancel := c.withTimeout(ctx)
	defer cancel()

	conn, _, err := ws.Dial(dialCtx, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("%s dial: %w", errPrefix, err)
	}
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	var welcome welcomeMessage
	if err := c.readInto(dialCtx, &welcome); err != nil {
		_ = c.Close()
		return fmt.Errorf("%s welcome: %w", errPrefix, err)
	}
	sessionID := welcome.SessionID
	if sessionID == "" {
		sessionID = welcome.SID
	}
	if welcome.Action != "welcome" || sessionID == "" {
		_ = c.Close()
		return fmt.Errorf("%s unexpected welcome message %+v", errPrefix, welcome)
	}

	c.cfg.Logger.Debug("connected", zap.String("session_id", sessionID))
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
			if err := c.write(ctx, pingMessage{Action: "ping", Timestamp: time.Now().UnixMilli()}); err != nil {
				return err
			}
		}
	}
}

// read returns the next frame, checking it matches the configured encoding.
func (c *Client) read(ctx context.Context) ([]byte, error) {
	conn := c.connection()
	if conn == nil {
		return nil, ErrNotConnected
	}

	frameType, data, err := conn.Read(ctx)
	if err != nil {
		return nil, err
	}
	if frameType != c.cfg.Encoding.frameType() {
		return nil, fmt.Errorf("unexpected frame type %v for %s encoding", frameType, c.cfg.Encoding)
	}
	return data, nil
}

func (c *Client) readInto(ctx context.Context, v any) error {
	data, err := c.read(ctx)
	if err != nil {
		return err
	}
	return c.cfg.Encoding.Unmarshal(data, v)
}

func (c *Client) write(ctx context.Context, v any) error {
	data, err := c.cfg.Encoding.Marshal(v)
	if err != nil {
		return err
	}

	conn := c.connection()
	if conn == nil {
		return ErrNotConnected
	}

	writeCtx, cancel := c.withTimeout(ctx)
	defer cancel()
	return conn.Write(writeCtx, c.cfg.Encoding.frameType(), data)
}

func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.cfg.Timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, c.cfg.Timeout)
}
