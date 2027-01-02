package indicator

import "github.com/tuanta7/engo/internal/domain"

var emaSpec = Spec{
	Type:        "ema",
	Label:       "EMA",
	Description: "Exponential moving average of the close",
	Params: []Param{
		periodParam("period", 20),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return &ema{
			newExponential(int(p["period"])),
		}
	},
}

type ema struct{ average *smoothed }

func (i *ema) Update(o domain.OHLC) []float64 {
	if value, ready := i.average.update(o.Close); ready {
		return []float64{value}
	}
	return nil
}
