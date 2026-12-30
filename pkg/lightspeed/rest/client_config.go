package rest

import (
	"net/http"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

const (
	BaseURL        = "https://openapi.dnse.com.vn"
	SandboxBaseURL = "https://sb-openapi.dnse.com.vn"

	// DefaultAPIVersion is sent in the "version" header, matching the Python SDK.
	DefaultAPIVersion = "2026-07-23"
	DefaultTimeout    = 60 * time.Second
)

type Config struct {
	APIKey     string
	APISecret  string
	BaseURL    string
	APIVersion string
	Timeout    time.Duration
	Transport  http.RoundTripper

	RetryBackoff lightspeed.Backoff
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

func WithAPIVersion(version string) Option {
	return func(c *Config) {
		c.APIVersion = version
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

func WithRetryBackoff(backoff lightspeed.Backoff) Option {
	return func(c *Config) {
		c.RetryBackoff = backoff
	}
}

func WithTransport(rt http.RoundTripper) Option {
	return func(c *Config) {
		c.Transport = rt
	}
}
