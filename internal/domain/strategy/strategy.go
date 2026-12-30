package strategy

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/indicator"
)

const (
	maxNameLength     = 100
	maxIndicators     = 20
	maxConditions     = 100
	maxConditionDepth = 5
)

var indicatorName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,29}$`)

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

// Strategy evaluates a definition. It keeps state between updates, so one
// Strategy serves one run.
type Strategy struct {
	risk        Risk
	indicators  []namedIndicator
	entry, exit rule

	current, previous values
}

// values holds every operand reference. A value that is not available yet is
// NaN, which makes every comparison false.
type values map[string]float64

type rule func(current, previous values) bool

type namedIndicator struct {
	outputs   []string // references, such as "macd.signal"
	alias     string   // the bare name, which means the first output
	indicator indicator.Indicator
}

// New validates definition and reports every problem as a ValidationError.
func New(definition Definition) (*Strategy, error) {
	c := &compiler{references: make(map[string]struct{})}
	for name := range priceFields {
		c.references[name] = struct{}{}
	}

	if name := strings.TrimSpace(definition.Name); name == "" || len(name) > maxNameLength {
		c.errors.add("name", "must have 1 to %d characters", maxNameLength)
	}
	s := &Strategy{risk: definition.Risk, indicators: c.indicators(definition.Indicators)}
	if definition.Entry == nil {
		c.errors.add("entry", "is required")
	} else {
		s.entry = c.condition("entry", *definition.Entry, 1)
	}
	if definition.Exit != nil {
		s.exit = c.condition("exit", *definition.Exit, 1)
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
			s.current[i.outputs[output]] = value
			if output == 0 {
				s.current[i.alias] = value
			}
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
		v[i.alias] = math.NaN()
		for _, output := range i.outputs {
			v[output] = math.NaN()
		}
	}
	return v
}

type compiler struct {
	references map[string]struct{}
	conditions int
	errors     ValidationError
}

func (c *compiler) indicators(definitions map[string]IndicatorDefinition) []namedIndicator {
	if len(definitions) > maxIndicators {
		c.errors.add("indicators", "must not have more than %d entries", maxIndicators)
		return nil
	}
	var indicators []namedIndicator
	for _, name := range slices.Sorted(maps.Keys(definitions)) {
		definition, path := definitions[name], "indicators."+name
		if _, reserved := priceFields[name]; reserved || !indicatorName.MatchString(name) {
			c.errors.add(path, "the name must be a letter followed by letters, digits or _, and not a price field")
			continue
		}
		c.references[name] = struct{}{} // also when invalid, to avoid follow-up errors
		spec, ok := indicator.FindSpec(definition.Type)
		if !ok {
			c.errors.add(path+".type", "unknown indicator type %q", definition.Type)
			continue
		}
		named := namedIndicator{alias: name}
		for _, output := range spec.Outputs {
			reference := name + "." + output
			named.outputs = append(named.outputs, reference)
			c.references[reference] = struct{}{}
		}
		built, err := spec.New(definition.Params)
		if err != nil {
			c.errors.add(path+".params", "%v", err)
			continue
		}
		named.indicator = built
		indicators = append(indicators, named)
	}
	return indicators
}

func (c *compiler) condition(path string, condition Condition, depth int) rule {
	c.conditions++
	if c.conditions > maxConditions {
		if c.conditions == maxConditions+1 {
			c.errors.add(path, "the strategy has more than %d conditions", maxConditions)
		}
		return nil
	}

	isComparison := condition.Left != nil || condition.Right != nil || condition.Operator != ""
	kinds := 0
	for _, present := range []bool{condition.All != nil, condition.Any != nil, isComparison} {
		if present {
			kinds++
		}
	}
	if kinds != 1 {
		c.errors.add(path, `must be exactly one of "all", "any" or a comparison`)
		return nil
	}

	switch {
	case condition.All != nil:
		return all(c.group(path+".all", condition.All, depth))
	case condition.Any != nil:
		return anyOf(c.group(path+".any", condition.Any, depth))
	default:
		return c.comparison(path, condition)
	}
}

func (c *compiler) group(path string, conditions []Condition, depth int) []rule {
	if len(conditions) == 0 {
		c.errors.add(path, "must not be empty")
		return nil
	}
	if depth >= maxConditionDepth {
		c.errors.add(path, "must not be nested deeper than %d levels", maxConditionDepth)
		return nil
	}
	rules := make([]rule, len(conditions))
	for i, condition := range conditions {
		rules[i] = c.condition(fmt.Sprintf("%s[%d]", path, i), condition, depth+1)
	}
	return rules
}

func (c *compiler) comparison(path string, condition Condition) rule {
	left := c.operand(path+".left", condition.Left)
	right := c.operand(path+".right", condition.Right)
	switch condition.Operator {
	case GreaterThan:
		return func(now, _ values) bool { return left(now) > right(now) }
	case GreaterOrEqual:
		return func(now, _ values) bool { return left(now) >= right(now) }
	case LessThan:
		return func(now, _ values) bool { return left(now) < right(now) }
	case LessOrEqual:
		return func(now, _ values) bool { return left(now) <= right(now) }
	case CrossesAbove:
		return func(now, before values) bool { return left(before) <= right(before) && left(now) > right(now) }
	case CrossesBelow:
		return func(now, before values) bool { return left(before) >= right(before) && left(now) < right(now) }
	default:
		c.errors.add(path+".op", "unknown operator %q", condition.Operator)
		return nil
	}
}

func (c *compiler) operand(path string, operand *Operand) func(values) float64 {
	if operand == nil {
		c.errors.add(path, "is required")
		return nil
	}
	if operand.Reference == "" {
		number := operand.Number
		return func(values) float64 { return number }
	}
	reference := operand.Reference
	if _, ok := c.references[reference]; !ok {
		c.errors.add(path, "unknown indicator or price field %q", reference)
	}
	return func(v values) float64 { return v[reference] }
}

func all(rules []rule) rule {
	return func(now, before values) bool {
		return !slices.ContainsFunc(rules, func(r rule) bool { return !r(now, before) })
	}
}

func anyOf(rules []rule) rule {
	return func(now, before values) bool {
		return slices.ContainsFunc(rules, func(r rule) bool { return r(now, before) })
	}
}
