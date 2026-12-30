// Package rest is the DNSE OpenAPI REST client, mirroring dnse/api in the Python SDK.
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

const maxAttempts = 4

type Client struct {
	cfg     Config
	baseURL *url.URL
	http    *http.Client
}

func NewClient(opts ...Option) (*Client, error) {
	cfg := Config{
		BaseURL:    BaseURL,
		APIVersion: DefaultAPIVersion,
		Timeout:    DefaultTimeout,

		RetryBackoff: lightspeed.Backoff{Base: 500 * time.Millisecond, Max: 10 * time.Second},
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	baseURL, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("lightspeed/rest: invalid base URL: %w", err)
	}

	return &Client{
		cfg:     cfg,
		baseURL: baseURL,
		http: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: newSigningTransport(cfg),
		},
	}, nil
}

// APIError is returned for any non-2xx response. Code and Message are filled
// from the {"code","message","status"} error body when the server sends one.
type APIError struct {
	StatusCode int
	Code       string // e.g. "OA-003"
	Message    string
	Body       string
}

func newAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: statusCode, Body: string(body)}
	var payload struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &payload) == nil {
		apiErr.Code = payload.Code
		apiErr.Message = payload.Message
	}
	return apiErr
}

// Temporary reports whether the same request may succeed later. An exceeded
// daily quota is a 403 and is not temporary.
func (e *APIError) Temporary() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= http.StatusInternalServerError
}

func (e *APIError) Error() string {
	if e.Code != "" || e.Message != "" {
		return fmt.Sprintf("lightspeed/rest: HTTP %d: %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("lightspeed/rest: HTTP %d: %s", e.StatusCode, e.Body)
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("lightspeed/rest: request URL is required")
	}
	if !req.URL.IsAbs() {
		req = req.Clone(req.Context())
		req.URL = c.baseURL.ResolveReference(req.URL)
	}
	return c.http.Do(req)
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	for attempt := 1; ; attempt++ {
		err := c.getOnce(ctx, path, query, out)
		if err == nil || attempt == maxAttempts || !isTemporary(err) {
			return err
		}
		if waitErr := c.cfg.RetryBackoff.Wait(ctx, attempt); waitErr != nil {
			return errors.Join(err, waitErr)
		}
	}
}

func isTemporary(err error) bool {
	var (
		apiErr     *APIError
		requestErr *url.Error
	)
	if errors.As(err, &apiErr) {
		return apiErr.Temporary()
	}
	return errors.As(err, &requestErr) && !errors.Is(err, context.Canceled)
}

func (c *Client) getOnce(ctx context.Context, path string, query url.Values, out any) error {
	u := &url.URL{
		Path:     path,
		RawQuery: query.Encode(),
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("lightspeed/rest: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("lightspeed/rest: GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("lightspeed/rest: GET %s: read body: %w", path, err)
	} else if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return newAPIError(resp.StatusCode, body)
	} else if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("lightspeed/rest: GET %s: decode response: %w", path, err)
	}

	return nil
}
