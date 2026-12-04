package rest

import (
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	*http.Client

	config ClientConfig
}

func NewClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		BaseURL: baseURL,
		Timeout: defaultTimeout,
	}

	for _, opt := range opts {
		opt(&config)
	}

	return &Client{
		Client: &http.Client{
			Timeout: config.Timeout,
			Transport: authenticatedTransport{
				RoundTripper: http.DefaultTransport,
				apiKey:       config.APIKey,
				apiSecret:    config.APISecret,
			},
		},
		config: config,
	}
}

func NewSandboxClient(opts ...ClientOption) *Client {
	return NewClient(append(opts, WithBaseURL(sandboxBaseURL))...)
}

// Do resolves relative request URLs against the configured DNSE endpoint.
// Authentication headers are added by the client's transport for every request.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("lightspeed REST: request URL is required")
	}

	if !req.URL.IsAbs() {
		baseURL, err := url.Parse(c.config.BaseURL)
		if err != nil {
			return nil, fmt.Errorf("lightspeed REST: invalid base URL: %w", err)
		}
		resolved := req.Clone(req.Context())
		resolved.URL = baseURL.ResolveReference(req.URL)
		req = resolved
	}

	return c.Client.Do(req)
}
