package websocket

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// MessageType is the "T" field identifying a market data message
// (_MSG_TYPE_MAP in the Python SDK).
type MessageType string

const (
	MessageTypeTrade      MessageType = "t"  // channel "tick"
	MessageTypeTradeExtra MessageType = "te" // channel "tick_extra"
	MessageTypeOHLC       MessageType = "b"  // channel "ohlc"
	MessageTypeOHLCClosed MessageType = "bc" // channel "ohlc_closed"
)

// Handler receives decoded market data messages. Returning an error stops Run.
type Handler[T any] func(ctx context.Context, msg T) error

type rawHandler func(ctx context.Context, data []byte) error

// decodeInto adapts a typed Handler to the raw frame dispatcher.
func decodeInto[T any](enc Encoding, msgType MessageType, h Handler[T]) rawHandler {
	return func(ctx context.Context, data []byte) error {
		var msg T
		if err := enc.Unmarshal(data, &msg); err != nil {
			return fmt.Errorf("%s decode %T: %w", errPrefix, msg, err)
		}
		if err := h(ctx, msg); err != nil {
			return &handlerError{messageType: msgType, err: err}
		}
		return nil
	}
}

func setHandler[T any](c *Client, t MessageType, h Handler[T]) error {
	if h == nil {
		return fmt.Errorf("%s nil handler for message type %q", errPrefix, t)
	}
	c.mu.Lock()
	c.handlers[t] = decodeInto(c.cfg.Encoding, t, h)
	c.mu.Unlock()
	return nil
}

// envelope holds the fields used to route a message. The server sends either
// "action"/"message" or their short forms "a"/"msg".
type envelope struct {
	Type         MessageType `json:"T" msgpack:"T"`
	Action       string      `json:"action" msgpack:"action"`
	ActionShort  string      `json:"a" msgpack:"a"`
	Code         string      `json:"code" msgpack:"code"`
	Message      string      `json:"message" msgpack:"message"`
	MessageShort string      `json:"msg" msgpack:"msg"`
	Channel      string      `json:"channel" msgpack:"channel"`
	Status       string      `json:"status" msgpack:"status"`
	Timestamp    any         `json:"timestamp,omitempty" msgpack:"timestamp,omitempty"`
}

type pingMessage struct {
	Action    string `json:"action" msgpack:"action"`
	Timestamp any    `json:"timestamp,omitempty" msgpack:"timestamp,omitempty"`
}

func (c *Client) readAndDispatch(ctx context.Context) error {
	readCtx, cancel := context.WithTimeout(ctx, c.cfg.IdleTimeout)
	defer cancel()
	data, err := c.read(readCtx)
	if err != nil {
		return fmt.Errorf("%s read: %w", errPrefix, err)
	}
	return c.dispatch(ctx, data)
}

func (c *Client) dispatch(ctx context.Context, data []byte) error {
	var env envelope
	if err := c.cfg.Encoding.Unmarshal(data, &env); err != nil {
		return fmt.Errorf("%s decode message: %w", errPrefix, err)
	}

	if env.Type != "" {
		c.mu.RLock()
		handler := c.handlers[env.Type]
		c.mu.RUnlock()
		if handler == nil {
			return nil
		}
		return handler(ctx, data)
	}

	action := env.Action
	if action == "" {
		action = env.ActionShort
	}
	switch action {
	case "ping":
		return c.write(ctx, pingMessage{Action: "pong", Timestamp: env.Timestamp})
	case "pong", "welcome", "auth_success", "unsubscribed":
		return nil
	case "subscribed":
		if env.Status != "" && env.Status != "active" {
			c.cfg.Logger.Warn("subscription not active", zap.String("channel", env.Channel), zap.String("status", env.Status))
		}
		return nil
	case "connection_expired":
		return ErrConnectionExpired
	case "error":
		message := env.Message
		if message == "" {
			message = env.MessageShort
		}
		return &ServerError{Code: env.Code, Message: message}
	default:
		c.cfg.Logger.Debug("ignored message", zap.String("action", action))
		return nil
	}
}
