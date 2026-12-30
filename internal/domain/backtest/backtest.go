// Package backtest simulates a strategy on past OHLC under the rules of the
// Vietnamese stock market.
package backtest

import (
	"math"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/strategy"
)

const (
	lotSize = 100
	// vndPerPriceUnit: DNSE quotes stock prices in thousands of VND.
	vndPerPriceUnit = 1000

	settlementDays = 2
	settlementHour = 13 // shares arrive before the afternoon session
)

type Costs struct {
	FeePct      float64 `json:"feePct"` // of each buy and sell
	SellTaxPct  float64 `json:"sellTaxPct"`
	SlippagePct float64 `json:"slippagePct"`
}

type ExitReason string

const (
	ExitSignal     ExitReason = "signal"
	ExitStopLoss   ExitReason = "stop_loss"
	ExitTakeProfit ExitReason = "take_profit"
	StillOpen      ExitReason = "still_open"
)

// Position is one holding, valued at the last close while still open. Amounts
// are in VND.
type Position struct {
	EntryTime  time.Time  `json:"entryTime"`
	EntryPrice int64      `json:"entryPrice"`
	ExitTime   time.Time  `json:"exitTime"`
	ExitPrice  int64      `json:"exitPrice"`
	ExitReason ExitReason `json:"exitReason"`
	Quantity   int64      `json:"quantity"`
	Fees       int64      `json:"fees"`
	Tax        int64      `json:"tax"`
	Profit     int64      `json:"profit"`
	ReturnPct  float64    `json:"returnPct"`
}

// DailyEquity is what the account is worth at the end of one trading day.
type DailyEquity struct {
	Day        time.Time `json:"day"`
	Equity     int64     `json:"equity"`
	BuyAndHold int64     `json:"buyAndHold"`
}

type Result struct {
	Metrics   Metrics       `json:"metrics"`
	Positions []Position    `json:"positions"`
	Equity    []DailyEquity `json:"equity"`
}

// Run decides on each close and trades at the next open, holding one position
// at a time. ohlc must be sorted by open time.
func Run(ohlc []domain.OHLC, s *strategy.Strategy, initialCash int64, costs Costs) Result {
	a := &account{cash: initialCash, costs: costs, risk: s.Risk()}
	benchmark := &account{cash: initialCash, costs: costs}

	var (
		equity         []DailyEquity
		wantsEntry     bool
		wantsExit      bool
		periodsHolding int
	)
	for i, o := range ohlc {
		day := domain.TradingDay(o.OpenTime)
		if len(equity) == 0 || !equity[len(equity)-1].Day.Equal(day) {
			equity = append(equity, DailyEquity{Day: day})
		}
		today := len(equity) - 1

		if i == 0 {
			benchmark.buy(o, today)
		}
		if a.holding != nil && a.canSell(o.OpenTime, today) {
			if wantsExit {
				a.sell(o.OpenTime, a.withSlippage(o.Open, -1), ExitSignal)
			} else {
				a.applyRisk(o)
			}
		} else if a.holding == nil && wantsEntry {
			a.buy(o, today)
		}
		if a.holding != nil {
			periodsHolding++
		}

		signal := s.Update(o)
		wantsEntry = signal.Enter && !signal.Exit
		// An exit waits until the shares have settled.
		wantsExit = a.holding != nil && (wantsExit || signal.Exit)

		equity[today].Equity = a.value(o)
		equity[today].BuyAndHold = benchmark.value(o)
	}

	if a.holding != nil {
		last := ohlc[len(ohlc)-1]
		a.markOpenPosition(last)
	}
	return Result{
		Metrics:   newMetrics(initialCash, equity, a.positions, periodsHolding, len(ohlc)),
		Positions: a.positions,
		Equity:    equity,
	}
}

type account struct {
	cash      int64
	costs     Costs
	risk      strategy.Risk
	holding   *holding
	positions []Position
}

type holding struct {
	position Position
	cost     int64 // including the fee
	boughtOn int   // index of the trading day
	stop     int64 // 0 when unused
	target   int64 // 0 when unused
}

func (a *account) buy(o domain.OHLC, today int) {
	price := a.withSlippage(o.Open, +1)
	quantity := int64(float64(a.cash)/(float64(price)*(1+a.costs.FeePct/100))) / lotSize * lotSize
	if quantity == 0 {
		return
	}
	amount := price * quantity
	fee := percentOf(amount, a.costs.FeePct)
	if amount+fee > a.cash { // the fee was rounded up
		return
	}

	a.cash -= amount + fee
	h := &holding{
		position: Position{EntryTime: o.OpenTime, EntryPrice: price, Quantity: quantity, Fees: fee},
		cost:     amount + fee,
		boughtOn: today,
	}
	if a.risk.StopLossPct > 0 {
		h.stop = price - percentOf(price, a.risk.StopLossPct)
	}
	if a.risk.TakeProfitPct > 0 {
		h.target = price + percentOf(price, a.risk.TakeProfitPct)
	}
	a.holding = h
}

// canSell applies T+2 settlement. Trading days are the days with data.
func (a *account) canSell(at time.Time, today int) bool {
	daysHeld := today - a.holding.boughtOn
	return daysHeld > settlementDays ||
		daysHeld == settlementDays && at.In(domain.MarketLocation).Hour() >= settlementHour
}

// applyRisk sells when o reached the stop or the target. OHLC does not tell
// which came first, so the stop wins. A gap past either fills at the open.
func (a *account) applyRisk(o domain.OHLC) {
	open, high, low := toVND(o.Open), toVND(o.High), toVND(o.Low)
	h := a.holding
	switch {
	case h.stop > 0 && low <= h.stop:
		a.sell(o.OpenTime, a.sellPrice(min(open, h.stop)), ExitStopLoss)
	case h.target > 0 && high >= h.target:
		a.sell(o.OpenTime, max(open, h.target), ExitTakeProfit)
	}
}

func (a *account) sell(at time.Time, price int64, reason ExitReason) {
	position, proceeds := a.settle(at, price, reason)
	a.cash += proceeds
	a.positions = append(a.positions, position)
	a.holding = nil
}

func (a *account) markOpenPosition(last domain.OHLC) {
	position, _ := a.settle(last.OpenTime, toVND(last.Close), StillOpen)
	a.positions = append(a.positions, position)
}

// settle returns the position as sold at price, and the cash that would bring.
// A position still open has not paid the cost of selling.
func (a *account) settle(at time.Time, price int64, reason ExitReason) (Position, int64) {
	position := a.holding.position
	amount := price * position.Quantity
	proceeds := amount
	if reason != StillOpen {
		fee := percentOf(amount, a.costs.FeePct)
		position.Tax = percentOf(amount, a.costs.SellTaxPct)
		position.Fees += fee
		proceeds -= fee + position.Tax
	}
	position.ExitTime = at
	position.ExitPrice = price
	position.ExitReason = reason
	position.Profit = proceeds - a.holding.cost
	position.ReturnPct = 100 * float64(position.Profit) / float64(a.holding.cost)
	return position, proceeds
}

func (a *account) value(o domain.OHLC) int64 {
	if a.holding == nil {
		return a.cash
	}
	return a.cash + toVND(o.Close)*a.holding.position.Quantity
}

func (a *account) withSlippage(price float64, direction float64) int64 {
	return toVND(price * (1 + direction*a.costs.SlippagePct/100))
}

func (a *account) sellPrice(vnd int64) int64 {
	return vnd - percentOf(vnd, a.costs.SlippagePct)
}

func toVND(price float64) int64 {
	return int64(math.Round(price * vndPerPriceUnit))
}

func percentOf(amount int64, pct float64) int64 {
	return int64(math.Round(float64(amount) * pct / 100))
}
