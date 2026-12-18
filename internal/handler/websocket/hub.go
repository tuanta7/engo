// Package websocket serves live market data to priceboard clients. Clients
// subscribe to topics, and the hub fans out every update it is given and
// replays the latest one to new subscribers.
package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	ws "github.com/coder/websocket"
	"github.com/tuanta7/engo/internal/domain"
	"go.uber.org/zap"
)

const maxTopicsPerClient = 200

type HubConfig struct {
	// OriginPatterns lists the browser origins allowed to connect besides the
	// server's own host, such as "localhost:3000" or "*.example.com".
	OriginPatterns []string
}

type Hub struct {
	cfg    HubConfig
	logger *zap.Logger

	ctx    context.Context // cancelled by Close
	cancel context.CancelFunc
	wg     sync.WaitGroup // connections being served

	mu     sync.Mutex
	topics map[string]map[*stream]struct{}
	latest map[string]latestOHLC
}

type latestOHLC struct {
	data  ohlcData
	frame []byte
}

func NewHub(cfg HubConfig, logger *zap.Logger) *Hub {
	if logger == nil {
		logger = zap.NewNop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		cfg:    cfg,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		topics: make(map[string]map[*stream]struct{}),
		latest: make(map[string]latestOHLC),
	}
}

// PublishOHLC records o as the latest OHLC of its topic and sends it to the
// topic's subscribers. An update older than the one already recorded is
// dropped, so replayed snapshots and live updates can arrive in any order.
func (h *Hub) PublishOHLC(o domain.OHLC, closed bool) {
	topic := OHLCTopic(o.Resolution, o.Symbol)
	data := ohlcData{OHLC: o, Closed: closed}
	frame, err := json.Marshal(response{Type: typeOHLC, Topic: topic, Data: data})
	if err != nil {
		h.logger.Error("encode OHLC", zap.String("topic", topic), zap.Error(err))
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if cur, ok := h.latest[topic]; ok && !supersedes(data, cur.data) {
		return
	}
	h.latest[topic] = latestOHLC{data: data, frame: frame}
	for c := range h.topics[topic] {
		c.enqueue(frame)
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
		h.logger.Debug("reject WebSocket", zap.String("remote", r.RemoteAddr), zap.Error(err))
		return // Accept has written the HTTP error
	}

	if !h.register() { // closed during the handshake
		conn.Close(ws.StatusGoingAway, "server shutting down")
		return
	}
	defer h.wg.Done()

	c := newClient(conn)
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

// register counts a new connection, or reports false once the hub is closed.
func (h *Hub) register() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx.Err() != nil {
		return false
	}
	h.wg.Add(1)
	return true
}

// unregister removes c from all its topics.
func (h *Hub) unregister(c *stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for topic := range c.topics {
		h.removeSubscriber(topic, c)
	}
}

func (h *Hub) handleRequest(c *stream, data []byte) {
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
func (h *Hub) subscribe(c *stream, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	added := 0
	for _, t := range topics {
		if _, ok := c.topics[t]; !ok {
			added++
		}
	}
	if len(c.topics)+added > maxTopicsPerClient {
		h.queue(c, response{Type: typeError, Message: fmt.Sprintf("at most %d topics per connection", maxTopicsPerClient)})
		return
	}

	for _, t := range topics {
		c.topics[t] = struct{}{}
		subs := h.topics[t]
		if subs == nil {
			subs = make(map[*stream]struct{})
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

func (h *Hub) unsubscribe(c *stream, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, t := range topics {
		delete(c.topics, t)
		h.removeSubscriber(t, c)
	}
	h.queue(c, response{Type: typeUnsubscribed, Topics: topics})
}

// removeSubscriber must be called with h.mu held.
func (h *Hub) removeSubscriber(topic string, c *stream) {
	subs := h.topics[topic]
	delete(subs, c)
	if len(subs) == 0 {
		delete(h.topics, topic)
	}
}

func (h *Hub) sendError(c *stream, message string) {
	h.queue(c, response{Type: typeError, Message: message})
}

func (h *Hub) queue(c *stream, resp response) {
	frame, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("encode response", zap.String("type", resp.Type), zap.Error(err))
		return
	}
	c.enqueue(frame)
}
