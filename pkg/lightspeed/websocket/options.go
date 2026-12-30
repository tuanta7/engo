package websocket

import (
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
	"go.uber.org/zap"
)

const (
	BaseURL        = "wss://ws-openapi.dnse.com.vn/v1/stream"
	SandboxBaseURL = "wss://ws-sb-openapi.dnse.com.vn/v1/stream"

	// MaxConnsPerUser and MaxSubscriptionsPerConn are server-side limits.
	MaxConnsPerUser         = 10
	MaxSubscriptionsPerConn = 200

	DefaultEncoding          = EncodingJSON
	DefaultHeartbeatInterval = 25 * time.Second
	DefaultTimeout           = 60 * time.Second
	// DefaultIdleTimeout allows two unanswered heartbeats. A dead TCP
	// connection can otherwise look healthy for minutes.
	DefaultIdleTimeout = 60 * time.Second
)

type Config struct {
	APIKey            string
	APISecret         string
	BaseURL           string
	Encoding          Encoding
	HeartbeatInterval time.Duration
	// Timeout bounds the handshake (welcome and auth) and each write.
	Timeout time.Duration
	// IdleTimeout is how long the server may stay silent before the connection
	// is considered lost. The server answers heartbeats, so it must be longer
	// than HeartbeatInterval.
	IdleTimeout      time.Duration
	ReconnectBackoff lightspeed.Backoff
	OnReconnect      func()
	Logger           *zap.Logger
}

type Option func(*Config)

func WithBaseURL(baseURL string) Option {
	return func(c *Config) { c.BaseURL = baseURL }
}

func WithCredentials(apiKey, apiSecret string) Option {
	return func(c *Config) {
		c.APIKey = apiKey
		c.APISecret = apiSecret
	}
}

// WithEncoding selects the wire encoding for the whole connection, including
// the channel name suffix of every subscription.
func WithEncoding(encoding Encoding) Option {
	return func(c *Config) { c.Encoding = encoding }
}

func WithHeartbeatInterval(interval time.Duration) Option {
	return func(c *Config) { c.HeartbeatInterval = interval }
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) { c.Timeout = timeout }
}

func WithIdleTimeout(timeout time.Duration) Option {
	return func(c *Config) { c.IdleTimeout = timeout }
}

func WithReconnectBackoff(backoff lightspeed.Backoff) Option {
	return func(c *Config) { c.ReconnectBackoff = backoff }
}

// WithOnReconnect sets a function called after every reconnect, once all
// subscriptions are active again. It must not block: it delays reading.
func WithOnReconnect(fn func()) Option {
	return func(c *Config) { c.OnReconnect = fn }
}

// WithLogger sets the logger. A nil logger disables logging, which is the default.
func WithLogger(logger *zap.Logger) Option {
	return func(c *Config) {
		if logger == nil {
			logger = zap.NewNop()
		}
		c.Logger = logger
	}
}

func defaultConfig() Config {
	return Config{
		BaseURL:           BaseURL,
		Encoding:          DefaultEncoding,
		HeartbeatInterval: DefaultHeartbeatInterval,
		Timeout:           DefaultTimeout,
		IdleTimeout:       DefaultIdleTimeout,
		ReconnectBackoff:  reconnectBackoff,
		Logger:            zap.NewNop(),
	}
}
