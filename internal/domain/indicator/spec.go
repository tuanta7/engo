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
	Outputs     []string `json:"outputs"`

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
	return Param{
		Name:    name,
		Default: defaultValue,
		Min:     1,
		Max:     maxPeriod,
		Integer: true,
	}
}

// Specs lists every indicator type.
var Specs = []Spec{
	smaSpec,
	emaSpec,
	rsiSpec,
	macdSpec,
	bollingerSpec,
	atrSpec,
	highestSpec,
	lowestSpec,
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
	paramsMap := make(map[string]float64, len(s.Params))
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
		paramsMap[p.Name] = value
	}
	return s.build(paramsMap), nil
}
