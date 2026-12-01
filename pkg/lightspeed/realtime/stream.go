package realtime

import "sync"

type Stream struct {
	symbol string
	data   chan []byte
}

type Streams struct {
	mu      sync.RWMutex
	streams map[string]Stream
}
