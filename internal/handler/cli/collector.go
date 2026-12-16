package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/usecase/ohlc"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/websocket"
	"github.com/urfave/cli/v3"
)

type Collector struct {
	ws     *websocket.Client
	ohlcUC *ohlc.UseCase
}

func NewCollector(ohlcUC *ohlc.UseCase, ws *websocket.Client) *Collector {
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

	resolution, err := lightspeed.ParseResolution(cmd.String("interval"))
	if err != nil {
		return err
	}

	if err := h.ws.SubscribeOHLCClosed(ctx, symbols, resolution, h.saveOHLC); err != nil {
		return fmt.Errorf("failed to subscribe to closed OHLC: %w", err)
	}

	return nil
}

func (h *Collector) saveOHLC(ctx context.Context, m lightspeed.OHLC) error {
	if m.Symbol == "" || m.Time <= 0 || !m.Resolution.Valid() {
		return fmt.Errorf("invalid OHLC message: %+v", m)
	}

	candle := domain.OHLC{
		Symbol:     m.Symbol,
		Resolution: string(m.Resolution),
		OpenTime:   m.OpenTime(),
		CloseTime:  m.CloseTime(),
		Open:       m.Open,
		High:       m.High,
		Low:        m.Low,
		Close:      m.Close,
		Volume:     int64(m.Volume),
		CreatedAt:  time.Now().Unix(),
	}
	return h.ohlcUC.Save(ctx, candle)
}
