package rest

import (
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	cfg    ClientConfig
	client *http.Client
}

func NewClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		BaseURL: BaseURL,
		Timeout: defaultTimeout,
	}

	for _, opt := range opts {
		opt(&config)
	}

	return &Client{
		client: &http.Client{
			Timeout: config.Timeout,
			Transport: authenticatedTransport{
				RoundTripper: http.DefaultTransport,
				apiKey:       config.APIKey,
				apiSecret:    config.APISecret,
			},
		},
		cfg: config,
	}
}

// Do resolves relative request URLs against the configured DNSE endpoint.
// Authentication headers are added by the client's transport for every request.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("lightspeed REST: request URL is required")
	}

	if !req.URL.IsAbs() {
		baseURL, err := url.Parse(c.cfg.BaseURL)
		if err != nil {
			return nil, fmt.Errorf("lightspeed REST: invalid base URL: %w", err)
		}
		resolved := req.Clone(req.Context())
		resolved.URL = baseURL.ResolveReference(req.URL)
		req = resolved
	}

	return c.client.Do(req)
}
