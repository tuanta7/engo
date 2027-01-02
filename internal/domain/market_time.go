package domain

import "time"

// MarketLocation is Vietnam time, which has no daylight saving.
var MarketLocation = time.FixedZone("ICT", 7*60*60)

// TradingDay returns midnight, Vietnam time, of the day t falls on.
func TradingDay(t time.Time) time.Time {
	year, month, day := t.In(MarketLocation).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, MarketLocation)
}
