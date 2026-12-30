package domain

import "time"

// Trade is one matched trade. Volumes are in shares.
type Trade struct {
	Symbol   string
	Price    float64
	Quantity int64
	// DayVolume is the symbol's total volume of the day including this trade.
	// It works as a sequence number: a jump larger than Quantity means trades were missed.
	DayVolume int64
	Time      time.Time
}
