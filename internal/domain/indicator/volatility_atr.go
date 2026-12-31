package indicator

import (
	"math"

	"github.com/tuanta7/engo/internal/domain"
)

var atrSpec = Spec{
	Type:        "atr",
	Label:       "ATR",
	Description: "Average true range, in price units",
	Params: []Param{
		periodParam("period", 14),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return &atr{
			average: newWilder(int(p["period"])),
		}
	},
}

type atr struct {
	average       *smoothed
	previousClose float64
	started       bool
}

func (i *atr) Update(o domain.OHLC) []float64 {
	trueRange := o.High - o.Low
	if i.started {
		trueRange = max(trueRange, math.Abs(o.High-i.previousClose), math.Abs(o.Low-i.previousClose))
	}
	i.started, i.previousClose = true, o.Close
	if value, ready := i.average.update(trueRange); ready {
		return []float64{value}
	}
	return nil
}
