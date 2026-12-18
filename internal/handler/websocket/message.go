package websocket

import (
	"fmt"
	"strings"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// Client → server:
//
//	{"action":"subscribe","topics":["ohlc.1.HPG","ohlc.5.VNM"]}
//	{"action":"unsubscribe","topics":["ohlc.1.HPG"]}
//
// Server → client:
//
//	{"type":"subscribed","topics":["ohlc.1.HPG"]}
//	{"type":"ohlc","topic":"ohlc.1.HPG","data":{...OHLC...,"closed":false}}
//	{"type":"unsubscribed","topics":["ohlc.1.HPG"]}
//	{"type":"error","message":"..."}
//
// After "subscribed", the latest OHLC of each topic is sent right away if
// the hub has one, then every update.
const (
	actionSubscribe   = "subscribe"
	actionUnsubscribe = "unsubscribe"

	typeOHLC         = "ohlc"
	typeSubscribed   = "subscribed"
	typeUnsubscribed = "unsubscribed"
	typeError        = "error"

	ohlcTopicPrefix = "ohlc."
	maxSymbolLength = 20
)

type request struct {
	Action string   `json:"action"`
	Topics []string `json:"topics"`
}

type response struct {
	Type    string   `json:"type"`
	Topic   string   `json:"topic,omitempty"`
	Topics  []string `json:"topics,omitempty"`
	Data    any      `json:"data,omitempty"`
	Message string   `json:"message,omitempty"`
}

type ohlcData struct {
	domain.OHLC
	Closed bool `json:"closed"`
}

// OHLCTopic returns the topic clients subscribe to for one symbol and
// resolution, such as ohlc.1.HPG.
func OHLCTopic(resolution, symbol string) string {
	return ohlcTopicPrefix + resolution + "." + symbol
}

// parseTopic validates a topic sent by a client and returns its normalized
// form, with the symbol upper-cased.
func parseTopic(s string) (string, error) {
	parts := strings.Split(strings.TrimSpace(s), ".")
	if len(parts) != 3 || parts[0]+"." != ohlcTopicPrefix {
		return "", fmt.Errorf("unknown topic %q, want ohlc.{resolution}.{symbol}", s)
	}
	r, err := lightspeed.ParseResolution(parts[1])
	if err != nil {
		return "", fmt.Errorf("topic %q: invalid resolution %q", s, parts[1])
	}
	symbol := strings.ToUpper(parts[2])
	if !validSymbol(symbol) {
		return "", fmt.Errorf("topic %q: invalid symbol %q", s, parts[2])
	}
	return OHLCTopic(string(r), symbol), nil
}

func validSymbol(s string) bool {
	if s == "" || len(s) > maxSymbolLength {
		return false
	}
	for _, c := range s {
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// supersedes reports whether next should replace cur as the latest OHLC of a
// topic: a later period wins, then more volume, then closed over live. An
// identical message is a duplicate, for example a snapshot replayed after the
// update it was taken from.
func supersedes(next, cur ohlcData) bool {
	if !next.OpenTime.Equal(cur.OpenTime) {
		return next.OpenTime.After(cur.OpenTime)
	}
	if next.Volume != cur.Volume {
		return next.Volume > cur.Volume
	}
	return next.Closed && !cur.Closed
}
