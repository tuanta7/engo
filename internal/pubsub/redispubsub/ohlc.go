// Package redispubsub publishes OHLC updates over Redis pub/sub and keeps a
// snapshot of every live OHLC in Redis keys, so a subscriber that starts late
// or loses its connection can catch up.
package redispubsub

import "time"

const (
	ohlcChannelPrefix = "md.ohlc."
	liveOHLCKeyPrefix = "ohlc:live:"

	// snapshotRetention outlives the period, which closes slightly late.
	snapshotRetention = time.Minute

	scanBatchSize = 500
)

func OHLCChannel(resolution, symbol string) string {
	return ohlcChannelPrefix + resolution + "." + symbol
}

func liveOHLCKey(resolution, symbol string) string {
	return liveOHLCKeyPrefix + resolution + ":" + symbol
}
