package realtime

import "sync"

// Stream represents a data channel within a WebSocket connection
type Stream struct {
	channel string
	symbols []string
	data    chan []byte
}

type Streams struct {
	mu      sync.RWMutex
	streams map[string]Stream
}
