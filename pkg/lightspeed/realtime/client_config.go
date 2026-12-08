package realtime

import "time"

const (
	MaxStreamsPerConn = 200

	BaseURL        = "wss://ws-openapi.dnse.com.vn/v1/stream"
	SandboxBaseURL = "wss://ws-sb-openapi.dnse.com.vn/v1/stream"

	DefaultEncoding          = EncodingJSON
	DefaultHeartbeatInterval = 25 * time.Second
	DefaultTimeout           = 60 * time.Second
)

type ClientConfig struct {
	APIKey            string
	APISecret         string
	BaseURL           string
	Encoding          Encoding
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

func WithHeartbeatInterval(interval time.Duration) ClientOption {
	return func(c *ClientConfig) {
		c.HeartbeatInterval = interval
	}
}
