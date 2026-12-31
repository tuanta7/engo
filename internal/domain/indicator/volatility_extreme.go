package indicator

import (
	"slices"

	"github.com/tuanta7/engo/internal/domain"
)

var highestSpec = Spec{
	Type:        "highest",
	Label:       "Highest high",
	Description: "Highest high of the periods before the current one",
	Params: []Param{
		periodParam("period", 20),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return newHighest(int(p["period"]))
	},
}

var lowestSpec = Spec{
	Type:        "lowest",
	Label:       "Lowest low",
	Description: "Lowest low of the periods before the current one",
	Params: []Param{
		periodParam("period", 20),
	},
	Outputs: []string{"value"},
	build: func(p map[string]float64) Indicator {
		return newLowest(int(p["period"]))
	},
}

// extreme covers the periods before the current one. Including the current one
// would make "close above the highest high" impossible.
type extreme struct {
	previous *window
	price    func(o domain.OHLC) float64
	pick     func([]float64) float64
}

func newHighest(period int) *extreme {
	return &extreme{
		previous: newWindow(period),
		price:    func(o domain.OHLC) float64 { return o.High },
		pick:     slices.Max[[]float64],
	}
}

func newLowest(period int) *extreme {
	return &extreme{
		previous: newWindow(period),
		price:    func(o domain.OHLC) float64 { return o.Low },
		pick:     slices.Min[[]float64],
	}
}

func (i *extreme) Update(o domain.OHLC) []float64 {
	var values []float64
	if i.previous.full() {
		values = []float64{i.pick(i.previous.values)}
	}
	i.previous.push(i.price(o))
	return values
}
