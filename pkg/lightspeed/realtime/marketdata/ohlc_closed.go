package marketdata

import "fmt"

func OHCLClosedChannel(resolution string, encoding string) string {
	return fmt.Sprintf("ohlc_closed.%s.%s", resolution, encoding)
}
