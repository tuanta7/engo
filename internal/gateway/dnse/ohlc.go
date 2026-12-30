// Package dnse converts DNSE market data to the domain model.
package dnse

import (
	"context"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

type OHLCClient interface {
	GetOHLC(ctx context.Context, params rest.GetOHLCParams) (*rest.GetOHLCResult, error)
}

type OHLCHistory struct {
	client OHLCClient
}

func NewOHLCHistory(client OHLCClient) *OHLCHistory {
	return &OHLCHistory{client: client}
}

// ListOHLC returns the periods opening in [from, to), oldest first. The last
// one may still be live.
func (h *OHLCHistory) ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
	var history []domain.OHLC
	for from.Before(to) {
		result, err := h.client.GetOHLC(ctx, rest.GetOHLCParams{
			Symbol:     symbol,
			MarketType: lightspeed.MarketTypeStock,
			Resolution: resolution,
			From:       from,
			To:         to,
		})
		if err != nil {
			return nil, err
		}

		for _, period := range result.OHLC {
			o, err := toOHLC(period)
			if err != nil {
				return nil, err
			}
			if !o.OpenTime.Before(from) && o.OpenTime.Before(to) {
				history = append(history, o)
			}
		}

		next := time.Unix(result.NextTime, 0).UTC()
		if result.NextTime == 0 || !next.After(from) {
			break
		}
		from = next
	}
	return history, nil
}

func toOHLC(o lightspeed.OHLC) (domain.OHLC, error) {
	length := o.Resolution.Duration()
	if length <= time.Hour && !o.OpenTime().Equal(o.OpenTime().Truncate(length)) {
		return domain.OHLC{}, fmt.Errorf("DNSE OHLC opening at %s is not at the start of a %s period",
			o.OpenTime().Format(time.RFC3339), o.Resolution)
	}
	return domain.OHLC{
		Symbol:     o.Symbol,
		Resolution: string(o.Resolution),
		OpenTime:   o.OpenTime(),
		CloseTime:  o.CloseTime(),
		Open:       o.Open,
		High:       o.High,
		Low:        o.Low,
		Close:      o.Close,
		Volume:     int64(o.Volume),
	}, nil
}
