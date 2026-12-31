package strategy

import (
	"math"
	"strings"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/indicator"
)

// conditions can use the price itself, not only indicators.
var priceFields = map[string]func(o domain.OHLC) float64{
	"open":   func(o domain.OHLC) float64 { return o.Open },
	"high":   func(o domain.OHLC) float64 { return o.High },
	"low":    func(o domain.OHLC) float64 { return o.Low },
	"close":  func(o domain.OHLC) float64 { return o.Close },
	"volume": func(o domain.OHLC) float64 { return float64(o.Volume) },
}

type Signal struct {
	Enter bool
	Exit  bool
}

// values holds every operand reference. A value that is not available yet is
// NaN, which makes every comparison false.
type values map[string]float64

type rule func(current, previous values) bool

type namedIndicator struct {
	references []string // references, such as "macd.signal"
	indicator  indicator.Indicator
}

// Strategy evaluates a definition. It keeps state between updates, so one
// Strategy serves one run.
type Strategy struct {
	risk        Risk
	indicators  []namedIndicator
	entry, exit rule

	current, previous values
}

// New validates definition and reports every problem as a ValidationError.
func New(definition Definition) (*Strategy, error) {
	c := &compiler{
		references: make(map[string]struct{}),
	}
	for name := range priceFields {
		c.references[name] = struct{}{}
	}

	if name := strings.TrimSpace(definition.Name); name == "" || len(name) > maxNameLength {
		c.errors.add("name", "must have 1 to %d characters", maxNameLength)
	}
	s := &Strategy{
		risk:       definition.Risk,
		indicators: c.indicators(definition.Indicators),
	}

	if definition.Entry == nil {
		c.errors.add("entry", "is required")
	} else {
		s.entry = c.rule("entry", *definition.Entry, 1)
	}

	if definition.Exit != nil {
		s.exit = c.rule("exit", *definition.Exit, 1)
	} else {
		s.exit = func(_, _ values) bool { return false }
		if definition.Risk == (Risk{}) {
			c.errors.add("exit", "is required without a stop loss or take profit")
		}
	}

	if pct := definition.Risk.StopLossPct; pct < 0 || pct >= 100 {
		c.errors.add("risk.stopLossPct", "must be at least 0 and below 100")
	}
	if pct := definition.Risk.TakeProfitPct; pct < 0 || pct > 1000 {
		c.errors.add("risk.takeProfitPct", "must be from 0 to 1000")
	}

	if len(c.errors) > 0 {
		return nil, c.errors
	}

	s.current = s.unavailable()
	return s, nil
}

func (s *Strategy) Risk() Risk { return s.risk }

// Update adds the next closed OHLC and returns the signals at its close.
func (s *Strategy) Update(o domain.OHLC) Signal {
	s.previous, s.current = s.current, s.unavailable()
	for name, field := range priceFields {
		s.current[name] = field(o)
	}
	for _, i := range s.indicators {
		for output, value := range i.indicator.Update(o) {
			s.current[i.references[output]] = value
		}
	}
	return Signal{
		Enter: s.entry(s.current, s.previous),
		Exit:  s.exit(s.current, s.previous),
	}
}

func (s *Strategy) unavailable() values {
	v := make(values)
	for name := range priceFields {
		v[name] = math.NaN()
	}
	for _, i := range s.indicators {
		for _, output := range i.references {
			v[output] = math.NaN()
		}
	}
	return v
}
