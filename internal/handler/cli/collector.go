package cli

import (
	"context"
	"errors"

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

	return h.ws.Subscribe(ctx,
		marketdata.OHLCClosedChannel(interval, defaultEncoding),
		symbols,
		h.ohlcUC.CollectOHLC,
	)
}
