package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

func GenerateNonce() string {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		// should never happen
		panic(err)
	}

	return hex.EncodeToString(nonceBytes)
}

func GenerateWebSocketSignature(apiKey, apiSecret string) (string, int64, string) {
	timestamp := time.Now().Unix()
	nonce := GenerateNonce()
	mac := hmac.New(sha256.New, []byte(apiSecret))
	fmt.Fprintf(mac, "%s:%d:%s", apiKey, timestamp, nonce)
	return hex.EncodeToString(mac.Sum(nil)), timestamp, nonce
}
