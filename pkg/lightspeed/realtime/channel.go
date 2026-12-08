package realtime

type ChannelType string

const (
	ChannelTypeTrade      ChannelType = "t"
	ChannelTypeTradeExtra ChannelType = "te"
	ChannelTypeOHLC       ChannelType = "b"
	ChannelTypeOHLCClosed ChannelType = "bc"
)

func (c ChannelType) IsValid() bool {
	_, ok := channelMap[c]
	return ok
}

var channelMap = map[ChannelType]string{
	ChannelTypeTrade:      "tick",
	ChannelTypeTradeExtra: "tick_extra",
	ChannelTypeOHLC:       "ohlc",
	ChannelTypeOHLCClosed: "ohlc_closed",
}
