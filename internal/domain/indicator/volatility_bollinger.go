package indicator

import (
	"math"

	"github.com/tuanta7/engo/internal/domain"
)

var bollingerSpec = Spec{
	Type:        "bollinger",
	Label:       "Bollinger Bands",
	Description: "Moving average with bands of standard deviations",
	Params: []Param{
		periodParam("period", 20),
		{
			Name:    "deviation",
			Default: 2,
			Min:     0.1,
			Max:     10,
		},
	},
	Outputs: []string{"upper", "middle", "lower"},
	build: func(p map[string]float64) Indicator {
		return &bollinger{
			closes:    newWindow(int(p["period"])),
			deviation: p["deviation"],
		}
	},
}

type bollinger struct {
	closes    *window
	deviation float64
}

func (i *bollinger) Update(o domain.OHLC) []float64 {
	i.closes.push(o.Close)
	if !i.closes.full() {
		return nil
	}
	middle := i.closes.mean()
	squares := 0.0
	for _, v := range i.closes.values {
		squares += (v - middle) * (v - middle)
	}
	width := i.deviation * math.Sqrt(squares/float64(i.closes.size))
	return []float64{middle + width, middle, middle - width}
}
