package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ws "github.com/coder/websocket"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

const tradeFrame = `{"T":"t","symbol":"HPG","matchPrice":18.25,"matchQtty":10}`

type ReconnectSuite struct {
	suite.Suite
	ctx         context.Context
	cancel      context.CancelFunc
	connections atomic.Int32
	// afterSubscribe decides what connection number n does once subscribed.
	afterSubscribe func(ctx context.Context, conn *ws.Conn, n int32)
	rejectAuthFrom int32
	server         *httptest.Server
	serving        sync.WaitGroup
}

func TestReconnectSuite(t *testing.T) {
	suite.Run(t, new(ReconnectSuite))
}

func (s *ReconnectSuite) SetupTest() {
	s.ctx, s.cancel = context.WithTimeout(context.Background(), 5*time.Second)
	s.connections.Store(0)
	s.rejectAuthFrom = 1000
	s.server = httptest.NewServer(http.HandlerFunc(s.serveDNSE))
}

func (s *ReconnectSuite) TearDownTest() {
	s.cancel()
	s.serving.Wait()
	s.server.Close()
}

func (s *ReconnectSuite) serveDNSE(w http.ResponseWriter, r *http.Request) {
	s.serving.Add(1)
	defer s.serving.Done()
	conn, err := ws.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	n := s.connections.Add(1)

	_ = conn.Write(s.ctx, ws.MessageText, []byte(`{"action":"welcome","session_id":"1"}`))
	if _, _, err := conn.Read(s.ctx); err != nil {
		return
	}
	if n >= s.rejectAuthFrom {
		_ = conn.Write(s.ctx, ws.MessageText, []byte(`{"action":"auth_error","code":"A1","message":"bad key"}`))
		return
	}
	_ = conn.Write(s.ctx, ws.MessageText, []byte(`{"action":"auth_success"}`))

	_, data, err := conn.Read(s.ctx)
	if err != nil {
		return
	}
	var req subscriptionRequest
	if json.Unmarshal(data, &req) != nil || req.Action != "subscribe" || req.Channels[0].Symbols[0] != "HPG" {
		return
	}
	s.afterSubscribe(s.ctx, conn, n)
}

func (s *ReconnectSuite) run(handler Handler[lightspeed.Trade], opts ...Option) error {
	opts = append([]Option{
		WithBaseURL("ws" + strings.TrimPrefix(s.server.URL, "http")),
		WithReconnectBackoff(lightspeed.Backoff{Base: time.Millisecond, Max: 5 * time.Millisecond}),
	}, opts...)
	client, err := NewClient(s.ctx, opts...)
	s.Require().NoError(err)
	s.Require().NoError(client.SubscribeTrades(s.ctx, []string{"HPG"}, lightspeed.BoardG1, handler))
	return client.Run(s.ctx)
}

func (s *ReconnectSuite) TestResubscribesAfterDrop() {
	s.afterSubscribe = func(ctx context.Context, conn *ws.Conn, _ int32) {
		_ = conn.Write(ctx, ws.MessageText, []byte(tradeFrame))
	}
	trades, reconnects := 0, 0

	err := s.run(func(context.Context, lightspeed.Trade) error {
		if trades++; trades == 3 {
			s.cancel()
		}
		return nil
	}, WithOnReconnect(func() { reconnects++ }))

	s.ErrorIs(err, context.Canceled)
	s.Equal(3, trades)
	s.Equal(2, reconnects)
}

func (s *ReconnectSuite) TestSilentConnectionIsReplaced() {
	s.afterSubscribe = func(ctx context.Context, conn *ws.Conn, n int32) {
		if n > 1 {
			_ = conn.Write(ctx, ws.MessageText, []byte(tradeFrame))
		}
		<-ctx.Done()
	}

	err := s.run(func(context.Context, lightspeed.Trade) error {
		s.cancel()
		return nil
	}, WithIdleTimeout(50*time.Millisecond))

	s.ErrorIs(err, context.Canceled)
	s.Equal(int32(2), s.connections.Load())
}

func (s *ReconnectSuite) TestHandlerErrorStopsRun() {
	s.afterSubscribe = func(ctx context.Context, conn *ws.Conn, _ int32) {
		_ = conn.Write(ctx, ws.MessageText, []byte(tradeFrame))
		<-ctx.Done()
	}
	errHandler := errors.New("handler failed")

	err := s.run(func(context.Context, lightspeed.Trade) error { return errHandler })

	s.ErrorIs(err, errHandler)
	s.Equal(int32(1), s.connections.Load())
}

func (s *ReconnectSuite) TestRejectedCredentialsStopRun() {
	s.rejectAuthFrom = 2
	s.afterSubscribe = func(context.Context, *ws.Conn, int32) {}

	err := s.run(func(context.Context, lightspeed.Trade) error { return nil })

	var authErr *AuthError
	s.ErrorAs(err, &authErr)
	s.Equal(int32(2), s.connections.Load())
}
