package main

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	ws "github.com/coder/websocket"
	"github.com/tuanta7/engo/internal/domain"
)

// clockSpeed is how many market seconds pass in one real second.
const clockSpeed = 60

type tapeTrade struct {
	Symbol    string
	Price     float64
	Quantity  int64 // tens of shares, as DNSE sends it
	DayVolume int64
	Time      time.Time
}

// newTape returns a session in which every symbol trades about once a second.
func newTape(start time.Time, length time.Duration, symbols ...string) []tapeTrade {
	random := rand.New(rand.NewPCG(1, 2))
	dayVolumes := make(map[string]int64)
	var tape []tapeTrade
	for t := start; t.Before(start.Add(length)); t = t.Add(time.Second) {
		for _, symbol := range symbols {
			quantity := 1 + random.Int64N(100)
			dayVolumes[symbol] += quantity
			tape = append(tape, tapeTrade{
				Symbol:    symbol,
				Price:     float64(1800+random.IntN(100)) / 100,
				Quantity:  quantity,
				DayVolume: dayVolumes[symbol],
				Time:      t,
			})
		}
	}
	return tape
}

// fakeExchange stands in for DNSE. It plays tape against its own clock: REST
// knows every trade made so far, the stream loses and repeats some of them.
type fakeExchange struct {
	tape        []tapeTrade
	clockStart  time.Time
	realStart   time.Time
	unreliable  bool
	historyDown bool
	server      *httptest.Server

	dropped     atomic.Int32
	connections atomic.Int32

	mu    sync.Mutex
	conns map[*ws.Conn]struct{}
}

func newFakeExchange(tape []tapeTrade) *fakeExchange {
	e := &fakeExchange{
		tape:       tape,
		clockStart: tape[0].Time.Add(-30 * time.Second),
		realStart:  time.Now(),
		conns:      make(map[*ws.Conn]struct{}),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /price/ohlc", e.serveOHLC)
	mux.HandleFunc("GET /v1/stream", e.serveStream)
	e.server = httptest.NewServer(mux)
	return e
}

func (e *fakeExchange) now() time.Time {
	return e.clockStart.Add(time.Since(e.realStart) * clockSpeed)
}

func (e *fakeExchange) sleepUntil(t time.Time) {
	time.Sleep(t.Sub(e.now()) / clockSpeed)
}

func (e *fakeExchange) webSocketURL() string {
	return "ws" + strings.TrimPrefix(e.server.URL, "http") + "/v1/stream"
}

func (e *fakeExchange) cutConnections() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for conn := range e.conns {
		conn.CloseNow()
	}
}

// ohlcUntil is a plain batch aggregation, independent of the code under test.
func (e *fakeExchange) ohlcUntil(symbol string, now time.Time) []domain.OHLC {
	var ohlc []domain.OHLC
	for _, t := range e.tape {
		if t.Symbol != symbol || t.Time.After(now) {
			continue
		}
		openTime := t.Time.Truncate(time.Minute)
		if len(ohlc) == 0 || !ohlc[len(ohlc)-1].OpenTime.Equal(openTime) {
			ohlc = append(ohlc, domain.OHLC{
				Symbol: symbol, Resolution: "1", OpenTime: openTime, CloseTime: openTime.Add(time.Minute),
				Open: t.Price, High: t.Price, Low: t.Price,
			})
		}
		o := &ohlc[len(ohlc)-1]
		o.High, o.Low, o.Close = max(o.High, t.Price), min(o.Low, t.Price), t.Price
		o.Volume += t.Quantity * 10
	}
	return ohlc
}

func (e *fakeExchange) serveOHLC(w http.ResponseWriter, r *http.Request) {
	if e.historyDown {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	query := r.URL.Query()
	from, _ := strconv.ParseInt(query.Get("from"), 10, 64)
	to, _ := strconv.ParseInt(query.Get("to"), 10, 64)

	columns := map[string][]any{"t": {}, "o": {}, "h": {}, "l": {}, "c": {}, "v": {}}
	for _, o := range e.ohlcUntil(query.Get("symbol"), e.now()) {
		if open := o.OpenTime.Unix(); open > from && open <= to {
			columns["t"] = append(columns["t"], open)
			columns["o"] = append(columns["o"], o.Open)
			columns["h"] = append(columns["h"], o.High)
			columns["l"] = append(columns["l"], o.Low)
			columns["c"] = append(columns["c"], o.Close)
			columns["v"] = append(columns["v"], o.Volume)
		}
	}
	_ = json.NewEncoder(w).Encode(columns)
}

func (e *fakeExchange) serveStream(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, reply := range []string{`{"action":"welcome","session_id":"1"}`, `{"action":"auth_success"}`} {
		if conn.Write(ctx, ws.MessageText, []byte(reply)) != nil {
			return
		}
		if _, _, err := conn.Read(ctx); err != nil { // the auth, then the subscribe request
			return
		}
	}

	e.connections.Add(1)
	e.mu.Lock()
	e.conns[conn] = struct{}{}
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.conns, conn)
		e.mu.Unlock()
	}()
	disconnected := conn.CloseRead(ctx)

	connectedAt := e.now()
	for _, t := range e.tape {
		if t.Time.Before(connectedAt) {
			continue
		}
		e.sleepUntil(t.Time)
		if disconnected.Err() != nil {
			return
		}
		copies := 1
		if e.unreliable {
			switch rand.IntN(10) {
			case 0:
				copies = 0
				e.dropped.Add(1)
			case 1:
				copies = 2
			}
		}
		for range copies {
			if conn.Write(ctx, ws.MessageText, tradeMessage(t)) != nil {
				return
			}
		}
	}
	<-disconnected.Done()
}

func tradeMessage(t tapeTrade) []byte {
	message, _ := json.Marshal(map[string]any{
		"T": "t", "marketId": "STO", "boardId": "G1", "symbol": t.Symbol,
		"matchPrice": t.Price, "matchQtty": t.Quantity, "totalVolumeTraded": t.DayVolume,
		"time": map[string]any{"Seconds": t.Time.Unix(), "Nanos": t.Time.Nanosecond()},
	})
	return message
}
