package indicator

import "github.com/tuanta7/engo/internal/domain"

var rsiSpec = Spec{
	Type:        "rsi",
	Label:       "RSI",
	Description: "Relative strength index, 0 to 100",
	Params: []Param{
		periodParam("period", 14),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return &rsi{
			gains:  newWilder(int(p["period"])),
			losses: newWilder(int(p["period"])),
		}
	},
}

type rsi struct {
	gains, losses *smoothed
	previousClose float64
	started       bool
}

func (i *rsi) Update(o domain.OHLC) []float64 {
	change := o.Close - i.previousClose
	i.previousClose = o.Close
	if !i.started {
		i.started = true
		return nil
	}

	gain, ready := i.gains.update(max(change, 0))
	loss, _ := i.losses.update(max(-change, 0))
	switch {
	case !ready:
		return nil
	case gain == 0 && loss == 0:
		return []float64{50}
	default:
		return []float64{100 * gain / (gain + loss)}
	}
}
