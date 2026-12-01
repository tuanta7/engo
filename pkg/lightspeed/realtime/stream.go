package realtime

type Stream struct {
	symbol string
	data   chan []byte
}
