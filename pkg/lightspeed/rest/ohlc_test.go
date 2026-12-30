package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// Example response from https://developers.dnse.com.vn/docs/dnse/get-ohlc-history/
const ohlcResponseBody = `{"t":[1773715500,1773716400,1773800100],"o":[23.8,23.75,23.75],"h":[23.8,23.8,23.9],"l":[23.7,23.7,23.7],"c":[23.75,23.75,23.8],"v":[2530900,514100,494e3],"nextTime":0}`

type OHLCSuite struct {
	suite.Suite
	server   *httptest.Server
	client   *Client
	request  *url.URL
	status   int
	response string
	params   GetOHLCParams
}

func TestOHLCSuite(t *testing.T) {
	suite.Run(t, new(OHLCSuite))
}

func (s *OHLCSuite) SetupTest() {
	s.request = nil
	s.status = http.StatusOK
	s.response = ohlcResponseBody
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.request = r.URL
		w.WriteHeader(s.status)
		w.Write([]byte(s.response))
	}))

	var err error
	s.client, err = NewClient(WithBaseURL(s.server.URL), WithCredentials("key", "secret"))
	s.Require().NoError(err)

	s.params = GetOHLCParams{
		Symbol:     "ACB",
		MarketType: lightspeed.MarketTypeStock,
		Resolution: lightspeed.Resolution15Minutes,
		From:       time.Unix(1773657310, 0),
		To:         time.Unix(1773830110, 0),
	}
}

func (s *OHLCSuite) TearDownTest() {
	s.server.Close()
}

func (s *OHLCSuite) TestRequestQuery() {
	_, err := s.client.GetOHLC(context.Background(), s.params)
	s.Require().NoError(err)

	s.Equal("/price/ohlc", s.request.Path)
	q := s.request.Query()
	s.Equal("ACB", q.Get("symbol"))
	s.Equal("STOCK", q.Get("type"))
	s.Equal("15", q.Get("resolution"))
	s.Equal("1773657309", q.Get("from"), "DNSE excludes the period opening at from")
	s.Equal("1773830110", q.Get("to"))
}

func (s *OHLCSuite) TestDecodesColumns() {
	res, err := s.client.GetOHLC(context.Background(), s.params)
	s.Require().NoError(err)

	s.Len(res.OHLC, 3)
	s.Zero(res.NextTime)
	s.Equal(lightspeed.OHLC{
		Symbol: "ACB", Resolution: "15", Type: "STOCK", Time: 1773800100,
		Open: 23.75, High: 23.9, Low: 23.7, Close: 23.8, Volume: 494000,
	}, res.OHLC[2])
}

func (s *OHLCSuite) TestOptionalTypeAndDefaultTo() {
	s.params.MarketType = ""
	s.params.To = time.Time{}

	_, err := s.client.GetOHLC(context.Background(), s.params)
	s.Require().NoError(err)

	q := s.request.Query()
	s.False(q.Has("type"))
	s.NotEmpty(q.Get("to"))
}

func (s *OHLCSuite) TestMismatchedColumns() {
	s.response = `{"t":[1,2],"o":[1],"h":[1],"l":[1],"c":[1],"v":[1],"nextTime":0}`

	_, err := s.client.GetOHLC(context.Background(), s.params)
	s.ErrorContains(err, "different lengths")
}

func (s *OHLCSuite) TestAPIError() {
	s.status = http.StatusBadRequest
	s.response = `{"code":"OA-003","message":"Thông tin nhập không hợp lệ","status":400}`

	_, err := s.client.GetOHLC(context.Background(), s.params)

	var apiErr *APIError
	s.Require().ErrorAs(err, &apiErr)
	s.Equal(http.StatusBadRequest, apiErr.StatusCode)
	s.Equal("OA-003", apiErr.Code)
	s.Equal("Thông tin nhập không hợp lệ", apiErr.Message)
}

func (s *OHLCSuite) TestInvalidParams() {
	tests := map[string]func(p *GetOHLCParams){
		"missing symbol":     func(p *GetOHLCParams) { p.Symbol = "" },
		"invalid type":       func(p *GetOHLCParams) { p.MarketType = "BOND" },
		"invalid resolution": func(p *GetOHLCParams) { p.Resolution = "2" },
		"missing from":       func(p *GetOHLCParams) { p.From = time.Time{} },
		"from after to":      func(p *GetOHLCParams) { p.From = p.To.Add(time.Hour) },
	}
	for name, mutate := range tests {
		s.Run(name, func() {
			s.request = nil
			params := s.params
			mutate(&params)

			_, err := s.client.GetOHLC(context.Background(), params)
			s.Error(err)
			s.Nil(s.request, "no request should be sent")
		})
	}
}
