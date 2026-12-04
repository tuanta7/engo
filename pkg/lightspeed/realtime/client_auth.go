package realtime

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/coder/websocket"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type AuthResponse struct {
	Action       string `json:"action"`
	Code         string `json:"code,omitempty"`    // "AUTH_FAILED",
	Message      string `json:"message,omitempty"` // "authentication failed: invalid signature"
	UserID       string `json:"user_id"`
	Capabilities struct {
		BatchDelivery bool `json:"batch_delivery"`
	}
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

func (c *Client) Authenticate(ctx context.Context) (string, error) {
	signature, timestamp, nonce := generateSignature(c.config.APIKey, c.config.APISecret)
	payload := map[string]any{
		"action":    "auth",
		"api_key":   c.config.APIKey,
		"signature": signature,
		"timestamp": timestamp,
		"nonce":     nonce,
	}

	encoder := NewEncoder(c.config.Encoding)
	b, err := encoder.Encode(payload)
	if err != nil {
		return "", err
	}

	if err := c.conn.Write(ctx, websocket.MessageText, b); err != nil {
		return "", err
	}

	_, b, err = c.conn.Read(ctx)
	if err != nil {
		return "", err
	}

	var resp AuthResponse
	err = json.Unmarshal(b, &resp)
	if err != nil {
		return "", err
	}

	// TODO
	return resp.UserID, nil
}
