package lightspeed

type Trade struct {
	Symbol   string  `json:"symbol" msgpack:"symbol"`
	BoardID  string  `json:"boardId" msgpack:"boardId"`
	Price    float64 `json:"matchPrice" msgpack:"matchPrice"`
	Quantity float64 `json:"matchQtty" msgpack:"matchQtty"`
	Time     any     `json:"time" msgpack:"time"`
}
