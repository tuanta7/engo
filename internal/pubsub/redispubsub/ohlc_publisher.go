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

// PublishOHLC publishes update, and stores it as the snapshot when it is live.
// A closed or corrected OHLC leaves the snapshot alone: the next period may
// already be live.
func (p *OHLCPublisher) PublishOHLC(ctx context.Context, update domain.OHLCUpdate) error {
	payload, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("encode OHLC: %w", err)
	}

	channel := OHLCChannel(update.Resolution, update.Symbol)
	ttl := update.CloseTime.Sub(p.now()) + snapshotRetention
	_, err = p.client.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		if update.State == domain.OHLCLive && ttl > 0 {
			pipe.Set(ctx, liveOHLCKey(update.Resolution, update.Symbol), payload, ttl)
		}
		pipe.Publish(ctx, channel, payload)
		return nil
	})
	if err != nil {
		return fmt.Errorf("publish OHLC to %s: %w", channel, err)
	}
	return nil
}
