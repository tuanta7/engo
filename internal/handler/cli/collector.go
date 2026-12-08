package cli

import (
	"context"
	"encoding/json"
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

	channelName := marketdata.OHLCClosedChannel(interval, defaultEncoding)
	if err := h.ws.RegisterHandler(realtime.ChannelTypeOHLCClosed, h.saveOHLC); err != nil {
		return fmt.Errorf("failed to register handler for %s: %w", channelName, err)
	}
	err := h.ws.Subscribe(ctx, []realtime.Channel{{Name: channelName, Symbols: symbols}})
	if err != nil {
		return fmt.Errorf("failed to subscribe to %s: %w", channelName, err)
	}
	return nil
}

func (h *Collector) saveOHLC(ctx context.Context, message []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(message, &fields); err != nil {
		return fmt.Errorf("decode OHLC message: %w", err)
	}
	if _, ok := fields["symbol"]; !ok {
		// The stream can include subscription status messages alongside candle data.
		return nil
	}

	var candle lightspeed.OHLC
	if err := json.Unmarshal(message, &candle); err != nil {
		return fmt.Errorf("decode OHLC message: %w", err)
	}
	if candle.Symbol == "" {
		return fmt.Errorf("decode OHLC message: missing symbol")
	}
	if !candle.Resolution.Valid() {
		return fmt.Errorf("decode OHLC message: invalid resolution %q", candle.Resolution)
	}
	if candle.Time <= 0 {
		return fmt.Errorf("decode OHLC message: invalid candle time %d", candle.Time)
	}

	openTime := time.Unix(candle.Time, 0).UTC()
	domainCandle := domain.OHLC{
		Symbol:     candle.Symbol,
		Resolution: string(candle.Resolution),
		OpenTime:   openTime,
		CloseTime:  openTime.Add(candle.Resolution.Duration()),
		Open:       candle.Open,
		High:       candle.High,
		Low:        candle.Low,
		Close:      candle.Close,
		Volume:     candle.Volume,
		CreatedAt:  time.Now().Unix(),
	}
	return h.ohlcUC.SaveOHLC(ctx, domainCandle)
}
