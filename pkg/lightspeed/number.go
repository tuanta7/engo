package lightspeed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/vmihailenco/msgpack/v5"
)

// Int64 is an int64 that also accepts quoted ("12") and exponent (494e3)
// forms. The derivative OHLC stream sends volume as a string.
type Int64 int64

func (n *Int64) UnmarshalJSON(b []byte) error {
	b = bytes.Trim(b, `"`)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*n = 0
		return nil
	}
	return n.parse(string(b))
}

func (n *Int64) DecodeMsgpack(dec *msgpack.Decoder) error {
	v, err := dec.DecodeInterface()
	if err != nil {
		return fmt.Errorf("lightspeed: decode integer: %w", err)
	}
	switch v := v.(type) {
	case nil:
		*n = 0
	case string:
		return n.parse(v)
	default:
		f, ok := toFloat(v)
		if !ok {
			return fmt.Errorf("lightspeed: decode integer: unsupported type %T", v)
		}
		*n = Int64(f)
	}
	return nil
}

func (n *Int64) parse(s string) error {
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		*n = Int64(i)
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("lightspeed: decode integer %q: %w", s, err)
	}
	*n = Int64(f)
	return nil
}

var _ json.Unmarshaler = (*Int64)(nil)
