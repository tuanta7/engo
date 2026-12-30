// Package websocket is the DNSE OpenAPI real-time market data client,
// mirroring dnse/websocket in the Python SDK:
// https://developers.dnse.com.vn/docs/guide/market-data/connect/
//
// Run reconnects and subscribes again after a lost connection. Messages sent by
// the server in between are gone; use WithOnReconnect to recover them over REST.
package websocket

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	ws "github.com/coder/websocket"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"go.uber.org/zap"
)

const errPrefix = "lightspeed/websocket:"

var (
	ErrNotConnected      = errors.New(errPrefix + " not connected")
	ErrConnectionExpired = errors.New(errPrefix + " connection expired")
	ErrClosed            = errors.New(errPrefix + " client closed")
)

// stableConnectionAge is how long a connection must live before the reconnect
// backoff starts over.
const stableConnectionAge = time.Minute

var reconnectBackoff = lightspeed.Backoff{Base: time.Second, Max: 30 * time.Second}

// ServerError is an {"action":"error"} message from the server.
type ServerError struct {
	Code    string
	Message string
}

func (e *ServerError) Error() string {
	return fmt.Sprintf("%s server error %s: %s", errPrefix, e.Code, e.Message)
}

// AuthError means the server rejected the credentials.
type AuthError struct {
	Code    string
	Message string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("%s auth failed: %s: %s", errPrefix, e.Code, e.Message)
}

type handlerError struct {
	messageType MessageType
	err         error
}

func (e *handlerError) Error() string {
	return fmt.Sprintf("%s handle %q message: %v", errPrefix, e.messageType, e.err)
}

func (e *handlerError) Unwrap() error { return e.err }

type Client struct {
	cfg    Config
	closed atomic.Bool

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
	if err := c.open(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Client) Encoding() Encoding {
	return c.cfg.Encoding
}

// Close ends Run, which then returns ErrClosed.
func (c *Client) Close() error {
	c.closed.Store(true)
	conn := c.takeConnection()
	if conn == nil {
		return nil
	}
	return conn.Close(ws.StatusNormalClosure, "closing connection")
}

func (c *Client) open(ctx context.Context) error {
	if err := c.connect(ctx); err != nil {
		return err
	}
	if err := c.authenticate(ctx); err != nil {
		c.dropConnection()
		return err
	}
	return nil
}

// dropConnection skips the close handshake, which would wait several seconds
// for a server that is already gone.
func (c *Client) dropConnection() {
	if conn := c.takeConnection(); conn != nil {
		_ = conn.CloseNow()
	}
}

func (c *Client) takeConnection() *ws.Conn {
	c.mu.Lock()
	defer c.mu.Unlock()
	conn := c.conn
	c.conn = nil
	return conn
}

// Run dispatches messages to the registered handlers and reconnects whenever
// the connection is lost. It returns when ctx is done, Close is called, a
// handler fails, or the server rejects the credentials or a request.
func (c *Client) Run(ctx context.Context) error {
	attempt := 0
	for {
		connectedAt := time.Now()
		err := c.serve(ctx)
		if err := c.stopReason(ctx, err); err != nil {
			return err
		}

		if time.Since(connectedAt) >= stableConnectionAge {
			attempt = 0
		}
		c.cfg.Logger.Warn("connection lost", zap.Error(err))
		if attempt, err = c.reconnect(ctx, attempt); err != nil {
			return err
		}
		if c.cfg.OnReconnect != nil {
			c.cfg.OnReconnect()
		}
	}
}

// reconnect retries until it succeeds, and returns the number of attempts to
// continue the backoff from.
func (c *Client) reconnect(ctx context.Context, attempt int) (int, error) {
	for {
		if err := c.cfg.ReconnectBackoff.Wait(ctx, attempt); err != nil {
			return attempt, err
		}
		attempt++

		err := c.open(ctx)
		if err == nil {
			if err = c.Resubscribe(ctx); err == nil {
				c.cfg.Logger.Info("reconnected", zap.Int("attempt", attempt))
				return attempt, nil
			}
			c.dropConnection()
		}
		if err := c.stopReason(ctx, err); err != nil {
			return attempt, err
		}
		c.cfg.Logger.Warn("reconnect failed", zap.Int("attempt", attempt), zap.Error(err))
	}
}

// stopReason returns the error Run must stop with, or nil when err only means
// that the connection was lost.
func (c *Client) stopReason(ctx context.Context, err error) error {
	var (
		authErr    *AuthError
		serverErr  *ServerError
		handlerErr *handlerError
	)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case c.closed.Load():
		return ErrClosed
	case errors.As(err, &authErr), errors.As(err, &serverErr), errors.As(err, &handlerErr):
		return err
	default:
		return nil
	}
}

// serve uses one connection until it fails, then closes it.
func (c *Client) serve(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
		c.dropConnection()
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
		c.dropConnection()
		return fmt.Errorf("%s welcome: %w", errPrefix, err)
	}
	sessionID := welcome.SessionID
	if sessionID == "" {
		sessionID = welcome.SID
	}
	if welcome.Action != "welcome" || sessionID == "" {
		c.dropConnection()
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
