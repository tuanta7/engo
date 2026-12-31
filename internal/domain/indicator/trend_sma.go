package indicator

import "github.com/tuanta7/engo/internal/domain"

var smaSpec = Spec{
	Type:        "sma",
	Label:       "SMA",
	Description: "Simple moving average of the close",
	Params: []Param{
		periodParam("period", 20),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return &sma{
			newWindow(int(p["period"])),
		}
	},
}

type sma struct{ closes *window }

func (i *sma) Update(o domain.OHLC) []float64 {
	i.closes.push(o.Close)
	if !i.closes.full() {
		return nil
	}
	return []float64{i.closes.mean()}
}
