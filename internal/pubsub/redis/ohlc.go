// Package redispubsub publishes market data over Redis pub/sub and keeps a
// snapshot of every live OHLC in Redis keys, so subscribers that start late,
// and the ingestor after a restart, can catch up.
package redispubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/tuanta7/engo/internal/domain"
)

const (
	ohlcChannelPrefix = "md.ohlc."   // queue
	liveOHLCKeyPrefix = "ohlc:live:" // cache

	// liveOHLCRetention keeps a snapshot for this long after its period ends,
	// so an ingestor restarted within that window (a deploy or crash) can still
	// close and save it. Longer outages are filled by the REST backfill instead.
	liveOHLCRetention = 15 * time.Minute

	scanBatchSize = 500
)

// OHLCMessage is the JSON payload published on md.ohlc.{resolution}.{symbol}
// and stored in ohlc:live:{resolution}:{symbol}.
type OHLCMessage struct {
	domain.OHLC
	Closed bool `json:"closed"`
}

func OHLCChannel(resolution, symbol string) string {
	return ohlcChannelPrefix + resolution + "." + symbol
}

func LiveOHLCKey(resolution, symbol string) string {
	return liveOHLCKeyPrefix + resolution + ":" + symbol
}

func liveOHLC(ctx context.Context, client *goredis.Client) ([]domain.OHLC, error) {
	var (
		result []domain.OHLC
		cursor uint64
	)
	for {
		keys, next, err := client.Scan(ctx, cursor, liveOHLCKeyPrefix+"*", scanBatchSize).Result()
		if err != nil {
			return nil, fmt.Errorf("scan live OHLC: %w", err)
		}

		if len(keys) > 0 {
			values, err := client.MGet(ctx, keys...).Result()
			if err != nil {
				return nil, fmt.Errorf("get live OHLC: %w", err)
			}
			for i, v := range values {
				s, ok := v.(string)
				if !ok {
					continue // expired or deleted since the scan
				}
				var msg OHLCMessage
				if err := json.Unmarshal([]byte(s), &msg); err != nil {
					return nil, fmt.Errorf("decode live OHLC %s: %w", keys[i], err)
				}
				result = append(result, msg.OHLC)
			}
		}

		if next == 0 {
			return result, nil
		}
		cursor = next
	}
}
