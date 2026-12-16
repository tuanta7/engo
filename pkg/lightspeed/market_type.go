package lightspeed

// MarketType selects the product family, sent as "type" to the OHLC history API.
type MarketType string

const (
	MarketTypeStock      MarketType = "STOCK"
	MarketTypeDerivative MarketType = "DERIVATIVE"
	MarketTypeIndex      MarketType = "INDEX"
)

func (m MarketType) Valid() bool {
	switch m {
	case MarketTypeStock, MarketTypeDerivative, MarketTypeIndex:
		return true
	default:
		return false
	}
}
