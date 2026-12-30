package livews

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
//	{"type":"ohlc","topic":"ohlc.1.HPG","data":{...OHLC...,"state":"live"}}
//	{"type":"resync"}
//	{"type":"unsubscribed","topics":["ohlc.1.HPG"]}
//	{"type":"error","message":"..."}
//
// After "subscribed", the latest OHLC of each topic is sent right away if
// the hub has one, then every update. "resync" means updates may have been
// lost and the client must load the history again.
const (
	actionSubscribe   = "subscribe"
	actionUnsubscribe = "unsubscribe"

	typeOHLC         = "ohlc"
	typeSubscribed   = "subscribed"
	typeUnsubscribed = "unsubscribed"
	typeResync       = "resync"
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

// supersedes reports whether next should replace current as the latest update of
// a topic. A replayed snapshot can be older than what was already sent.
func supersedes(next, current domain.OHLCUpdate) bool {
	switch {
	case !next.OpenTime.Equal(current.OpenTime):
		return next.OpenTime.After(current.OpenTime)
	case next.State != current.State:
		return next.State == domain.OHLCCorrected || current.State == domain.OHLCLive
	case next.State == domain.OHLCCorrected:
		return true
	default:
		return next.Volume >= current.Volume && !next.SameValues(current.OHLC)
	}
}

// completesOlderPeriod reports whether next is the final OHLC of a period
// before current's. Clients still need it, but it is not the latest.
func completesOlderPeriod(next, current domain.OHLCUpdate) bool {
	return next.State != domain.OHLCLive && next.OpenTime.Before(current.OpenTime)
}
