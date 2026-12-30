// Package strategy turns user-written rules into entry and exit signals.
package strategy

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Definition is a strategy as the user writes it.
type Definition struct {
	Name       string                         `json:"name"`
	Indicators map[string]IndicatorDefinition `json:"indicators"`
	Entry      *Condition                     `json:"entry"`
	Exit       *Condition                     `json:"exit,omitempty"`
	Risk       Risk                           `json:"risk"`
}

type IndicatorDefinition struct {
	Type   string             `json:"type"`
	Params map[string]float64 `json:"params,omitempty"`
}

// Risk closes a position at a distance from its entry price. Zero disables a limit.
type Risk struct {
	StopLossPct   float64 `json:"stopLossPct,omitempty"`
	TakeProfitPct float64 `json:"takeProfitPct,omitempty"`
}

// Condition is either a group (All or Any) or one comparison.
type Condition struct {
	All []Condition `json:"all,omitempty"`
	Any []Condition `json:"any,omitempty"`

	Left     *Operand `json:"left,omitempty"`
	Operator Operator `json:"op,omitempty"`
	Right    *Operand `json:"right,omitempty"`
}

type Operator string

const (
	GreaterThan    Operator = "gt"
	GreaterOrEqual Operator = "gte"
	LessThan       Operator = "lt"
	LessOrEqual    Operator = "lte"
	CrossesAbove   Operator = "crosses_above"
	CrossesBelow   Operator = "crosses_below"
)

// Operand is a reference such as "close", "fast" or "macd.signal", or a number
// when Reference is empty.
type Operand struct {
	Reference string
	Number    float64
}

func (o Operand) MarshalJSON() ([]byte, error) {
	if o.Reference != "" {
		return json.Marshal(o.Reference)
	}
	return json.Marshal(o.Number)
}

func (o *Operand) UnmarshalJSON(data []byte) error {
	*o = Operand{}
	if json.Unmarshal(data, &o.Number) == nil {
		return nil
	}
	if json.Unmarshal(data, &o.Reference) == nil && o.Reference != "" {
		return nil
	}
	return errors.New("an operand must be a name or a number")
}

// FieldError points at the part of the definition that is wrong.
type FieldError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type ValidationError []FieldError

func (e ValidationError) Error() string {
	messages := make([]string, len(e))
	for i, field := range e {
		messages[i] = field.Path + ": " + field.Message
	}
	return strings.Join(messages, "; ")
}

func (e *ValidationError) add(path, format string, args ...any) {
	*e = append(*e, FieldError{Path: path, Message: fmt.Sprintf(format, args...)})
}
