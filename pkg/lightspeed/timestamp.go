package lightspeed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

// Timestamp is a time.Time that decodes every time format the DNSE streams use:
// a protobuf-style {"Seconds","Nanos"} object, an RFC 3339 string, or a unix
// number (seconds, or milliseconds when larger than 1e12).
type Timestamp struct {
	time.Time
}

const unixMillisThreshold = 1e12

func (t *Timestamp) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		return nil
	}

	var v any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("lightspeed: decode timestamp: %w", err)
	}
	if n, ok := v.(json.Number); ok {
		f, err := n.Float64()
		if err != nil {
			return fmt.Errorf("lightspeed: decode timestamp %s: %w", n, err)
		}
		v = f
	}
	return t.set(v)
}

func (t *Timestamp) DecodeMsgpack(dec *msgpack.Decoder) error {
	v, err := dec.DecodeInterface()
	if err != nil {
		return fmt.Errorf("lightspeed: decode timestamp: %w", err)
	}
	return t.set(v)
}

func (t *Timestamp) set(v any) error {
	switch v := v.(type) {
	case nil:
		t.Time = time.Time{}
	case time.Time:
		t.Time = v.UTC()
	case string:
		if v == "" {
			t.Time = time.Time{}
			return nil
		}
		parsed, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			return fmt.Errorf("lightspeed: decode timestamp %q: %w", v, err)
		}
		t.Time = parsed.UTC()
	case map[string]any:
		seconds, _ := toFloat(v["Seconds"])
		nanos, _ := toFloat(v["Nanos"])
		t.Time = time.Unix(int64(seconds), int64(nanos)).UTC()
	default:
		f, ok := toFloat(v)
		if !ok {
			return fmt.Errorf("lightspeed: decode timestamp: unsupported type %T", v)
		}
		t.Time = fromUnix(f)
	}
	return nil
}

func fromUnix(f float64) time.Time {
	if f > unixMillisThreshold {
		return time.UnixMilli(int64(f)).UTC()
	}
	sec, frac := math.Modf(f)
	return time.Unix(int64(sec), int64(frac*1e9)).UTC()
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint8:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
