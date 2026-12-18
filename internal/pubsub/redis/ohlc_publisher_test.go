package redispubsub

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
)

type OHLCPublisherSuite struct {
	suite.Suite
	ctx       context.Context
	server    *miniredis.Miniredis
	client    *goredis.Client
	publisher *OHLCPublisher
	now       time.Time
}

func TestOHLCPublisherSuite(t *testing.T) {
	suite.Run(t, new(OHLCPublisherSuite))
}

func (s *OHLCPublisherSuite) SetupTest() {
	s.ctx = context.Background()
	s.server = miniredis.RunT(s.T())
	s.client = goredis.NewClient(&goredis.Options{Addr: s.server.Addr()})
	s.now = time.Date(2026, 12, 16, 2, 0, 30, 0, time.UTC)
	s.publisher = NewOHLCPublisher(s.client)
	s.publisher.now = func() time.Time { return s.now }
}

func (s *OHLCPublisherSuite) TearDownTest() {
	s.client.Close()
}

func (s *OHLCPublisherSuite) ohlc(symbol, resolution string, volume int64) domain.OHLC {
	openTime := time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)
	return domain.OHLC{
		Symbol:     symbol,
		Resolution: resolution,
		OpenTime:   openTime,
		CloseTime:  openTime.Add(time.Minute),
		Open:       24,
		High:       25,
		Low:        23,
		Close:      24.5,
		Volume:     volume,
	}
}

func (s *OHLCPublisherSuite) TestPublishLiveStoresSnapshot() {
	sub := s.client.Subscribe(s.ctx, "md.ohlc.1.HPG")
	defer sub.Close()
	_, err := sub.Receive(s.ctx) // wait for the subscription to be active
	s.Require().NoError(err)

	o := s.ohlc("HPG", "1", 100)
	s.Require().NoError(s.publisher.PublishOHLC(s.ctx, o, false))

	msg, err := sub.ReceiveMessage(s.ctx)
	s.Require().NoError(err)
	var got OHLCMessage
	s.Require().NoError(json.Unmarshal([]byte(msg.Payload), &got))
	s.Equal(o, got.OHLC)
	s.False(got.Closed)

	s.True(s.server.Exists("ohlc:live:1:HPG"))
	s.Equal(30*time.Second+liveOHLCRetention, s.server.TTL("ohlc:live:1:HPG"))
}

func (s *OHLCPublisherSuite) TestPublishClosedRemovesSnapshot() {
	o := s.ohlc("HPG", "1", 100)
	s.Require().NoError(s.publisher.PublishOHLC(s.ctx, o, false))
	s.Require().NoError(s.publisher.PublishOHLC(s.ctx, o, true))

	s.False(s.server.Exists("ohlc:live:1:HPG"))
}

func (s *OHLCPublisherSuite) TestPublishStaleLiveDoesNotStore() {
	s.now = s.now.Add(liveOHLCRetention + time.Hour)

	s.Require().NoError(s.publisher.PublishOHLC(s.ctx, s.ohlc("HPG", "1", 100), false))
	s.False(s.server.Exists("ohlc:live:1:HPG"))
}

func (s *OHLCPublisherSuite) TestLiveOHLC() {
	want := []domain.OHLC{s.ohlc("HPG", "1", 100), s.ohlc("HPG", "5", 200), s.ohlc("VNM", "1", 300)}
	for _, o := range want {
		s.Require().NoError(s.publisher.PublishOHLC(s.ctx, o, false))
	}
	s.Require().NoError(s.server.Set("unrelated:key", "x"))

	got, err := s.publisher.LiveOHLC(s.ctx)
	s.Require().NoError(err)
	s.ElementsMatch(want, got)
}

func (s *OHLCPublisherSuite) TestLiveOHLCEmpty() {
	got, err := s.publisher.LiveOHLC(s.ctx)
	s.Require().NoError(err)
	s.Empty(got)
}

func (s *OHLCPublisherSuite) TestLiveOHLCCorruptValue() {
	s.Require().NoError(s.server.Set("ohlc:live:1:HPG", "not json"))

	_, err := s.publisher.LiveOHLC(s.ctx)
	s.ErrorContains(err, "ohlc:live:1:HPG")
}
