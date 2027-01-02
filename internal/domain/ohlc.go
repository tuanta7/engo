package domain

import "time"

type OHLC struct {
	Symbol     string    `json:"symbol" bson:"symbol"`
	Resolution string    `json:"resolution" bson:"resolution"`
	OpenTime   time.Time `json:"openTime" bson:"openTime"`
	CloseTime  time.Time `json:"closeTime" bson:"closeTime"`
	Open       float64   `json:"o" bson:"o"`
	High       float64   `json:"h" bson:"h"`
	Low        float64   `json:"l" bson:"l"`
	Close      float64   `json:"c" bson:"c"`
	Volume     int64     `json:"v" bson:"v"` // shares
}

func (o OHLC) SameValues(other OHLC) bool {
	return o.Open == other.Open && o.High == other.High && o.Low == other.Low &&
		o.Close == other.Close && o.Volume == other.Volume
}

type OHLCState string

const (
	OHLCLive      OHLCState = "live"
	OHLCClosed    OHLCState = "closed"
	OHLCCorrected OHLCState = "corrected" // closed, then replaced by DNSE's own OHLC
)

type OHLCUpdate struct {
	OHLC
	State OHLCState `json:"state"`
}
