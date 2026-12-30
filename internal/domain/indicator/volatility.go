package indicator

import (
	"math"
	"slices"

	"github.com/tuanta7/engo/internal/domain"
)

type bollinger struct {
	closes    *window
	deviation float64
}

func (i *bollinger) Update(o domain.OHLC) []float64 {
	i.closes.push(o.Close)
	if !i.closes.full() {
		return nil
	}
	middle := i.closes.mean()
	squares := 0.0
	for _, v := range i.closes.values {
		squares += (v - middle) * (v - middle)
	}
	width := i.deviation * math.Sqrt(squares/float64(i.closes.size))
	return []float64{middle + width, middle, middle - width}
}

type atr struct {
	average       *smoothed
	previousClose float64
	started       bool
}

func (i *atr) Update(o domain.OHLC) []float64 {
	trueRange := o.High - o.Low
	if i.started {
		trueRange = max(trueRange, math.Abs(o.High-i.previousClose), math.Abs(o.Low-i.previousClose))
	}
	i.started, i.previousClose = true, o.Close
	if value, ready := i.average.update(trueRange); ready {
		return []float64{value}
	}
	return nil
}

// extreme covers the periods before the current one. Including the current one
// would make "close above the highest high" impossible.
type extreme struct {
	previous *window
	price    func(o domain.OHLC) float64
	pick     func([]float64) float64
}

func newHighest(period int) *extreme {
	return &extreme{newWindow(period), func(o domain.OHLC) float64 { return o.High }, slices.Max[[]float64]}
}

func newLowest(period int) *extreme {
	return &extreme{newWindow(period), func(o domain.OHLC) float64 { return o.Low }, slices.Min[[]float64]}
}

func (i *extreme) Update(o domain.OHLC) []float64 {
	var values []float64
	if i.previous.full() {
		values = []float64{i.pick(i.previous.values)}
	}
	i.previous.push(i.price(o))
	return values
}
