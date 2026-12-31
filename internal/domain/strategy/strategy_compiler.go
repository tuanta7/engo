package strategy

import (
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/tuanta7/engo/internal/domain/indicator"
)

const (
	maxNameLength     = 100
	maxIndicators     = 20
	maxConditions     = 100
	maxConditionDepth = 5
)

var indicatorName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,29}$`)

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
		spec, ok := indicator.FindSpec(definition.Type)
		if !ok {
			c.errors.add(path+".type", "unknown indicator type %q", definition.Type)
			continue
		}
		var named namedIndicator
		for _, output := range spec.Outputs {
			reference := name + "." + output
			named.references = append(named.references, reference)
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

func (c *compiler) rule(path string, condition Condition, depth int) rule {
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
		return all(c.rules(path+".all", condition.All, depth))
	case condition.Any != nil:
		return anyOf(c.rules(path+".any", condition.Any, depth))
	default:
		return c.comparison(path, condition)
	}
}

func (c *compiler) rules(path string, conditions []Condition, depth int) []rule {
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
		rules[i] = c.rule(fmt.Sprintf("%s[%d]", path, i), condition, depth+1)
	}
	return rules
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
		number := operand.Value
		return func(values) float64 { return number }
	}
	reference := operand.Reference
	if _, ok := c.references[reference]; !ok {
		c.errors.add(path, "unknown value %q, must be a price field or an indicator output such as \"sma.value\"", reference)
	}
	return func(v values) float64 { return v[reference] }
}
