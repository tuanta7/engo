package rest

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type SigningSuite struct {
	suite.Suite
	now    time.Time
	server *httptest.Server
	got    http.Header
}

func TestSigningSuite(t *testing.T) {
	suite.Run(t, new(SigningSuite))
}

func (s *SigningSuite) SetupTest() {
	s.now = time.Date(2026, 1, 19, 7, 45, 23, 0, time.UTC)
	s.got = nil
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.got = r.Header.Clone()
	}))
}

func (s *SigningSuite) TearDownTest() {
	s.server.Close()
}

func (s *SigningSuite) TestSigningStringExcludesQuery() {
	u, err := url.Parse("https://openapi.dnse.com.vn/price/ohlc?symbol=VNM&from=1")
	s.Require().NoError(err)

	got := signingString(http.MethodGet, u, "Mon, 19 Jan 2026 07:45:23 +0000", "abc")
	s.Equal("(request-target): get /price/ohlc\ndate: Mon, 19 Jan 2026 07:45:23 +0000\nnonce: abc", got)
}

func (s *SigningSuite) TestSignatureIsURLEscaped() {
	s.NotContains(sign("secret", "message"), "+")
	s.NotContains(sign("secret", "message"), "/")
	s.NotContains(sign("secret", "message"), "=")
}

func (s *SigningSuite) TestRoundTripSetsHeaders() {
	tr := newSigningTransport(Config{APIKey: "key", APISecret: "secret", APIVersion: DefaultAPIVersion})
	tr.now = func() time.Time { return s.now }
	tr.nonce = func() string { return "abc" }

	req, err := http.NewRequest(http.MethodGet, s.server.URL+"/price/ohlc?symbol=VNM", nil)
	s.Require().NoError(err)
	resp, err := tr.RoundTrip(req)
	s.Require().NoError(err)
	resp.Body.Close()

	date := s.now.Format(time.RFC1123Z)
	signature := sign("secret", "(request-target): get /price/ohlc\ndate: "+date+"\nnonce: abc")

	s.Equal(`Signature keyId="key",algorithm="hmac-sha256",headers="(request-target) date",signature="`+signature+`",nonce="abc"`,
		s.got.Get("X-Signature"))
	s.Equal("key", s.got.Get("X-Api-Key"))
	s.Equal(date, s.got.Get("Date"))
	s.Equal(DefaultAPIVersion, s.got.Get("Version"))
}

func (s *SigningSuite) TestRoundTripDoesNotMutateRequest() {
	tr := newSigningTransport(Config{APIKey: "key", APISecret: "secret"})

	req, err := http.NewRequest(http.MethodGet, s.server.URL+"/price/ohlc", nil)
	s.Require().NoError(err)
	resp, err := tr.RoundTrip(req)
	s.Require().NoError(err)
	resp.Body.Close()

	s.Empty(req.Header.Get("X-Signature"))
	s.NotEmpty(s.got.Get("X-Signature"))
	s.Empty(s.got.Get("Version"), "no version header when APIVersion is empty")
}
