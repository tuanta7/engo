package marketdata

import (
	"fmt"

	"github.com/tuanta7/engo/pkg/lightspeed/realtime"
)

func TickChannel(boardID realtime.Board, encoding realtime.Encoding) string {
	return fmt.Sprintf("tick.%s.%s", boardID, encoding)
}

func TickExtraChannel(boardID realtime.Board, encoding realtime.Encoding) string {
	return fmt.Sprintf("tick_extra.%s.%s", boardID, encoding)
}
