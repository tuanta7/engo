package lightspeed

// Trade is one matched trade (wire channel "tick", message type "t").
type Trade struct {
	MarketID          string    `json:"marketId" msgpack:"marketId"`
	BoardID           BoardID   `json:"boardId" msgpack:"boardId"`
	ISIN              string    `json:"isin" msgpack:"isin"`
	Symbol            string    `json:"symbol" msgpack:"symbol"`
	Price             float64   `json:"matchPrice" msgpack:"matchPrice"`
	Quantity          float64   `json:"matchQtty" msgpack:"matchQtty"`
	TotalVolumeTraded float64   `json:"totalVolumeTraded" msgpack:"totalVolumeTraded"`
	GrossTradeAmount  float64   `json:"grossTradeAmount" msgpack:"grossTradeAmount"`
	HighestPrice      float64   `json:"highestPrice" msgpack:"highestPrice"`
	LowestPrice       float64   `json:"lowestPrice" msgpack:"lowestPrice"`
	OpenPrice         float64   `json:"openPrice" msgpack:"openPrice"`
	TradingSessionID  string    `json:"tradingSessionId" msgpack:"tradingSessionId"`
	Time              Timestamp `json:"time" msgpack:"time"` // {"Seconds","Nanos"} on the wire
}

// TradeExtra is a Trade with the aggressor side and average price
// (wire channel "tick_extra", message type "te").
type TradeExtra struct {
	Trade    `msgpack:",inline"`
	Side     string  `json:"side" msgpack:"side"` // "BUY" or "SELL"
	AvgPrice float64 `json:"avgPrice" msgpack:"avgPrice"`
}
