package realtime

import "time"

const (
	maxStreamsPerConn = 200

	baseURL        = "wss://ws-openapi.dnse.com.vn/v1/stream"
	sandboxBaseURL = "wss://ws-sb-openapi.dnse.com.vn/v1/stream"

	defaultAutoReconnect     = true
	defaultMaxRetries        = 10
	defaultHeartbeatInterval = 25 * time.Second
	defaultTimeout           = 60 * time.Second
)

type ClientConfig struct {
	APIKey            string
	APISecret         string
	BaseURL           string
	Encoding          Encoding
	AutoReconnect     bool
	MaxRetries        int
	HeartbeatInterval time.Duration
	Timeout           time.Duration
}

type ClientOption func(*ClientConfig)

func WithBaseURL(baseURL string) ClientOption {
	return func(c *ClientConfig) {
		c.BaseURL = baseURL
	}
}

func WithCredentials(apiKey, apiSecret string) ClientOption {
	return func(c *ClientConfig) {
		c.APIKey = apiKey
		c.APISecret = apiSecret
	}
}
