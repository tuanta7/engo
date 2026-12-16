package websocket

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Channel is one subscription: a channel name such as "tick.G1.json" and the
// symbols to receive on it.
type Channel struct {
	Name    string   `json:"name" msgpack:"name"`
	Symbols []string `json:"symbols" msgpack:"symbols"`
}

type subscriptionRequest struct {
	Action   string    `json:"action" msgpack:"action"`
	Channels []Channel `json:"channels" msgpack:"channels"`
}

// Subscribe sends a raw subscription request. Prefer the typed Subscribe*
// methods, which also register the message handler.
func (c *Client) Subscribe(ctx context.Context, channels ...Channel) error {
	channels = normalize(channels)
	if err := c.write(ctx, subscriptionRequest{Action: "subscribe", Channels: channels}); err != nil {
		return fmt.Errorf("%s subscribe: %w", errPrefix, err)
	}
	c.subs.add(channels)
	return nil
}

func (c *Client) Unsubscribe(ctx context.Context, channels ...Channel) error {
	channels = normalize(channels)
	if err := c.write(ctx, subscriptionRequest{Action: "unsubscribe", Channels: channels}); err != nil {
		return fmt.Errorf("%s unsubscribe: %w", errPrefix, err)
	}
	c.subs.remove(channels)
	return nil
}

// Resubscribe sends every active subscription again.
func (c *Client) Resubscribe(ctx context.Context) error {
	channels := c.subs.list()
	if len(channels) == 0 {
		return nil
	}
	if err := c.write(ctx, subscriptionRequest{Action: "subscribe", Channels: channels}); err != nil {
		return fmt.Errorf("%s resubscribe: %w", errPrefix, err)
	}
	return nil
}

// Subscriptions returns the active subscriptions.
func (c *Client) Subscriptions() []Channel {
	return c.subs.list()
}

// normalize upper-cases symbols, as the server requires.
func normalize(channels []Channel) []Channel {
	out := make([]Channel, len(channels))
	for i, ch := range channels {
		symbols := make([]string, len(ch.Symbols))
		for j, s := range ch.Symbols {
			symbols[j] = strings.ToUpper(strings.TrimSpace(s))
		}
		out[i] = Channel{Name: ch.Name, Symbols: symbols}
	}
	return out
}

// subscriptions maps channel name to its set of symbols.
type subscriptions struct {
	mu       sync.RWMutex
	channels map[string]map[string]struct{} // channel name -> set of symbols
}

func (s *subscriptions) add(channels []Channel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range channels {
		set := s.channels[ch.Name]
		if set == nil {
			set = make(map[string]struct{})
			s.channels[ch.Name] = set
		}
		for _, sym := range ch.Symbols {
			set[sym] = struct{}{}
		}
	}
}

func (s *subscriptions) remove(channels []Channel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range channels {
		set := s.channels[ch.Name]
		for _, sym := range ch.Symbols {
			delete(set, sym)
		}
		if len(set) == 0 {
			delete(s.channels, ch.Name)
		}
	}
}

func (s *subscriptions) list() []Channel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	channels := make([]Channel, 0, len(s.channels))
	for name, set := range s.channels {
		symbols := make([]string, 0, len(set))
		for sym := range set {
			symbols = append(symbols, sym)
		}
		slices.Sort(symbols)
		channels = append(channels, Channel{Name: name, Symbols: symbols})
	}
	slices.SortFunc(channels, func(a, b Channel) int { return strings.Compare(a.Name, b.Name) })
	return channels
}
