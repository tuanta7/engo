package websocket

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
	"go.uber.org/zap"
)

type authRequest struct {
	Action    string `json:"action" msgpack:"action"`
	APIKey    string `json:"api_key" msgpack:"api_key"`
	Signature string `json:"signature" msgpack:"signature"`
	Timestamp int64  `json:"timestamp" msgpack:"timestamp"`
	Nonce     string `json:"nonce" msgpack:"nonce"`
}

type authResponse struct {
	Action  string `json:"action" msgpack:"action"`
	Code    string `json:"code" msgpack:"code"`
	Message string `json:"message" msgpack:"message"`
	UserID  string `json:"user_id" msgpack:"user_id"`
}

// newAuthRequest signs "{api_key}:{timestamp}:{nonce}" with HMAC-SHA256,
// as dnse/websocket/auth.py does.
func newAuthRequest(apiKey, apiSecret string, now time.Time, nonce string) authRequest {
	timestamp := now.Unix()
	mac := hmac.New(sha256.New, []byte(apiSecret))
	mac.Write([]byte(apiKey + ":" + strconv.FormatInt(timestamp, 10) + ":" + nonce))
	return authRequest{
		Action:    "auth",
		APIKey:    apiKey,
		Signature: hex.EncodeToString(mac.Sum(nil)),
		Timestamp: timestamp,
		Nonce:     nonce,
	}
}

func (c *Client) authenticate(ctx context.Context) error {
	req := newAuthRequest(c.cfg.APIKey, c.cfg.APISecret, time.Now(), lightspeed.GenerateNonce())
	if err := c.write(ctx, req); err != nil {
		return fmt.Errorf("%s auth: %w", errPrefix, err)
	}

	readCtx, cancel := c.withTimeout(ctx)
	defer cancel()

	var resp authResponse
	if err := c.readInto(readCtx, &resp); err != nil {
		return fmt.Errorf("%s auth response: %w", errPrefix, err)
	}

	switch resp.Action {
	case "auth_success":
		c.cfg.Logger.Debug("authenticated", zap.String("user_id", resp.UserID))
		return nil
	case "auth_error", "error":
		return fmt.Errorf("%s auth failed: %s: %s", errPrefix, resp.Code, resp.Message)
	default:
		return fmt.Errorf("%s unexpected auth response %q", errPrefix, resp.Action)
	}
}
