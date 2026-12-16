package lightspeed

import "time"

// OHLC is one open/high/low/close/volume period. The same type is delivered by
// the "ohlc" and "ohlc_closed" streams and returned by the OHLC history API.
type OHLC struct {
	Symbol      string     `json:"symbol" msgpack:"symbol"`
	Resolution  Resolution `json:"resolution" msgpack:"resolution"`
	Open        float64    `json:"open" msgpack:"open"`
	High        float64    `json:"high" msgpack:"high"`
	Low         float64    `json:"low" msgpack:"low"`
	Close       float64    `json:"close" msgpack:"close"`
	Volume      Int64      `json:"volume" msgpack:"volume"` // a string on the derivative stream
	Time        int64      `json:"time" msgpack:"time"`     // period open time, unix seconds
	LastUpdated int64      `json:"lastUpdated" msgpack:"lastUpdated"`
	Type        string     `json:"type" msgpack:"type"`
}

// OpenTime returns the start of the period in UTC.
func (o OHLC) OpenTime() time.Time {
	return time.Unix(o.Time, 0).UTC()
}

// CloseTime returns the end of the period, or OpenTime for an unknown resolution.
func (o OHLC) CloseTime() time.Time {
	return o.OpenTime().Add(o.Resolution.Duration())
}
