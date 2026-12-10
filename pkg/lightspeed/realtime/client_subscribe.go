package realtime

import (
	"context"
	"fmt"
	"slices"
	"sync"
)

// RegisterHandler should be called before Run starts
func (c *Client) RegisterHandler(t ChannelType, handler HandlerFunc) error {
	if !t.IsValid() {
		return fmt.Errorf("dnse websocket: unsupported channel type %q", t)
	} else if handler == nil {
		return fmt.Errorf("dnse websocket: nil handler for channel type %q", t)
	}

	c.mu.Lock()
	c.handlers[t] = handler
	c.mu.Unlock()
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
	channels := c.subs.Channels()
	return c.write(ctx, map[string]any{
		"action":   "subscribe",
		"channels": channels,
	})
}

func (c *Client) handleSubscribed(raw []byte) error {
	var response struct {
		Channel string   `json:"channel"`
		Status  string   `json:"status"`
		Symbols []string `json:"symbols"`
	}
	if err := NewDecoder(c.cfg.Encoding).Decode(raw, &response); err != nil {
		return fmt.Errorf("dnse websocket: decode subscribed message: %w", err)
	}

	// Some server acknowledgments contain only {"action":"subscribed"}.
	if response.Channel == "" || (response.Status != "" && response.Status != "active") {
		return nil
	}

	c.subs.add(Channel{
		Name:    response.Channel,
		Symbols: response.Symbols,
	})
	return nil
}

type Channel struct {
	Name    string   `json:"name"` // resolution, encoding, board_id etc.
	Symbols []string `json:"symbols"`
}

type Subscription struct {
	mu sync.RWMutex
	ch map[string]Channel
}

func (s *Subscription) Channels() []Channel {
	channels := []Channel{}

	s.mu.RLock()
	for _, v := range s.ch {
		v.Symbols = slices.Clone(v.Symbols)
		channels = append(channels, v)
	}
	s.mu.RUnlock()

	return channels
}

func (s *Subscription) add(channel Channel) {
	channel.Symbols = slices.Clone(channel.Symbols)

	s.mu.Lock()
	s.ch[channel.Name] = channel
	s.mu.Unlock()
}
