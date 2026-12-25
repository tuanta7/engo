package redispubsub

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/otelx"
)

type update struct {
	ohlc   domain.OHLC
	closed bool
}

type OHLCSubscriberSuite struct {
	suite.Suite
	server     *miniredis.Miniredis
	client     *goredis.Client
	publisher  *OHLCPublisher
	subscriber *OHLCSubscriber
	now        time.Time
}

func TestOHLCSubscriberSuite(t *testing.T) {
	suite.Run(t, new(OHLCSubscriberSuite))
}

func (s *OHLCSubscriberSuite) SetupTest() {
	s.server = miniredis.RunT(s.T())
	s.client = goredis.NewClient(&goredis.Options{Addr: s.server.Addr()})
	s.now = time.Date(2026, 12, 16, 2, 0, 30, 0, time.UTC)
	s.publisher = NewOHLCPublisher(s.client)
	s.publisher.now = func() time.Time { return s.now }
	s.subscriber = NewOHLCSubscriber(s.client, otelx.NewNopLogger())
}

func (s *OHLCSubscriberSuite) TearDownTest() {
	s.client.Close()
}

func (s *OHLCSubscriberSuite) ohlc(symbol string, volume int64) domain.OHLC {
	openTime := time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)
	return domain.OHLC{
		Symbol:     symbol,
		Resolution: "1",
		OpenTime:   openTime,
		CloseTime:  openTime.Add(time.Minute),
		Close:      24.5,
		Volume:     volume,
	}
}

// run starts the subscriber and returns its updates and its result.
func (s *OHLCSubscriberSuite) run(ctx context.Context) (<-chan update, <-chan error) {
	updates := make(chan update, 16)
	done := make(chan error, 1)
	go func() {
		done <- s.subscriber.Run(ctx, func(o domain.OHLC, closed bool) {
			updates <- update{ohlc: o, closed: closed}
		})
	}()
	return updates, done
}

func (s *OHLCSubscriberSuite) next(updates <-chan update) update {
	select {
	case u := <-updates:
		return u
	case <-time.After(2 * time.Second):
		s.FailNow("no update received")
		return update{}
	}
}

func (s *OHLCSubscriberSuite) TestReplaysSnapshotsThenUpdates() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Require().NoError(s.publisher.PublishOHLC(ctx, s.ohlc("HPG", 100), false))

	updates, _ := s.run(ctx)

	// The snapshot arrives after the subscription is confirmed, so anything
	// published from here on is delivered.
	got := s.next(updates)
	s.Equal(update{ohlc: s.ohlc("HPG", 100)}, s.normalize(got))

	s.Require().NoError(s.publisher.PublishOHLC(ctx, s.ohlc("HPG", 300), true))
	got = s.next(updates)
	s.Equal(update{ohlc: s.ohlc("HPG", 300), closed: true}, s.normalize(got))
}

func (s *OHLCSubscriberSuite) TestStopsWhenContextDone() {
	ctx, cancel := context.WithCancel(context.Background())
	s.Require().NoError(s.publisher.PublishOHLC(ctx, s.ohlc("HPG", 100), false))
	updates, done := s.run(ctx)
	s.next(updates)

	cancel()
	select {
	case err := <-done:
		s.NoError(err)
	case <-time.After(2 * time.Second):
		s.FailNow("Run did not return")
	}
}

func (s *OHLCSubscriberSuite) TestSkipsMalformedMessages() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Require().NoError(s.publisher.PublishOHLC(ctx, s.ohlc("HPG", 100), false))
	updates, _ := s.run(ctx)
	s.next(updates)

	s.server.Publish(OHLCChannel("1", "HPG"), "not json")
	s.Require().NoError(s.publisher.PublishOHLC(ctx, s.ohlc("HPG", 200), false))

	s.Equal(int64(200), s.next(updates).ohlc.Volume)
}

// normalize drops the monotonic clock and location that JSON decoding changes.
func (s *OHLCSubscriberSuite) normalize(u update) update {
	u.ohlc.OpenTime = u.ohlc.OpenTime.UTC()
	u.ohlc.CloseTime = u.ohlc.CloseTime.UTC()
	return u
}
