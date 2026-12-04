package lightspeed

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateNonce() string {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		// should never happen
		panic(err)
	}

	return hex.EncodeToString(nonceBytes)
}
