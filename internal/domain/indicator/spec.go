package indicator

import (
	"fmt"
	"math"
	"slices"
)

const maxPeriod = 500

// Spec describes one indicator type. The API serves it, so that a form can be
// built without knowing the indicators.
type Spec struct {
	Type        string   `json:"type"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Params      []Param  `json:"params"`
	Outputs     []string `json:"outputs"` // the first one is the default

	build func(params map[string]float64) Indicator
}

type Param struct {
	Name    string  `json:"name"`
	Default float64 `json:"default"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Integer bool    `json:"integer"`
}

func periodParam(name string, defaultValue float64) Param {
	return Param{Name: name, Default: defaultValue, Min: 1, Max: maxPeriod, Integer: true}
}

// Specs lists every indicator type.
var Specs = []Spec{
	{
		Type: "sma", Label: "SMA", Description: "Simple moving average of the close",
		Params: []Param{periodParam("period", 20)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator { return &sma{newWindow(int(p["period"]))} },
	},
	{
		Type: "ema", Label: "EMA", Description: "Exponential moving average of the close",
		Params: []Param{periodParam("period", 20)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator { return &ema{newExponential(int(p["period"]))} },
	},
	{
		Type: "rsi", Label: "RSI", Description: "Relative strength index, 0 to 100",
		Params: []Param{periodParam("period", 14)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator {
			return &rsi{gains: newWilder(int(p["period"])), losses: newWilder(int(p["period"]))}
		},
	},
	{
		Type: "macd", Label: "MACD", Description: "Fast EMA minus slow EMA, with a signal line",
		Params:  []Param{periodParam("fast", 12), periodParam("slow", 26), periodParam("signal", 9)},
		Outputs: []string{"line", "signal", "histogram"},
		build: func(p map[string]float64) Indicator {
			return &macd{newExponential(int(p["fast"])), newExponential(int(p["slow"])), newExponential(int(p["signal"]))}
		},
	},
	{
		Type: "bollinger", Label: "Bollinger Bands", Description: "Moving average with bands of standard deviations",
		Params:  []Param{periodParam("period", 20), {Name: "deviation", Default: 2, Min: 0.1, Max: 10}},
		Outputs: []string{"upper", "middle", "lower"},
		build: func(p map[string]float64) Indicator {
			return &bollinger{closes: newWindow(int(p["period"])), deviation: p["deviation"]}
		},
	},
	{
		Type: "atr", Label: "ATR", Description: "Average true range, in price units",
		Params: []Param{periodParam("period", 14)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator { return &atr{average: newWilder(int(p["period"]))} },
	},
	{
		Type: "highest", Label: "Highest high", Description: "Highest high of the periods before the current one",
		Params: []Param{periodParam("period", 20)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator { return newHighest(int(p["period"])) },
	},
	{
		Type: "lowest", Label: "Lowest low", Description: "Lowest low of the periods before the current one",
		Params: []Param{periodParam("period", 20)}, Outputs: []string{"value"},
		build: func(p map[string]float64) Indicator { return newLowest(int(p["period"])) },
	},
}

func FindSpec(indicatorType string) (Spec, bool) {
	i := slices.IndexFunc(Specs, func(s Spec) bool { return s.Type == indicatorType })
	if i < 0 {
		return Spec{}, false
	}
	return Specs[i], true
}

// New builds the indicator. Missing params take their default.
func (s Spec) New(params map[string]float64) (Indicator, error) {
	for name := range params {
		if !slices.ContainsFunc(s.Params, func(p Param) bool { return p.Name == name }) {
			return nil, fmt.Errorf("unknown parameter %q", name)
		}
	}
	complete := make(map[string]float64, len(s.Params))
	for _, p := range s.Params {
		value, ok := params[p.Name]
		if !ok {
			value = p.Default
		}
		if value < p.Min || value > p.Max || p.Integer && value != math.Trunc(value) {
			kind := "a number"
			if p.Integer {
				kind = "a whole number"
			}
			return nil, fmt.Errorf("%s must be %s from %v to %v", p.Name, kind, p.Min, p.Max)
		}
		complete[p.Name] = value
	}
	return s.build(complete), nil
}
