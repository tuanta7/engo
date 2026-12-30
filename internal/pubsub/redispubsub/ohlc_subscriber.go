package redispubsub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/otelx"
)

// subscriberBufferSize is how many messages go-redis buffers while the
// handler is busy, for example while snapshots are being replayed.
const subscriberBufferSize = 1024

// OHLCHandler is called from one goroutine.
type OHLCHandler interface {
	PublishOHLC(update domain.OHLCUpdate)
	// Resync is called when updates may have been lost.
	Resync()
}

type OHLCSubscriber struct {
	client *goredis.Client
	logger *otelx.Logger
}

func NewOHLCSubscriber(client *goredis.Client, logger *otelx.Logger) *OHLCSubscriber {
	return &OHLCSubscriber{
		client: client,
		logger: logger,
	}
}

// Run delivers every published update to handler until ctx is done. Each time
// the subscription starts, also after a lost connection, the live snapshots
// are replayed first.
//
// Snapshots are read after subscribing so no update falls in between. One can
// therefore be older than an update already delivered, and the handler must
// keep the newer of the two.
func (s *OHLCSubscriber) Run(ctx context.Context, handler OHLCHandler) error {
	pubsub := s.client.PSubscribe(ctx, ohlcChannelPrefix+"*")
	defer pubsub.Close()
	events := pubsub.ChannelWithSubscriptions(goredis.WithChannelSize(subscriberBufferSize))

	subscribedBefore := false
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-events:
			if !ok {
				return errors.New("OHLC subscription closed")
			}
			switch event := event.(type) {
			case *goredis.Subscription:
				if err := s.replaySnapshots(ctx, handler); err != nil {
					return err
				}
				if subscribedBefore {
					s.logger.Warn("resubscribed to OHLC updates")
					handler.Resync()
				}
				subscribedBefore = true
			case *goredis.Message:
				var update domain.OHLCUpdate
				if err := json.Unmarshal([]byte(event.Payload), &update); err != nil {
					s.logger.Warn("skip malformed OHLC message", otelx.String("channel", event.Channel), otelx.Error(err))
					continue
				}
				handler.PublishOHLC(update)
			}
		}
	}
}

func (s *OHLCSubscriber) replaySnapshots(ctx context.Context, handler OHLCHandler) error {
	keys := s.client.Scan(ctx, 0, liveOHLCKeyPrefix+"*", scanBatchSize).Iterator()
	for keys.Next(ctx) {
		payload, err := s.client.Get(ctx, keys.Val()).Bytes()
		if errors.Is(err, goredis.Nil) {
			continue // expired since the scan
		} else if err != nil {
			return fmt.Errorf("get live OHLC: %w", err)
		}
		var update domain.OHLCUpdate
		if err := json.Unmarshal(payload, &update); err != nil {
			return fmt.Errorf("decode live OHLC %s: %w", keys.Val(), err)
		}
		handler.PublishOHLC(update)
	}
	if err := keys.Err(); err != nil {
		return fmt.Errorf("scan live OHLC: %w", err)
	}
	return nil
}
