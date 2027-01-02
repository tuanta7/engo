package indicator

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
)

func closes(prices ...float64) []domain.OHLC {
	ohlc := make([]domain.OHLC, len(prices))
	for i, p := range prices {
		ohlc[i] = domain.OHLC{Open: p, High: p + 1, Low: p - 1, Close: p}
	}
	return ohlc
}

// lastValues returns the final values and how many updates it took to be ready.
func lastValues(t *testing.T, indicatorType string, params map[string]float64, ohlc []domain.OHLC) (values []float64, readyAt int) {
	t.Helper()
	spec, ok := FindSpec(indicatorType)
	require.True(t, ok)
	i, err := spec.New(params)
	require.NoError(t, err)
	for n, o := range ohlc {
		values = i.Update(o)
		if values != nil && readyAt == 0 {
			readyAt = n + 1
		}
	}
	return values, readyAt
}

func TestIndicatorValues(t *testing.T) {
	// Published 14-period RSI example (StockCharts), which gives 70.53 then 66.32.
	rsiCloses := closes(44.34, 44.09, 44.15, 43.61, 44.33, 44.83, 45.10, 45.42, 45.84, 46.08, 45.89, 46.03, 45.61, 46.28, 46.28, 46.00)

	for name, tc := range map[string]struct {
		indicatorType string
		params        map[string]float64
		ohlc          []domain.OHLC
		want          []float64
		readyAt       int
		tolerance     float64
	}{
		"sma":       {"sma", map[string]float64{"period": 3}, closes(1, 2, 3, 4, 8), []float64{5}, 3, 1e-9},
		"ema":       {"ema", map[string]float64{"period": 3}, closes(1, 2, 3, 6), []float64{4}, 3, 1e-9},
		"rsi":       {"rsi", nil, rsiCloses, []float64{66.32}, 15, 0.2},
		"rsi flat":  {"rsi", map[string]float64{"period": 2}, closes(5, 5, 5), []float64{50}, 3, 1e-9},
		"macd":      {"macd", map[string]float64{"fast": 1, "slow": 2, "signal": 1}, closes(1, 2, 5), []float64{7.0 / 6, 7.0 / 6, 0}, 2, 1e-9},
		"bollinger": {"bollinger", map[string]float64{"period": 2, "deviation": 2}, closes(1, 3), []float64{4, 2, 0}, 2, 1e-9},
		"atr":       {"atr", map[string]float64{"period": 2}, closes(10, 10, 15), []float64{4}, 2, 1e-9},
		"highest":   {"highest", map[string]float64{"period": 2}, closes(5, 7, 100), []float64{8}, 3, 1e-9},
		"lowest":    {"lowest", map[string]float64{"period": 2}, closes(5, 7, 1), []float64{4}, 3, 1e-9},
	} {
		t.Run(name, func(t *testing.T) {
			values, readyAt := lastValues(t, tc.indicatorType, tc.params, tc.ohlc)
			require.InDeltaSlice(t, tc.want, values, tc.tolerance)
			require.Equal(t, tc.readyAt, readyAt)
		})
	}
}

func TestEverySpecBuildsWithDefaults(t *testing.T) {
	for _, spec := range Specs {
		values, _ := lastValues(t, spec.Type, nil, closes(make([]float64, 100)...))
		require.Len(t, values, len(spec.Outputs), spec.Type)
	}
}

func TestInvalidParams(t *testing.T) {
	spec, _ := FindSpec("sma")
	for name, params := range map[string]map[string]float64{
		"unknown":  {"length": 3},
		"zero":     {"period": 0},
		"too long": {"period": maxPeriod + 1},
		"fraction": {"period": 2.5},
	} {
		_, err := spec.New(params)
		require.Error(t, err, name)
	}
}
