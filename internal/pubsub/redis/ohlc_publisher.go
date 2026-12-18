package redispubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/tuanta7/engo/internal/domain"
)

type OHLCPublisher struct {
	client *goredis.Client
	now    func() time.Time
}

func NewOHLCPublisher(client *goredis.Client) *OHLCPublisher {
	return &OHLCPublisher{
		client: client,
		now:    time.Now,
	}
}

// PublishOHLC publishes o and updates its snapshot in one round trip. A live
// OHLC is stored as the snapshot; a closed one removes it.
func (p *OHLCPublisher) PublishOHLC(ctx context.Context, o domain.OHLC, closed bool) error {
	payload, err := json.Marshal(OHLCMessage{OHLC: o, Closed: closed})
	if err != nil {
		return fmt.Errorf("encode OHLC: %w", err)
	}

	key := LiveOHLCKey(o.Resolution, o.Symbol)
	ttl := o.CloseTime.Sub(p.now()) + liveOHLCRetention
	_, err = p.client.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		pipe.Publish(ctx, OHLCChannel(o.Resolution, o.Symbol), payload)
		if closed || ttl <= 0 {
			// A non-positive TTL would store the key without expiry.
			pipe.Del(ctx, key)
		} else {
			pipe.Set(ctx, key, payload, ttl)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("publish OHLC %s: %w", key, err)
	}
	return nil
}

// LiveOHLC returns every stored live OHLC snapshot.
func (p *OHLCPublisher) LiveOHLC(ctx context.Context) ([]domain.OHLC, error) {
	return liveOHLC(ctx, p.client)
}
