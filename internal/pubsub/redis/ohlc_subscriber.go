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
// handler is busy, for example while the live snapshots are being replayed.
const subscriberBufferSize = 1024

// OHLCHandler receives every OHLC update. It is called from one goroutine.
type OHLCHandler func(o domain.OHLC, closed bool)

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

// Run subscribes to every OHLC channel, replays the live snapshots, then
// delivers published updates until ctx is done.
//
// It subscribes before reading the snapshots so no update falls in between.
// A snapshot can therefore be older than an update already delivered, so the
// handler must keep the newer of the two.
func (s *OHLCSubscriber) Run(ctx context.Context, handle OHLCHandler) error {
	ps := s.client.PSubscribe(ctx, ohlcChannelPrefix+"*")
	defer ps.Close()

	if _, err := ps.Receive(ctx); err != nil {
		return fmt.Errorf("subscribe OHLC: %w", err)
	}
	messages := ps.Channel(goredis.WithChannelSize(subscriberBufferSize))

	snapshots, err := s.LiveOHLC(ctx)
	if err != nil {
		return err
	}
	for _, o := range snapshots {
		handle(o, false)
	}
	s.logger.Info("subscribed to OHLC updates", otelx.Int("snapshots", len(snapshots)))

	for {
		select {
		case <-ctx.Done():
			return nil
		case m, ok := <-messages:
			if !ok {
				return errors.New("OHLC subscription closed")
			}
			var msg OHLCMessage
			if err := json.Unmarshal([]byte(m.Payload), &msg); err != nil {
				s.logger.Warn("skip malformed OHLC message", otelx.String("channel", m.Channel), otelx.Error(err))
				continue
			}
			handle(msg.OHLC, msg.Closed)
		}
	}
}

func (s *OHLCSubscriber) LiveOHLC(ctx context.Context) ([]domain.OHLC, error) {
	return liveOHLC(ctx, s.client)
}
