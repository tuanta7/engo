package redispubsub

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/otelx"
)

var openTime = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)

func update(minute int, volume int64, state domain.OHLCState) domain.OHLCUpdate {
	open := openTime.Add(time.Duration(minute) * time.Minute)
	return domain.OHLCUpdate{
		OHLC: domain.OHLC{
			Symbol: "HPG", Resolution: "1", OpenTime: open, CloseTime: open.Add(time.Minute),
			Open: 24, High: 25, Low: 23, Close: 24.5, Volume: volume,
		},
		State: state,
	}
}

type recorder struct {
	mu      sync.Mutex
	updates []domain.OHLCUpdate
	resyncs int
}

func (r *recorder) PublishOHLC(u domain.OHLCUpdate) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updates = append(r.updates, u)
}

func (r *recorder) Resync() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resyncs++
}

func (r *recorder) state() ([]domain.OHLCUpdate, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.OHLCUpdate(nil), r.updates...), r.resyncs
}

type OHLCPubSubSuite struct {
	suite.Suite
	ctx       context.Context
	cancel    context.CancelFunc
	server    *miniredis.Miniredis
	client    *goredis.Client
	publisher *OHLCPublisher
	received  *recorder
	done      chan error
}

func TestOHLCPubSubSuite(t *testing.T) {
	suite.Run(t, new(OHLCPubSubSuite))
}

func (s *OHLCPubSubSuite) SetupTest() {
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.server = miniredis.RunT(s.T())
	s.client = goredis.NewClient(&goredis.Options{Addr: s.server.Addr()})
	s.publisher = NewOHLCPublisher(s.client)
	s.publisher.now = func() time.Time { return openTime.Add(30 * time.Second) }
	s.received = &recorder{}
}

func (s *OHLCPubSubSuite) TearDownTest() {
	s.cancel()
	s.client.Close()
}

func (s *OHLCPubSubSuite) publish(u domain.OHLCUpdate) {
	s.Require().NoError(s.publisher.PublishOHLC(s.ctx, u))
}

func (s *OHLCPubSubSuite) subscribe() {
	ctx, received, done := s.ctx, s.received, make(chan error, 1)
	subscriber := NewOHLCSubscriber(s.client, otelx.NewNopLogger())
	go func() { done <- subscriber.Run(ctx, received) }()
	s.done = done
}

func (s *OHLCPubSubSuite) expect(want ...domain.OHLCUpdate) {
	s.Eventually(func() bool {
		got, _ := s.received.state()
		return len(got) >= len(want)
	}, 2*time.Second, time.Millisecond)
	got, _ := s.received.state()
	s.Equal(want, got)
}

func (s *OHLCPubSubSuite) TestSnapshotFollowsOnlyLiveOHLC() {
	s.publish(update(0, 100, domain.OHLCLive))
	s.Equal(30*time.Second+snapshotRetention, s.server.TTL("ohlc:live:1:HPG"))

	s.publish(update(1, 50, domain.OHLCLive))
	s.publish(update(0, 100, domain.OHLCClosed))
	s.publish(update(0, 120, domain.OHLCCorrected))

	s.subscribe()
	s.expect(update(1, 50, domain.OHLCLive))
}

func (s *OHLCPubSubSuite) TestEndedOHLCIsNotStored() {
	s.publisher.now = func() time.Time { return openTime.Add(time.Hour) }
	s.publish(update(0, 100, domain.OHLCLive))
	s.False(s.server.Exists("ohlc:live:1:HPG"))
}

func (s *OHLCPubSubSuite) TestReplaysSnapshotsThenUpdates() {
	s.publish(update(0, 100, domain.OHLCLive))
	s.subscribe()
	s.expect(update(0, 100, domain.OHLCLive))

	s.server.Publish(OHLCChannel("1", "HPG"), "not json")
	s.publish(update(0, 300, domain.OHLCClosed))
	s.expect(update(0, 100, domain.OHLCLive), update(0, 300, domain.OHLCClosed))

	_, resyncs := s.received.state()
	s.Zero(resyncs, "the first subscription loses nothing")
}

func (s *OHLCPubSubSuite) TestLostConnectionReplaysSnapshotsAndResyncs() {
	s.publish(update(0, 100, domain.OHLCLive))
	s.subscribe()
	s.expect(update(0, 100, domain.OHLCLive))

	s.server.Close()
	s.Require().NoError(s.server.Restart())

	s.Eventually(func() bool {
		_, resyncs := s.received.state()
		return resyncs == 1
	}, 5*time.Second, 5*time.Millisecond)
	s.expect(update(0, 100, domain.OHLCLive), update(0, 100, domain.OHLCLive))
}

func (s *OHLCPubSubSuite) TestStopsWhenContextDone() {
	s.publish(update(0, 100, domain.OHLCLive))
	s.subscribe()
	s.expect(update(0, 100, domain.OHLCLive))

	s.cancel()
	select {
	case err := <-s.done:
		s.NoError(err)
	case <-time.After(2 * time.Second):
		s.FailNow("Run did not return")
	}
}
