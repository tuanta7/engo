package websocket

import (
	"encoding/json"
	"fmt"

	ws "github.com/coder/websocket"
	"github.com/vmihailenco/msgpack/v5"
)

type Encoding string

const (
	EncodingJSON    Encoding = "json"
	EncodingMsgPack Encoding = "msgpack"
)

func (e Encoding) Valid() bool {
	return e == EncodingJSON || e == EncodingMsgPack
}

// frameType is the WebSocket frame type carrying this encoding.
func (e Encoding) frameType() ws.MessageType {
	if e == EncodingMsgPack {
		return ws.MessageBinary
	}
	return ws.MessageText
}

func (e Encoding) Marshal(v any) ([]byte, error) {
	switch e {
	case EncodingJSON:
		return json.Marshal(v)
	case EncodingMsgPack:
		return msgpack.Marshal(v)
	default:
		return nil, fmt.Errorf("unsupported encoding %q", e)
	}
}

func (e Encoding) Unmarshal(data []byte, v any) error {
	switch e {
	case EncodingJSON:
		return json.Unmarshal(data, v)
	case EncodingMsgPack:
		return msgpack.Unmarshal(data, v)
	default:
		return fmt.Errorf("unsupported encoding %q", e)
	}
}
