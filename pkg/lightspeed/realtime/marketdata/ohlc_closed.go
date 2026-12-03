package marketdata

import (
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
)

func OHLCClosedChannel(resolution string, encoding realtime.Encoding) string {
	return fmt.Sprintf("ohlc_closed.%s.%s", resolution, encoding)
}
