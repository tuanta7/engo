package rest

import "time"

const (
	BaseURL        = "https://openapi.dnse.com.vn"
	SandboxBaseURL = "https://sb-openapi.dnse.com.vn"

	defaultTimeout = 60 * time.Second
)

type ClientConfig struct {
	APIKey    string
	APISecret string
	BaseURL   string
	Timeout   time.Duration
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
