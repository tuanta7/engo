package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/usecase/ohlc"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
	"github.com/tuanta7/engo/pkg/lightspeed/realtime/marketdata"
	"github.com/urfave/cli/v3"
)

const (
	defaultEncoding realtime.Encoding = "json"
)

type Collector struct {
	ws     *realtime.Client
	ohlcUC *ohlc.UseCase
}

func NewCollector(ohlcUC *ohlc.UseCase, ws *realtime.Client) *Collector {
	return &Collector{
		ws:     ws,
		ohlcUC: ohlcUC,
	}
}

func (h *Collector) CollectOHLC(ctx context.Context, cmd *cli.Command) error {
	symbols := cmd.StringSlice("symbols")
	if len(symbols) == 0 {
		return errors.New("at least one symbol must be provided")
	}

	interval := cmd.String("interval")
	if interval == "" || !lightspeed.Resolution(interval).Valid() {
		return errors.New("invalid interval, must be one of: 1, 3, 5, 15, 30, 1H, 1D, 1W")
	}

	if err := marketdata.RegisterOHLCClosedHandler(h.ws, h.saveOHLC); err != nil {
		return fmt.Errorf("failed to register handler for OHLC closed: %w", err)
	}

	channelName := marketdata.OHLCClosedChannel(interval, defaultEncoding)
	channels := []realtime.Channel{
		{Name: channelName, Symbols: symbols},
	}

	if err := h.ws.Subscribe(ctx, channels); err != nil {
		return fmt.Errorf("failed to subscribe to %s: %w", channelName, err)
	}

	return nil
}

func (h *Collector) saveOHLC(ctx context.Context, m marketdata.OHLCClosedMessage) error {
	openTime := time.Unix(m.Time, 0).UTC()
	candle := domain.OHLC{
		Symbol:     m.Symbol,
		Resolution: string(m.Resolution),
		OpenTime:   openTime,
		CloseTime:  openTime.Add(m.Resolution.Duration()),
		Open:       m.Open,
		High:       m.High,
		Low:        m.Low,
		Close:      m.Close,
		Volume:     m.Volume,
		CreatedAt:  time.Now().Unix(),
	}
	return h.ohlcUC.SaveOHLC(ctx, candle)
}
