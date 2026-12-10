package realtime

type ChannelType string

const (
	ChannelTypeTrade      ChannelType = "t"
	ChannelTypeTradeExtra ChannelType = "te"
	ChannelTypeOHLC       ChannelType = "b"
	ChannelTypeOHLCClosed ChannelType = "bc"
)

func (c ChannelType) IsValid() bool {
	switch c {
	case ChannelTypeTrade, ChannelTypeTradeExtra, ChannelTypeOHLC, ChannelTypeOHLCClosed:
		return true
	default:
		return false
	}
}

var ChannelMap = map[ChannelType]string{
	ChannelTypeTrade:      "tick",
	ChannelTypeTradeExtra: "tick_extra",
	ChannelTypeOHLC:       "ohlc",
	ChannelTypeOHLCClosed: "ohlc_closed",
}
