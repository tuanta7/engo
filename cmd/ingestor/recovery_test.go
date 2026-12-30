package main

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/repository/mongorepo"
	"github.com/tuanta7/engo/internal/testservices"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
)

const sessionLength = 6 * time.Minute

var sessionStart = time.Date(2026, 12, 16, 2, 15, 0, 0, time.UTC)

// RecoverySuite runs the whole ingestor against real MongoDB and Redis.
type RecoverySuite struct {
	suite.Suite
	redis    *goredis.Client
	exchange *fakeExchange
	database *mongodb.Database
}

func TestRecoverySuite(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}
	suite.Run(t, new(RecoverySuite))
}

func (s *RecoverySuite) SetupTest() {
	s.database = testservices.NewMongoDatabase(s.T())
	s.redis = testservices.NewRedisClient(s.T())
}

func (s *RecoverySuite) TearDownTest() {
	s.exchange.cutConnections()
	s.exchange.server.Close()
}

// start runs an ingestor and returns a function that stops it.
func (s *RecoverySuite) start() (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	i := &ingestor{
		cfg: Config{
			DNSE:    DNSEConfig{RESTURL: s.exchange.server.URL, WebSocketURL: s.exchange.webSocketURL()},
			Symbols: []string{"HPG", "FPT"},
			History: HistoryConfig{Lookback: map[lightspeed.Resolution]time.Duration{lightspeed.Resolution1Minute: time.Hour}},
		},
		database: s.database,
		redis:    s.redis,
		logger:   otelx.NewNopLogger(),
		now:      s.exchange.now,
	}
	done := make(chan error, 1)
	go func() { done <- i.run(ctx) }()
	return func() {
		cancel()
		s.ErrorIs(<-done, context.Canceled)
	}
}

func (s *RecoverySuite) requireStoredEqualsTape() {
	repository := mongorepo.NewOHLCRepository(s.database)
	for _, symbol := range []string{"HPG", "FPT"} {
		want := s.exchange.ohlcUntil(symbol, s.exchange.now())
		s.Require().Len(want, int(sessionLength/time.Minute))
		s.Require().EventuallyWithT(func(c *assert.CollectT) {
			got, err := repository.ListOHLC(context.Background(), symbol, lightspeed.Resolution1Minute, sessionStart, sessionStart.Add(time.Hour))
			assert.NoError(c, err)
			assert.Equal(c, want, got)
		}, 5*time.Second, 50*time.Millisecond)
	}
}

func (s *RecoverySuite) TestStreamAloneBuildsExactOHLC() {
	s.exchange = newFakeExchange(newTape(sessionStart, sessionLength, "HPG", "FPT"))
	s.exchange.historyDown = true
	defer s.start()()

	s.exchange.sleepUntil(sessionStart.Add(sessionLength + time.Minute))
	s.requireStoredEqualsTape()
}

func (s *RecoverySuite) TestRecoversFromLostTradesDisconnectsAndRestart() {
	s.exchange = newFakeExchange(newTape(sessionStart, sessionLength, "HPG", "FPT"))
	s.exchange.unreliable = true
	stop := s.start()

	s.exchange.sleepUntil(sessionStart.Add(100 * time.Second))
	s.exchange.cutConnections()

	s.exchange.sleepUntil(sessionStart.Add(170 * time.Second))
	stop()
	s.exchange.sleepUntil(sessionStart.Add(250 * time.Second))
	stop = s.start()
	defer func() { stop() }()

	s.exchange.sleepUntil(sessionStart.Add(sessionLength + 3*time.Minute))
	s.exchange.cutConnections()

	s.requireStoredEqualsTape()
	s.Positive(s.exchange.dropped.Load())
	s.GreaterOrEqual(s.exchange.connections.Load(), int32(4))
}
