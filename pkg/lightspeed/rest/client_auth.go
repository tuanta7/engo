package rest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

const signatureAlgorithm = "hmac-sha256"

// signingTransport signs every request the same way as the Python SDK
// (dnse/api/common.py): an HMAC over the method, path, date and nonce.
type signingTransport struct {
	next       http.RoundTripper
	apiKey     string
	apiSecret  string
	apiVersion string
	now        func() time.Time
	nonce      func() string
}

func (t *signingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	signed := req.Clone(req.Context())
	if signed.Header == nil {
		signed.Header = make(http.Header)
	}

	date := t.now().UTC().Format(time.RFC1123Z)
	nonce := t.nonce()
	signature := sign(t.apiSecret, signingString(signed.Method, signed.URL, date, nonce))

	signed.Header.Set("Date", date)
	signed.Header.Set("X-Api-Key", t.apiKey)
	signed.Header.Set("X-Signature", signatureHeader(t.apiKey, signature, nonce))
	if t.apiVersion != "" {
		signed.Header.Set("Version", t.apiVersion)
	}

	return t.next.RoundTrip(signed)
}

// signingString covers the path only: the query string is not signed.
func signingString(method string, u *url.URL, date, nonce string) string {
	if method == "" {
		method = http.MethodGet
	}
	return "(request-target): " + strings.ToLower(method) + " " + u.EscapedPath() +
		"\ndate: " + date +
		"\nnonce: " + nonce
}

func sign(secret, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}

func signatureHeader(apiKey, signature, nonce string) string {
	return fmt.Sprintf(`Signature keyId=%q,algorithm=%q,headers="(request-target) date",signature=%q,nonce=%q`,
		apiKey, signatureAlgorithm, signature, nonce)
}

func newSigningTransport(cfg Config) *signingTransport {
	next := cfg.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	return &signingTransport{
		next:       next,
		apiKey:     cfg.APIKey,
		apiSecret:  cfg.APISecret,
		apiVersion: cfg.APIVersion,
		now:        time.Now,
		nonce:      lightspeed.GenerateNonce,
	}
}
