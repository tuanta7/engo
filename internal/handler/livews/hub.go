// Package livews serves live market data to priceboard clients. Clients
// subscribe to topics, and the hub fans out every update it is given and
// replays the latest one to new subscribers.
package livews

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	ws "github.com/coder/websocket"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/otelx"
)

const maxTopicsPerConnection = 200

type HubConfig struct {
	// OriginPatterns lists the browser origins allowed to connect besides the
	// server's own host, such as "localhost:3000" or "*.example.com".
	OriginPatterns []string
}

type Hub struct {
	cfg    HubConfig
	logger *otelx.Logger

	ctx    context.Context // cancelled by Close
	cancel context.CancelFunc
	wg     sync.WaitGroup // connections being served

	mu          sync.Mutex
	connections map[*connection]struct{}
	topics      map[string]map[*connection]struct{}
	latest      map[string]latestOHLC
}

type latestOHLC struct {
	update domain.OHLCUpdate
	frame  []byte
}

func NewHub(cfg HubConfig, logger *otelx.Logger) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		cfg:         cfg,
		logger:      logger,
		ctx:         ctx,
		cancel:      cancel,
		connections: make(map[*connection]struct{}),
		topics:      make(map[string]map[*connection]struct{}),
		latest:      make(map[string]latestOHLC),
	}
}

// PublishOHLC sends update to its topic's subscribers and records it as the
// latest, unless something newer is already recorded.
func (h *Hub) PublishOHLC(update domain.OHLCUpdate) {
	topic := OHLCTopic(update.Resolution, update.Symbol)
	frame, err := json.Marshal(response{Type: typeOHLC, Topic: topic, Data: update})
	if err != nil {
		h.logger.Error("encode OHLC", otelx.String("topic", topic), otelx.Error(err))
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	current, exists := h.latest[topic]
	switch {
	case !exists || supersedes(update, current.update):
		h.latest[topic] = latestOHLC{update: update, frame: frame}
	case !completesOlderPeriod(update, current.update):
		return
	}
	for c := range h.topics[topic] {
		c.enqueue(frame)
	}
}

// Resync tells every client to load the history again.
func (h *Hub) Resync() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.connections {
		h.queue(c, response{Type: typeResync})
	}
}

// ServeHTTP upgrades the request to a WebSocket and serves it until the
// client disconnects, falls behind, or the hub is closed.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.ctx.Err() != nil {
		http.Error(w, "server shutting down", http.StatusServiceUnavailable)
		return
	}
	conn, err := ws.Accept(w, r, &ws.AcceptOptions{OriginPatterns: h.cfg.OriginPatterns})
	if err != nil {
		h.logger.Debug("reject WebSocket", otelx.String("remote", r.RemoteAddr), otelx.Error(err))
		return // Accept has written the HTTP error
	}

	c := newConnection(conn)
	if !h.register(c) { // closed during the handshake
		conn.Close(ws.StatusGoingAway, "server shutting down")
		return
	}
	defer h.wg.Done()
	defer h.unregister(c)

	var loops sync.WaitGroup
	loops.Go(func() { c.readLoop(func(data []byte) { h.handleRequest(c, data) }) })
	loops.Go(c.writeLoop)

	select {
	case <-c.done:
	case <-h.ctx.Done():
		c.stop(ws.StatusGoingAway, "server shutting down")
	}
	// Close sends the close frame and unblocks readLoop.
	conn.Close(c.code, c.reason)
	loops.Wait()
}

// Close disconnects every client and waits for their connections to finish.
// New connections are refused afterwards.
func (h *Hub) Close() {
	h.cancel()
	h.wg.Wait()
}

// register reports false once the hub is closed.
func (h *Hub) register(c *connection) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx.Err() != nil {
		return false
	}
	h.wg.Add(1)
	h.connections[c] = struct{}{}
	return true
}

func (h *Hub) unregister(c *connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.connections, c)
	for topic := range c.topics {
		h.removeSubscriber(topic, c)
	}
}

func (h *Hub) handleRequest(c *connection, data []byte) {
	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		h.sendError(c, "invalid JSON request")
		return
	}

	topics := make([]string, 0, len(req.Topics))
	for _, t := range req.Topics {
		topic, err := parseTopic(t)
		if err != nil {
			h.sendError(c, err.Error())
			return
		}
		topics = append(topics, topic)
	}
	if len(topics) == 0 {
		h.sendError(c, "topics must not be empty")
		return
	}

	switch req.Action {
	case actionSubscribe:
		h.subscribe(c, topics)
	case actionUnsubscribe:
		h.unsubscribe(c, topics)
	default:
		h.sendError(c, fmt.Sprintf("unknown action %q", req.Action))
	}
}

// subscribe adds c to topics, then queues the acknowledgement and the latest
// OHLC of each topic. All of it happens under the lock, so no update can be
// queued between the snapshot and the subscription.
func (h *Hub) subscribe(c *connection, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	added := 0
	for _, t := range topics {
		if _, ok := c.topics[t]; !ok {
			added++
		}
	}
	if len(c.topics)+added > maxTopicsPerConnection {
		h.queue(c, response{Type: typeError, Message: fmt.Sprintf("at most %d topics per connection", maxTopicsPerConnection)})
		return
	}

	for _, t := range topics {
		c.topics[t] = struct{}{}
		subs := h.topics[t]
		if subs == nil {
			subs = make(map[*connection]struct{})
			h.topics[t] = subs
		}
		subs[c] = struct{}{}
	}

	h.queue(c, response{Type: typeSubscribed, Topics: topics})
	for _, t := range topics {
		if latest, ok := h.latest[t]; ok {
			c.enqueue(latest.frame)
		}
	}
}

func (h *Hub) unsubscribe(c *connection, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, t := range topics {
		delete(c.topics, t)
		h.removeSubscriber(t, c)
	}
	h.queue(c, response{Type: typeUnsubscribed, Topics: topics})
}

// removeSubscriber must be called with h.mu held.
func (h *Hub) removeSubscriber(topic string, c *connection) {
	subs := h.topics[topic]
	delete(subs, c)
	if len(subs) == 0 {
		delete(h.topics, topic)
	}
}

func (h *Hub) sendError(c *connection, message string) {
	h.queue(c, response{Type: typeError, Message: message})
}

func (h *Hub) queue(c *connection, resp response) {
	frame, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("encode response", otelx.String("type", resp.Type), otelx.Error(err))
		return
	}
	c.enqueue(frame)
}
