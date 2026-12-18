package websocket

import (
	"context"
	"sync"
	"time"

	ws "github.com/coder/websocket"
)

const (
	sendBufferSize = 256
	writeTimeout   = 10 * time.Second
	pingInterval   = 30 * time.Second
	maxRequestSize = 4096
)

// stream is one WebSocket connection.
type stream struct {
	conn *ws.Conn
	send chan []byte

	// topics is guarded by the hub's mutex.
	topics map[string]struct{}

	stopOnce sync.Once
	done     chan struct{}
	code     ws.StatusCode
	reason   string
}

func newClient(conn *ws.Conn) *stream {
	return &stream{
		conn:   conn,
		send:   make(chan []byte, sendBufferSize),
		topics: make(map[string]struct{}),
		done:   make(chan struct{}),
	}
}

// stop asks the connection to close with code and reason. Only the first call
// counts. The close itself happens in Hub.ServeHTTP.
func (c *stream) stop(code ws.StatusCode, reason string) {
	c.stopOnce.Do(func() {
		c.code, c.reason = code, reason
		close(c.done)
	})
}

// enqueue queues frame without blocking. A client that falls a whole buffer
// behind is disconnected, because it would otherwise miss updates silently.
func (c *stream) enqueue(frame []byte) {
	select {
	case c.send <- frame:
	default:
		c.stop(ws.StatusPolicyViolation, "client too slow")
	}
}

// readLoop passes each request to handle until the connection fails or is
// closed. It must not use a cancellable context: coder/websocket drops the
// connection without a close frame when the context of a Read is cancelled.
func (c *stream) readLoop(handle func(data []byte)) {
	c.conn.SetReadLimit(maxRequestSize)
	for {
		_, data, err := c.conn.Read(context.Background())
		if err != nil {
			c.stop(ws.StatusNormalClosure, "")
			return
		}
		handle(data)
	}
}

// writeLoop writes and sends frames,
// frames are queued so a slow connection never blocks the hub.
func (c *stream) writeLoop() {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case frame := <-c.send:
			if err := c.withTimeout(func(ctx context.Context) error {
				return c.conn.Write(ctx, ws.MessageText, frame)
			}); err != nil {
				c.stop(ws.StatusGoingAway, "write failed")
				return
			}
		case <-ticker.C:
			if err := c.withTimeout(c.conn.Ping); err != nil {
				c.stop(ws.StatusGoingAway, "ping failed")
				return
			}
		}
	}
}

func (c *stream) withTimeout(fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	return fn(ctx)
}
