package backtest

import (
	"math"
	"time"
)

const (
	tradingDaysPerYear = 250
	yearLength         = 365 * 24 * time.Hour
)

// Metrics summarizes a run. A nil value cannot be computed from the data.
type Metrics struct {
	FinalEquity         int64    `json:"finalEquity"`
	TotalReturnPct      float64  `json:"totalReturnPct"`
	BuyAndHoldReturnPct float64  `json:"buyAndHoldReturnPct"`
	CAGRPct             *float64 `json:"cagrPct"` // nil below one year
	MaxDrawdownPct      float64  `json:"maxDrawdownPct"`
	SharpeRatio         *float64 `json:"sharpeRatio"` // of daily returns, risk-free rate 0
	ClosedPositions     int      `json:"closedPositions"`
	WinRatePct          *float64 `json:"winRatePct"`
	ProfitFactor        *float64 `json:"profitFactor"` // nil without losses
	ExposurePct         float64  `json:"exposurePct"`  // share of periods holding
}

func newMetrics(initialCash int64, equity []DailyEquity, positions []Position, periodsHolding, periods int) Metrics {
	if len(equity) == 0 {
		return Metrics{FinalEquity: initialCash}
	}
	last := equity[len(equity)-1]
	m := Metrics{
		FinalEquity:         last.Equity,
		TotalReturnPct:      returnPct(initialCash, last.Equity),
		BuyAndHoldReturnPct: returnPct(initialCash, last.BuyAndHold),
		MaxDrawdownPct:      maxDrawdownPct(initialCash, equity),
		SharpeRatio:         sharpeRatio(initialCash, equity),
		ExposurePct:         100 * float64(periodsHolding) / float64(periods),
	}
	if elapsed := last.Day.Sub(equity[0].Day); elapsed >= yearLength {
		years := float64(elapsed) / float64(yearLength)
		cagr := 100 * (math.Pow(float64(last.Equity)/float64(initialCash), 1/years) - 1)
		m.CAGRPct = &cagr
	}

	wins, gains, losses := 0, 0.0, 0.0
	for _, p := range positions {
		if p.ExitReason == StillOpen {
			continue
		}
		m.ClosedPositions++
		if p.Profit > 0 {
			wins++
			gains += float64(p.Profit)
		} else {
			losses -= float64(p.Profit)
		}
	}
	if m.ClosedPositions > 0 {
		winRate := 100 * float64(wins) / float64(m.ClosedPositions)
		m.WinRatePct = &winRate
	}
	if losses > 0 {
		factor := gains / losses
		m.ProfitFactor = &factor
	}
	return m
}

func returnPct(from, to int64) float64 {
	return 100 * (float64(to)/float64(from) - 1)
}

func maxDrawdownPct(initialCash int64, equity []DailyEquity) float64 {
	peak, worst := initialCash, 0.0
	for _, e := range equity {
		peak = max(peak, e.Equity)
		worst = max(worst, -returnPct(peak, e.Equity))
	}
	return worst
}

func sharpeRatio(initialCash int64, equity []DailyEquity) *float64 {
	if len(equity) < 2 {
		return nil
	}
	returns := make([]float64, len(equity))
	mean, previous := 0.0, initialCash
	for i, e := range equity {
		returns[i] = returnPct(previous, e.Equity)
		mean += returns[i] / float64(len(equity))
		previous = e.Equity
	}
	variance := 0.0
	for _, r := range returns {
		variance += (r - mean) * (r - mean) / float64(len(returns)-1)
	}
	if variance == 0 {
		return nil
	}
	sharpe := mean / math.Sqrt(variance) * math.Sqrt(tradingDaysPerYear)
	return &sharpe
}
