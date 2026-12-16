package websocket

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// Payloads from https://developers.dnse.com.vn/docs/guide/market-data/connect/
var (
	tradeMsg = map[string]any{
		"T": "t", "marketId": "STO", "boardId": "G1", "isin": "VN000000HPG4", "symbol": "HPG",
		"matchPrice": 24.35, "matchQtty": 40, "totalVolumeTraded": 1184240, "grossTradeAmount": 287.17458,
		"highestPrice": 24.35, "lowestPrice": 24.15, "openPrice": 24.25, "tradingSessionId": "40",
		"time": map[string]any{"Seconds": 1779762571, "Nanos": 101000000},
	}
	tradeExtraMsg = map[string]any{
		"T": "te", "boardId": "G1", "symbol": "VN30F1M", "matchPrice": 2024.1, "matchQtty": 1.0,
		"side": "SELL", "avgPrice": 2023.92, "tradingSessionId": "40",
		"time": map[string]any{"Seconds": 1779762571, "Nanos": 0},
	}
	ohlcClosedMsg = map[string]any{
		"T": "bc", "time": 1757991840, "open": 1881.2, "high": 1881.2, "low": 1881.0, "close": 1881.2,
		"volume": "12", "symbol": "VN30F1M", "resolution": "1", "lastUpdated": 1757991844, "type": "DERIVATIVE",
	}
)

type DispatchSuite struct {
	suite.Suite
	ctx context.Context
}

func TestDispatchSuite(t *testing.T) {
	suite.Run(t, new(DispatchSuite))
}

func (s *DispatchSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *DispatchSuite) newClient(enc Encoding) *Client {
	cfg := defaultConfig()
	cfg.Encoding = enc
	return &Client{cfg: cfg, handlers: make(map[MessageType]rawHandler)}
}

func (s *DispatchSuite) send(c *Client, msg map[string]any) error {
	data, err := c.cfg.Encoding.Marshal(msg)
	s.Require().NoError(err)
	return c.dispatch(s.ctx, data)
}

func (s *DispatchSuite) TestMarketData() {
	for _, enc := range []Encoding{EncodingJSON, EncodingMsgPack} {
		s.Run(string(enc), func() {
			c := s.newClient(enc)

			var trade lightspeed.Trade
			var extra lightspeed.TradeExtra
			var ohlc lightspeed.OHLC
			s.Require().NoError(setHandler(c, MessageTypeTrade, func(_ context.Context, m lightspeed.Trade) error { trade = m; return nil }))
			s.Require().NoError(setHandler(c, MessageTypeTradeExtra, func(_ context.Context, m lightspeed.TradeExtra) error { extra = m; return nil }))
			s.Require().NoError(setHandler(c, MessageTypeOHLCClosed, func(_ context.Context, m lightspeed.OHLC) error { ohlc = m; return nil }))

			s.Require().NoError(s.send(c, tradeMsg))
			s.Require().NoError(s.send(c, tradeExtraMsg))
			s.Require().NoError(s.send(c, ohlcClosedMsg))

			s.Equal("HPG", trade.Symbol)
			s.Equal(lightspeed.BoardG1, trade.BoardID)
			s.Equal(24.35, trade.Price)
			s.Equal(40.0, trade.Quantity)
			s.Equal("40", trade.TradingSessionID)
			s.True(trade.Time.Equal(time.Unix(1779762571, 101000000)), "trade time %s", trade.Time.Time)

			s.Equal("VN30F1M", extra.Symbol)
			s.Equal("SELL", extra.Side)
			s.Equal(2023.92, extra.AvgPrice)
			s.Equal(2024.1, extra.Price)

			s.Equal("VN30F1M", ohlc.Symbol)
			s.Equal(lightspeed.Resolution1Minute, ohlc.Resolution)
			s.Equal(lightspeed.Int64(12), ohlc.Volume)
			s.Equal(int64(1757991840), ohlc.Time)
			s.Equal(1881.2, ohlc.Close)
		})
	}
}

func (s *DispatchSuite) TestHandlerError() {
	c := s.newClient(EncodingJSON)
	s.Require().NoError(setHandler(c, MessageTypeTrade, func(context.Context, lightspeed.Trade) error {
		return context.Canceled
	}))

	s.ErrorIs(s.send(c, tradeMsg), context.Canceled)
}

func (s *DispatchSuite) TestNilHandler() {
	c := s.newClient(EncodingJSON)
	s.Error(setHandler[lightspeed.Trade](c, MessageTypeTrade, nil))
}

func (s *DispatchSuite) TestMessageWithoutHandlerIsIgnored() {
	c := s.newClient(EncodingJSON)
	s.NoError(c.dispatch(s.ctx, []byte(`{"T":"te","symbol":"HPG"}`)))
}

func (s *DispatchSuite) TestActions() {
	c := s.newClient(EncodingJSON)

	s.NoError(c.dispatch(s.ctx, []byte(`{"action":"subscribed","channel":"tick.G1.json","status":"active"}`)))
	s.NoError(c.dispatch(s.ctx, []byte(`{"action":"pong"}`)))
	s.NoError(c.dispatch(s.ctx, []byte(`{"action":"unknown"}`)))
	s.ErrorIs(c.dispatch(s.ctx, []byte(`{"action":"connection_expired"}`)), ErrConnectionExpired)
	s.ErrorIs(c.dispatch(s.ctx, []byte(`{"action":"ping"}`)), ErrNotConnected, "pong needs a connection")
}

func (s *DispatchSuite) TestServerError() {
	c := s.newClient(EncodingJSON)

	var srvErr *ServerError
	s.Require().ErrorAs(c.dispatch(s.ctx, []byte(`{"a":"error","code":"E1","msg":"bad"}`)), &srvErr)
	s.Equal("E1", srvErr.Code)
	s.Equal("bad", srvErr.Message)
}

type SubscriptionsSuite struct {
	suite.Suite
	subs subscriptions
}

func TestSubscriptionsSuite(t *testing.T) {
	suite.Run(t, new(SubscriptionsSuite))
}

func (s *SubscriptionsSuite) SetupTest() {
	s.subs = subscriptions{channels: make(map[string]map[string]struct{})}
}

func (s *SubscriptionsSuite) TestAddMergesAndNormalizes() {
	s.subs.add(normalize([]Channel{{Name: "tick.G1.json", Symbols: []string{"vnm", " HPG "}}}))
	s.subs.add(normalize([]Channel{{Name: "tick.G1.json", Symbols: []string{"FPT", "HPG"}}}))

	s.Equal([]Channel{{Name: "tick.G1.json", Symbols: []string{"FPT", "HPG", "VNM"}}}, s.subs.list())
}

func (s *SubscriptionsSuite) TestRemove() {
	s.subs.add([]Channel{
		{Name: "tick.G1.json", Symbols: []string{"FPT", "HPG"}},
		{Name: "ohlc_closed.1.json", Symbols: []string{"HPG"}},
	})

	s.subs.remove([]Channel{{Name: "tick.G1.json", Symbols: []string{"HPG"}}})
	s.Equal([]Channel{
		{Name: "ohlc_closed.1.json", Symbols: []string{"HPG"}},
		{Name: "tick.G1.json", Symbols: []string{"FPT"}},
	}, s.subs.list())

	s.subs.remove([]Channel{{Name: "tick.G1.json", Symbols: []string{"FPT"}}})
	s.Equal([]Channel{{Name: "ohlc_closed.1.json", Symbols: []string{"HPG"}}}, s.subs.list(), "empty channel is dropped")
}

func (s *SubscriptionsSuite) TestEmpty() {
	s.Empty(s.subs.list())
}
