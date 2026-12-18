package domain

import "time"

// Trade is one matched trade.
type Trade struct {
	Symbol   string
	Price    float64
	Quantity int64
	Time     time.Time
}
