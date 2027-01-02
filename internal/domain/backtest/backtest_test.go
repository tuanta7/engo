package backtest

import (
	"encoding/json"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/strategy"
)

var firstDay = time.Date(2026, 3, 2, 2, 0, 0, 0, time.UTC) // Monday, 09:00 in Vietnam

func newStrategy(t *testing.T, rules string) *strategy.Strategy {
	t.Helper()
	var definition strategy.Definition
	require.NoError(t, json.Unmarshal([]byte(`{"name":"test",`+rules+`}`), &definition))
	s, err := strategy.New(definition)
	require.NoError(t, err)
	return s
}

// daily returns one OHLC per day from {open, high, low, close}.
func daily(prices ...[4]float64) []domain.OHLC {
	ohlc := make([]domain.OHLC, len(prices))
	for i, p := range prices {
		ohlc[i] = domain.OHLC{OpenTime: firstDay.AddDate(0, 0, i), Open: p[0], High: p[1], Low: p[2], Close: p[3]}
	}
	return ohlc
}

func flat(price float64) [4]float64 { return [4]float64{price, price, price, price} }

const enterAt10 = `"entry":{"left":"close","op":"lte","right":10}`

func TestTradesAtNextOpenWithCosts(t *testing.T) {
	s := newStrategy(t, enterAt10+`,"exit":{"left":"close","op":"gte","right":12}`)
	ohlc := daily(flat(10), flat(10), flat(11), flat(11), flat(12), flat(13))

	result := Run(ohlc, s, 10_000_000, Costs{FeePct: 0.15, SellTaxPct: 0.1})

	// 900 shares: 1000 at 10,000 VND would not leave money for the fee.
	require.Equal(t, []Position{{
		EntryTime: ohlc[1].OpenTime, EntryPrice: 10_000,
		ExitTime: ohlc[5].OpenTime, ExitPrice: 13_000, ExitReason: ExitSignal,
		Quantity: 900,
		Fees:     13_500 + 17_550,
		Tax:      11_700,
		Profit:   11_700_000 - 17_550 - 11_700 - 9_013_500,
		ReturnPct: 100 * float64(11_700_000-17_550-11_700-9_013_500) /
			9_013_500,
	}}, result.Positions)
	require.Equal(t, int64(10_000_000+11_700_000-17_550-11_700-9_013_500), result.Metrics.FinalEquity)
	require.Equal(t, 1, result.Metrics.ClosedPositions)
	require.Len(t, result.Equity, 6)
}

func TestSlippageWorsensBothSides(t *testing.T) {
	s := newStrategy(t, enterAt10+`,"exit":{"left":"close","op":"gte","right":20}`)
	ohlc := daily(flat(10), flat(10), flat(20), flat(20), flat(20))

	position := Run(ohlc, s, 10_000_000, Costs{SlippagePct: 1}).Positions[0]

	require.Equal(t, int64(10_100), position.EntryPrice)
	require.Equal(t, int64(19_800), position.ExitPrice)
}

func TestDailySaleWaitsForSettlement(t *testing.T) {
	s := newStrategy(t, enterAt10+`,"exit":{"left":"close","op":"gte","right":11}`)
	ohlc := daily(flat(10), flat(10), flat(11), flat(12), flat(13), flat(14))

	position := Run(ohlc, s, 10_000_000, Costs{}).Positions[0]

	require.Equal(t, ohlc[1].OpenTime, position.EntryTime)
	require.Equal(t, ohlc[4].OpenTime, position.ExitTime, "shares arrive on T+2 after the open")
}

func TestIntradaySaleIsPossibleFromT2Afternoon(t *testing.T) {
	s := newStrategy(t, enterAt10+`,"exit":{"left":"close","op":"gte","right":11}`)
	var ohlc []domain.OHLC
	for day := range 4 {
		for _, hour := range []int{2, 3, 4, 6, 7} { // 9:00 to 14:00 in Vietnam
			price := 11.0
			if len(ohlc) < 2 {
				price = 10
			}
			openTime := time.Date(2026, 3, 2+day, hour, 0, 0, 0, time.UTC)
			ohlc = append(ohlc, domain.OHLC{OpenTime: openTime, Open: price, High: price, Low: price, Close: price})
		}
	}

	position := Run(ohlc, s, 10_000_000, Costs{}).Positions[0]

	require.Equal(t, time.Date(2026, 3, 4, 13, 0, 0, 0, domain.MarketLocation).UTC(), position.ExitTime)
}

func TestRiskLimits(t *testing.T) {
	for name, tc := range map[string]struct {
		last       [4]float64
		wantPrice  int64
		wantReason ExitReason
	}{
		"stop inside the period":     {[4]float64{10, 10, 8, 9}, 9_000, ExitStopLoss},
		"gap below the stop":         {[4]float64{8, 8, 7, 7}, 8_000, ExitStopLoss},
		"target inside the period":   {[4]float64{10, 13, 10, 11}, 12_000, ExitTakeProfit},
		"gap above the target":       {[4]float64{13, 14, 13, 14}, 13_000, ExitTakeProfit},
		"stop wins when both happen": {[4]float64{10, 13, 8, 11}, 9_000, ExitStopLoss},
		"neither":                    {[4]float64{10, 11, 9.5, 11}, 11_000, StillOpen},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStrategy(t, enterAt10+`,"risk":{"stopLossPct":10,"takeProfitPct":20}`)
			position := Run(daily(flat(10), flat(10), flat(10), flat(10), tc.last), s, 10_000_000, Costs{}).Positions[0]
			require.Equal(t, tc.wantReason, position.ExitReason)
			require.Equal(t, tc.wantPrice, position.ExitPrice)
		})
	}
}

func TestStopWaitsForSettlement(t *testing.T) {
	s := newStrategy(t, enterAt10+`,"risk":{"stopLossPct":10}`)
	ohlc := daily(flat(10), flat(10), flat(8), flat(7), flat(6), flat(6))

	position := Run(ohlc, s, 10_000_000, Costs{}).Positions[0]

	require.Equal(t, ohlc[4].OpenTime, position.ExitTime)
	require.Equal(t, int64(6_000), position.ExitPrice)
}

func TestTooLittleCashForOneLot(t *testing.T) {
	result := Run(daily(flat(10), flat(10)), newStrategy(t, enterAt10+`,"risk":{"stopLossPct":10}`), 999_999, Costs{})
	require.Empty(t, result.Positions)
	require.Equal(t, int64(999_999), result.Metrics.FinalEquity)
}

func TestFutureDataNeverChangesThePast(t *testing.T) {
	const rules = `"indicators":{"fast":{"type":"ema","params":{"period":3}},"slow":{"type":"sma","params":{"period":8}}},
		"entry":{"left":"fast.value","op":"crosses_above","right":"slow.value"},"exit":{"left":"fast.value","op":"crosses_below","right":"slow.value"}`
	random := rand.New(rand.NewPCG(3, 4))
	prices := make([][4]float64, 300)
	for i := range prices {
		open := 15 + 10*random.Float64()
		prices[i] = [4]float64{open, open + 1, open - 1, open + random.Float64() - 0.5}
	}
	full := Run(daily(prices...), newStrategy(t, rules), 100_000_000, Costs{FeePct: 0.15})
	require.Greater(t, len(full.Positions), 5)

	for _, length := range []int{50, 120, 299} {
		part := Run(daily(prices[:length]...), newStrategy(t, rules), 100_000_000, Costs{FeePct: 0.15})
		require.Equal(t, full.Equity[:length], part.Equity)
		for i, position := range part.Positions {
			if position.ExitReason != StillOpen {
				require.Equal(t, full.Positions[i], position)
			}
		}
	}
}

func TestMetrics(t *testing.T) {
	day := func(n int, equity int64) DailyEquity {
		return DailyEquity{Day: firstDay.AddDate(0, 0, n), Equity: equity, BuyAndHold: 150}
	}
	positions := []Position{{Profit: 60}, {Profit: -20}, {Profit: 10}, {Profit: 99, ExitReason: StillOpen}}

	m := newMetrics(100, []DailyEquity{day(0, 100), day(100, 200), day(200, 150), day(730, 400)}, positions, 1, 4)

	require.InDelta(t, 300, m.TotalReturnPct, 1e-9)
	require.InDelta(t, 50, m.BuyAndHoldReturnPct, 1e-9)
	require.InDelta(t, 25, m.MaxDrawdownPct, 1e-9)
	require.InDelta(t, 100, *m.CAGRPct, 1e-9)
	require.Equal(t, 3, m.ClosedPositions)
	require.InDelta(t, 200.0/3, *m.WinRatePct, 1e-9)
	require.InDelta(t, 3.5, *m.ProfitFactor, 1e-9)
	require.InDelta(t, 25, m.ExposurePct, 1e-9)

	short := newMetrics(100, []DailyEquity{day(0, 100)}, nil, 0, 1)
	require.Nil(t, short.CAGRPct)
	require.Nil(t, short.SharpeRatio)
	require.Nil(t, short.WinRatePct)
	require.Nil(t, short.ProfitFactor)
}
