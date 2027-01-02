package rest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/tuanta7/engo/pkg/lightspeed"
)

type GetOHLCParams struct {
	Symbol     string                // Mã chứng khoán / chỉ số (required)
	MarketType lightspeed.MarketType // Loại thị trường, sent as "type" (optional)
	Resolution lightspeed.Resolution // Khung thời gian nến (required)
	From       time.Time             // Thời gian bắt đầu, inclusive (required)
	To         time.Time             // Thời gian kết thúc, inclusive, defaults to now
}

func (p GetOHLCParams) query(now time.Time) (url.Values, error) {
	to := p.To
	if to.IsZero() {
		to = now
	}

	switch {
	case p.Symbol == "":
		return nil, errors.New("symbol is required")
	case p.MarketType != "" && !p.MarketType.Valid():
		return nil, fmt.Errorf("invalid market type %q", p.MarketType)
	case !p.Resolution.Valid():
		return nil, fmt.Errorf("invalid resolution %q", p.Resolution)
	case p.From.IsZero():
		return nil, errors.New("from is required")
	case !p.From.Before(to):
		return nil, fmt.Errorf("from (%s) must be before to (%s)", p.From, to)
	}

	q := url.Values{}
	q.Set("symbol", p.Symbol)
	if p.MarketType != "" {
		q.Set("type", string(p.MarketType))
	}
	q.Set("resolution", string(p.Resolution))
	// DNSE leaves out the period that opens exactly at "from".
	q.Set("from", strconv.FormatInt(p.From.Unix()-1, 10))
	q.Set("to", strconv.FormatInt(to.Unix(), 10))
	return q, nil
}

type GetOHLCResult struct {
	// OHLC holds the periods in the requested range, oldest first.
	OHLC []lightspeed.OHLC
	// NextTime is the open time (unix seconds) of the next available period when
	// the range did not hold enough data, or 0 when there is no more data.
	NextTime int64
}

// ohlcResponse is the columnar wire layout of GET /price/ohlc.
type ohlcResponse struct {
	Time     []int64   `json:"t"`
	Open     []float64 `json:"o"`
	High     []float64 `json:"h"`
	Low      []float64 `json:"l"`
	Close    []float64 `json:"c"`
	Volume   []float64 `json:"v"` // integers, but may be written as e.g. 494e3
	NextTime int64     `json:"nextTime"`
}

// GetOHLC returns historical OHLC data for stocks, derivatives and indices:
// https://developers.dnse.com.vn/docs/dnse/get-ohlc-history/
func (c *Client) GetOHLC(ctx context.Context, params GetOHLCParams) (*GetOHLCResult, error) {
	query, err := params.query(time.Now())
	if err != nil {
		return nil, fmt.Errorf("lightspeed/rest: GetOHLC: %w", err)
	}

	var resp ohlcResponse
	if err := c.get(ctx, "/price/ohlc", query, &resp); err != nil {
		return nil, err
	}

	periods, err := resp.toOHLC(params)
	if err != nil {
		return nil, fmt.Errorf("lightspeed/rest: GetOHLC: %w", err)
	}
	return &GetOHLCResult{OHLC: periods, NextTime: resp.NextTime}, nil
}

func (r ohlcResponse) toOHLC(params GetOHLCParams) ([]lightspeed.OHLC, error) {
	n := len(r.Time)
	if len(r.Open) != n || len(r.High) != n || len(r.Low) != n || len(r.Close) != n || len(r.Volume) != n {
		return nil, fmt.Errorf("columns have different lengths (t=%d o=%d h=%d l=%d c=%d v=%d)",
			n, len(r.Open), len(r.High), len(r.Low), len(r.Close), len(r.Volume))
	}

	periods := make([]lightspeed.OHLC, n)
	for i := range n {
		periods[i] = lightspeed.OHLC{
			Symbol:     params.Symbol,
			Resolution: params.Resolution,
			Type:       string(params.MarketType),
			Time:       r.Time[i],
			Open:       r.Open[i],
			High:       r.High[i],
			Low:        r.Low[i],
			Close:      r.Close[i],
			Volume:     lightspeed.Int64(r.Volume[i]),
		}
	}
	return periods, nil
}
