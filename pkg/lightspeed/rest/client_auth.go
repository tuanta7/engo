package rest

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

type authenticatedTransport struct {
	http.RoundTripper
	apiKey    string
	apiSecret string
}

func (t authenticatedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.RoundTripper == nil {
		t.RoundTripper = http.DefaultTransport
	}

	// Clone so signing does not mutate the caller's request headers.
	signed := req.Clone(req.Context())
	signed.Header = req.Header.Clone()
	if signed.Header == nil {
		signed.Header = make(http.Header)
	}

	method := cmp.Or(strings.ToLower(req.Method), "get")
	nonce := lightspeed.GenerateNonce()
	date := time.Now().UTC().Format(time.RFC1123Z)

	signingString := "(request-target): " + method + " " + req.URL.RequestURI() +
		"\ndate: " + date +
		"\nnonce: " + nonce

	mac := hmac.New(sha256.New, []byte(t.apiSecret))
	_, _ = mac.Write([]byte(signingString))

	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	signature = strings.NewReplacer("+", "%2B", "/", "%2F", "=", "%3D").Replace(signature)
	signatureHeader := fmt.Sprintf("Signature keyId=%q,algorithm=hmac-sha256,headers=(request-target) date,signature=%q,nonce=%q", t.apiKey, signature, nonce)

	req.Header.Set("X-Signature", signatureHeader)
	req.Header.Set("X-Api-Key", t.apiKey)
	req.Header.Set("Date", date)
	return t.RoundTripper.RoundTrip(signed)
}
