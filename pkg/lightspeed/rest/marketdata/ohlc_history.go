package marketdata

import (
	"context"

	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

type GetOHLCHistoryParams struct {
	Symbol     string // Mã chứng khoán
	Type       string // Loại thị trường: STOCK, DERIVATIVE, INDEX
	Resolution string // Khung thời gian nến: 1,3,5,15,30,1H,1D,1W
	From       int    // Thời gian bắt đầu
	To         int    // Thời gian kết thúc
}

// GetOHLCHistory: https://developers.dnse.com.vn/docs/dnse/get-ohlc-history/
func GetOHLCHistory(ctx context.Context, c *rest.Client, params *GetOHLCHistoryParams) ([]*lightspeed.OHLC, error) {
	return nil, nil
}
