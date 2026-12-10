package realtime

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

type AuthResponse struct {
	Action       string `json:"action"`
	Code         string `json:"code,omitempty"`
	Message      string `json:"message,omitempty"`
	UserID       string `json:"user_id"`
	Capabilities struct {
		BatchDelivery bool `json:"batch_delivery"`
	} `json:"capabilities"`
	RateLimit struct {
		MessagePerSecond int `json:"messages_per_second"`
		SubscriptionMax  int `json:"subscriptions_max"`
	} `json:"rate_limit"`
}

func generateSignature(apiKey, apiSecret string) (string, int64, string) {
	timestamp := time.Now().Unix()
	nonce := lightspeed.GenerateNonce()
	mac := hmac.New(sha256.New, []byte(apiSecret))
	fmt.Fprintf(mac, "%s:%d:%s", apiKey, timestamp, nonce)
	return hex.EncodeToString(mac.Sum(nil)), timestamp, nonce
}

func (c *Client) authenticate(ctx context.Context) (string, error) {
	conn := c.connection()
	if conn == nil {
		return "", fmt.Errorf("dnse websocket: connect before authenticating")
	}

	signature, timestamp, nonce := generateSignature(c.cfg.APIKey, c.cfg.APISecret)
	payload := map[string]any{
		"action":    "auth",
		"api_key":   c.cfg.APIKey,
		"signature": signature,
		"timestamp": timestamp,
		"nonce":     nonce,
	}

	if err := c.write(ctx, payload); err != nil {
		return "", err
	}

	readCtx, cancel := c.withTimeout(ctx)
	defer cancel()

	msgType, b, err := conn.Read(readCtx)
	if err != nil {
		return "", fmt.Errorf("dnse websocket: authentication response: %w", err)
	} else if msgType != messageType(c.cfg.Encoding) {
		return "", fmt.Errorf("dnse websocket: authentication response: unexpected frame type %v for %s encoding", msgType, c.cfg.Encoding)
	}

	var resp AuthResponse
	if err := NewDecoder(c.cfg.Encoding).Decode(b, &resp); err != nil {
		return "", fmt.Errorf("dnse websocket: authentication response decode: %w", err)
	} else if resp.Action == "error" || resp.Code != "" {
		return "", fmt.Errorf("dnse websocket: authentication failed %s: %s", resp.Code, resp.Message)
	} else if resp.Action != "auth_success" {
		return "", fmt.Errorf("dnse websocket: unexpected authentication response %q", resp.Action)
	}

	return resp.UserID, nil
}
