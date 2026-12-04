package domain

import "context"

type Signal int

const (
	SignalBuy = iota
	SignalSell
	SignalHold
)

type Indicator interface {
	Evaluate(ctx context.Context) Signal
}

type Strategy interface {
	Evaluate(context.Context, ...Indicator) Signal
}
