package dnse

import (
	"fmt"
	"math"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

// sharesPerTradeUnit: DNSE counts stock trades in tens of shares but OHLC
// volume in shares. The documentation does not say so; it was measured by
// rebuilding a full day of HPG (STO) and CEO (STX) OHLC from their trades.
const sharesPerTradeUnit = 10

const (
	marketHOSE = "STO"
	marketHNX  = "STX"
)

func ToTrade(t lightspeed.Trade) (domain.Trade, error) {
	if t.MarketID != marketHOSE && t.MarketID != marketHNX {
		return domain.Trade{}, fmt.Errorf("trade of %s: volume unit of market %q is unknown", t.Symbol, t.MarketID)
	}
	return domain.Trade{
		Symbol:    t.Symbol,
		Price:     t.Price,
		Quantity:  int64(math.Round(t.Quantity)) * sharesPerTradeUnit,
		DayVolume: int64(math.Round(t.TotalVolumeTraded)) * sharesPerTradeUnit,
		Time:      t.Time.Time,
	}, nil
}
