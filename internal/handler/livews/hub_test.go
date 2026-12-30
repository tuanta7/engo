package livews

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ws "github.com/coder/websocket"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/otelx"
)

type received struct {
	Type    string            `json:"type"`
	Topic   string            `json:"topic"`
	Topics  []string          `json:"topics"`
	Data    domain.OHLCUpdate `json:"data"`
	Message string            `json:"message"`
}

type HubSuite struct {
	suite.Suite
	hub    *Hub
	server *httptest.Server
	conns  []*ws.Conn
	start  time.Time
}

func TestHubSuite(t *testing.T) {
	suite.Run(t, new(HubSuite))
}

func (s *HubSuite) SetupTest() {
	s.hub = NewHub(HubConfig{}, otelx.NewNopLogger())
	s.server = httptest.NewServer(s.hub)
	s.start = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)
}

func (s *HubSuite) TearDownTest() {
	// Drop the test clients first: they never answer the hub's close frame.
	for _, conn := range s.conns {
		conn.CloseNow()
	}
	s.conns = nil
	s.hub.Close()
	s.server.Close()
}

func (s *HubSuite) update(symbol string, minute int, volume int64, state domain.OHLCState) domain.OHLCUpdate {
	openTime := s.start.Add(time.Duration(minute) * time.Minute)
	return domain.OHLCUpdate{
		OHLC: domain.OHLC{
			Symbol:     symbol,
			Resolution: "1",
			OpenTime:   openTime,
			CloseTime:  openTime.Add(time.Minute),
			Close:      24.5,
			Volume:     volume,
		},
		State: state,
	}
}

func (s *HubSuite) dial() *ws.Conn {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, _, err := ws.Dial(ctx, "ws"+strings.TrimPrefix(s.server.URL, "http"), nil)
	s.Require().NoError(err)
	s.conns = append(s.conns, conn)
	return conn
}

func (s *HubSuite) send(conn *ws.Conn, req string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s.Require().NoError(conn.Write(ctx, ws.MessageText, []byte(req)))
}

func (s *HubSuite) read(conn *ws.Conn) received {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	s.Require().NoError(err)
	var msg received
	s.Require().NoError(json.Unmarshal(data, &msg))
	return msg
}

// subscribe subscribes conn to topics and consumes the acknowledgement.
func (s *HubSuite) subscribe(conn *ws.Conn, topics ...string) {
	b, err := json.Marshal(request{Action: actionSubscribe, Topics: topics})
	s.Require().NoError(err)
	s.send(conn, string(b))
	ack := s.read(conn)
	s.Require().Equal(typeSubscribed, ack.Type, ack.Message)
}

func (s *HubSuite) TestSubscribeReplaysLatest() {
	s.hub.PublishOHLC(s.update("HPG", 0, 100, domain.OHLCLive))
	conn := s.dial()

	s.subscribe(conn, "ohlc.1.hpg")

	msg := s.read(conn)
	s.Equal(typeOHLC, msg.Type)
	s.Equal("ohlc.1.HPG", msg.Topic)
	s.Equal(int64(100), msg.Data.Volume)
	s.Equal(domain.OHLCLive, msg.Data.State)
}

func (s *HubSuite) TestFansOutOnlyToSubscribers() {
	hpg, vnm := s.dial(), s.dial()
	s.subscribe(hpg, "ohlc.1.HPG")
	s.subscribe(vnm, "ohlc.1.VNM")

	s.hub.PublishOHLC(s.update("VNM", 0, 50, domain.OHLCLive))
	s.hub.PublishOHLC(s.update("HPG", 0, 100, domain.OHLCLive))

	s.Equal("ohlc.1.HPG", s.read(hpg).Topic, "HPG must not receive VNM")
	s.Equal("ohlc.1.VNM", s.read(vnm).Topic)
}

func (s *HubSuite) TestDropsStaleUpdates() {
	conn := s.dial()
	s.subscribe(conn, "ohlc.1.HPG")

	s.hub.PublishOHLC(s.update("HPG", 1, 300, domain.OHLCLive))
	s.hub.PublishOHLC(s.update("HPG", 0, 900, domain.OHLCLive)) // older period
	s.hub.PublishOHLC(s.update("HPG", 1, 200, domain.OHLCLive)) // less volume
	s.hub.PublishOHLC(s.update("HPG", 1, 300, domain.OHLCLive)) // duplicate
	s.hub.PublishOHLC(s.update("HPG", 1, 300, domain.OHLCClosed))
	s.hub.PublishOHLC(s.update("HPG", 1, 400, domain.OHLCLive)) // already closed
	s.hub.PublishOHLC(s.update("HPG", 1, 250, domain.OHLCCorrected))

	s.Equal(s.update("HPG", 1, 300, domain.OHLCLive), s.read(conn).Data)
	s.Equal(s.update("HPG", 1, 300, domain.OHLCClosed), s.read(conn).Data)
	s.Equal(s.update("HPG", 1, 250, domain.OHLCCorrected), s.read(conn).Data)
}

func (s *HubSuite) TestOlderPeriodIsForwardedButNotLatest() {
	for _, state := range []domain.OHLCState{domain.OHLCClosed, domain.OHLCCorrected} {
		s.Run(string(state), func() {
			conn := s.dial()
			s.hub.PublishOHLC(s.update("HPG", 5, 300, domain.OHLCLive))
			s.subscribe(conn, "ohlc.1.HPG")
			s.Equal(domain.OHLCLive, s.read(conn).Data.State)

			s.hub.PublishOHLC(s.update("HPG", 2, 900, state))
			s.Equal(s.update("HPG", 2, 900, state), s.read(conn).Data)

			late := s.dial()
			s.subscribe(late, "ohlc.1.HPG")
			s.Equal(s.update("HPG", 5, 300, domain.OHLCLive), s.read(late).Data)
		})
	}
}

func (s *HubSuite) TestResyncReachesEveryConnection() {
	first, second := s.dial(), s.dial()
	s.subscribe(first, "ohlc.1.HPG")
	s.subscribe(second, "ohlc.1.VNM")

	s.hub.Resync()

	s.Equal(typeResync, s.read(first).Type)
	s.Equal(typeResync, s.read(second).Type)
}

func (s *HubSuite) TestUnsubscribe() {
	conn := s.dial()
	s.subscribe(conn, "ohlc.1.HPG", "ohlc.1.VNM")

	s.send(conn, `{"action":"unsubscribe","topics":["ohlc.1.HPG"]}`)
	s.Equal(typeUnsubscribed, s.read(conn).Type)

	s.hub.PublishOHLC(s.update("HPG", 0, 100, domain.OHLCLive))
	s.hub.PublishOHLC(s.update("VNM", 0, 50, domain.OHLCLive))
	s.Equal("ohlc.1.VNM", s.read(conn).Topic)
}

func (s *HubSuite) TestInvalidRequests() {
	conn := s.dial()
	for name, req := range map[string]string{
		"bad JSON":           `{`,
		"unknown action":     `{"action":"buy","topics":["ohlc.1.HPG"]}`,
		"no topics":          `{"action":"subscribe"}`,
		"unknown topic":      `{"action":"subscribe","topics":["tick.HPG"]}`,
		"invalid resolution": `{"action":"subscribe","topics":["ohlc.2.HPG"]}`,
		"invalid symbol":     `{"action":"subscribe","topics":["ohlc.1.HP-G"]}`,
	} {
		s.Run(name, func() {
			s.send(conn, req)
			msg := s.read(conn)
			s.Equal(typeError, msg.Type)
			s.NotEmpty(msg.Message)
		})
	}

	// The connection stays usable after errors.
	s.subscribe(conn, "ohlc.1.HPG")
}

func (s *HubSuite) TestTopicLimit() {
	conn := s.dial()
	topics := make([]string, maxTopicsPerConnection+1)
	for i := range topics {
		topics[i] = OHLCTopic("1", "S"+strings.Repeat("A", i%10)+string(rune('A'+i/10%26))+string(rune('A'+i/260)))
	}
	b, err := json.Marshal(request{Action: actionSubscribe, Topics: topics})
	s.Require().NoError(err)

	s.send(conn, string(b))
	s.Equal(typeError, s.read(conn).Type)
}

func (s *HubSuite) TestSlowClientIsStopped() {
	c := newConnection(nil)
	for range bufferSize {
		c.enqueue([]byte("{}"))
	}
	s.Require().Never(func() bool { return isDone(c) }, 10*time.Millisecond, time.Millisecond,
		"a full buffer is still within limits")

	c.enqueue([]byte("{}"))

	s.True(isDone(c))
	s.Equal(ws.StatusPolicyViolation, c.code)
	s.Equal("client too slow", c.reason)
}

func isDone(c *connection) bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func (s *HubSuite) TestCloseDisconnectsClients() {
	conn := s.dial()
	s.subscribe(conn, "ohlc.1.HPG")

	closed := make(chan struct{})
	go func() {
		s.hub.Close() // waits for the client to answer the close frame
		close(closed)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	s.Equal(ws.StatusGoingAway, ws.CloseStatus(err), err)
	select {
	case <-closed:
	case <-ctx.Done():
		s.Fail("Close did not return")
	}

	_, _, err = ws.Dial(ctx, "ws"+strings.TrimPrefix(s.server.URL, "http"), nil)
	s.Error(err, "a closed hub refuses new connections")
}

func (s *HubSuite) TestParseTopic() {
	for in, want := range map[string]string{
		"ohlc.1.HPG":   "ohlc.1.HPG",
		" ohlc.5.vnm ": "ohlc.5.VNM",
		"ohlc.1H.VN30": "ohlc.1H.VN30",
	} {
		got, err := parseTopic(in)
		s.NoError(err, in)
		s.Equal(want, got)
	}
	for _, in := range []string{"", "ohlc", "ohlc.1", "ohlc.1.HPG.X", "trade.1.HPG", "ohlc.1h.HPG", "ohlc.1.", "ohlc.1.HPG!"} {
		_, err := parseTopic(in)
		s.Error(err, in)
	}
}
