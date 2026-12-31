package strategy

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
)

func parse(t *testing.T, definition string) Definition {
	t.Helper()
	var d Definition
	require.NoError(t, json.Unmarshal([]byte(definition), &d))
	return d
}

func entries(t *testing.T, entry string, closes ...float64) []bool {
	t.Helper()
	s, err := New(parse(t, `{"name":"test","indicators":{"avg":{"type":"sma","params":{"period":2}}},"risk":{"stopLossPct":5},"entry":`+entry+`}`))
	require.NoError(t, err)
	signals := make([]bool, len(closes))
	for i, c := range closes {
		signals[i] = s.Update(domain.OHLC{Close: c}).Enter
	}
	return signals
}

func TestConditions(t *testing.T) {
	for name, tc := range map[string]struct {
		entry string
		want  []bool
	}{
		"compares with a number":          {`{"left":"close","op":"gte","right":3}`, []bool{false, false, true, true, false}},
		"is false until indicator ready":  {`{"left":"avg.value","op":"gt","right":0}`, []bool{false, true, true, true, true}},
		"crosses above only at the cross": {`{"left":"close","op":"crosses_above","right":2.5}`, []bool{false, false, true, false, false}},
		"crosses below only at the cross": {`{"left":"close","op":"crosses_below","right":2.5}`, []bool{false, false, false, false, true}},
		"all":                             {`{"all":[{"left":"close","op":"gt","right":1},{"left":"close","op":"lt","right":3}]}`, []bool{false, true, false, false, false}},
		"any":                             {`{"any":[{"left":"close","op":"gt","right":3},{"left":2,"op":"gt","right":"close"}]}`, []bool{true, false, false, true, true}},
		"output reference":                {`{"left":"avg.value","op":"gt","right":3}`, []bool{false, false, false, true, false}},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, entries(t, tc.entry, 1, 2, 3, 4, 1))
		})
	}
}

func TestValidationNamesThePath(t *testing.T) {
	_, err := New(parse(t, `{
		"name": "",
		"indicators": {
			"close": {"type": "sma"},
			"fast": {"type": "smma"},
			"slow": {"type": "sma", "params": {"period": 0}}
		},
		"entry": {"all": [
			{"left": "close", "op": "gt", "right": "slow.value"},
			{"left": "rsl", "op": "above", "right": 1},
			{"any": []},
			{"left": "close", "op": "gt"}
		]}
	}`))

	var invalid ValidationError
	require.ErrorAs(t, err, &invalid)
	var paths []string
	for _, field := range invalid {
		paths = append(paths, field.Path)
	}
	require.ElementsMatch(t, []string{
		"name", "indicators.close", "indicators.fast.type", "indicators.slow.params",
		"entry.all[1].left", "entry.all[1].op", "entry.all[2].any", "entry.all[3].right", "exit",
	}, paths)
}

func TestIndicatorReferenceNeedsAnOutput(t *testing.T) {
	_, err := New(parse(t, `{"name":"bare","indicators":{"avg":{"type":"sma"}},"risk":{"stopLossPct":5},"entry":{"left":"avg","op":"gt","right":0}}`))
	require.ErrorContains(t, err, `entry.left: unknown value "avg"`)
}

func TestNestingIsLimited(t *testing.T) {
	condition := `{"left":"close","op":"gt","right":1}`
	for range maxConditionDepth {
		condition = `{"all":[` + condition + `]}`
	}
	_, err := New(parse(t, `{"name":"deep","risk":{"stopLossPct":5},"entry":`+condition+`}`))
	require.ErrorContains(t, err, "nested deeper")
}

func TestDefinitionSurvivesJSON(t *testing.T) {
	definition := parse(t, `{"name":"a","entry":{"left":"macd.line","op":"gt","right":0}}`)
	encoded, err := json.Marshal(definition)
	require.NoError(t, err)
	require.Equal(t, definition, parse(t, string(encoded)))
}
