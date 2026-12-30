package dnse

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

var start = time.Date(2026, 12, 30, 2, 15, 0, 0, time.UTC)

type pagedClient struct {
	pages []rest.GetOHLCResult
	froms []time.Time
}

func (c *pagedClient) GetOHLC(_ context.Context, p rest.GetOHLCParams) (*rest.GetOHLCResult, error) {
	c.froms = append(c.froms, p.From)
	return &c.pages[len(c.froms)-1], nil
}

func minutes(offsets ...int) []lightspeed.OHLC {
	var periods []lightspeed.OHLC
	for _, offset := range offsets {
		periods = append(periods, lightspeed.OHLC{
			Symbol: "HPG", Resolution: lightspeed.Resolution1Minute,
			Time: start.Add(time.Duration(offset) * time.Minute).Unix(),
		})
	}
	return periods
}

func list(client *pagedClient, length time.Duration) ([]domain.OHLC, error) {
	return NewOHLCHistory(client).ListOHLC(context.Background(), "HPG", lightspeed.Resolution1Minute, start, start.Add(length))
}

func TestListOHLCKeepsHalfOpenRange(t *testing.T) {
	ohlc, err := list(&pagedClient{pages: []rest.GetOHLCResult{{OHLC: minutes(-1, 0, 1, 2)}}}, 2*time.Minute)

	require.NoError(t, err)
	require.Len(t, ohlc, 2)
	require.Equal(t, start, ohlc[0].OpenTime)
	require.Equal(t, start.Add(2*time.Minute), ohlc[1].CloseTime)
}

func TestListOHLCFollowsNextTime(t *testing.T) {
	next := start.Add(2 * time.Minute)
	client := &pagedClient{pages: []rest.GetOHLCResult{{OHLC: minutes(0, 1), NextTime: next.Unix()}, {OHLC: minutes(2, 3)}}}

	ohlc, err := list(client, 10*time.Minute)

	require.NoError(t, err)
	require.Len(t, ohlc, 4)
	require.Equal(t, []time.Time{start, next}, client.froms)
}

func TestListOHLCRejectsMisalignedPeriods(t *testing.T) {
	period := minutes(0)
	period[0].Time += 7
	_, err := list(&pagedClient{pages: []rest.GetOHLCResult{{OHLC: period}}}, time.Minute)
	require.ErrorContains(t, err, "not at the start of a")
}

func TestToTradeConvertsToShares(t *testing.T) {
	trade, err := ToTrade(lightspeed.Trade{
		MarketID: "STO", Symbol: "HPG", Price: 18.25, Quantity: 110, TotalVolumeTraded: 915580,
		Time: lightspeed.Timestamp{Time: start},
	})
	require.NoError(t, err)
	require.Equal(t, domain.Trade{Symbol: "HPG", Price: 18.25, Quantity: 1100, DayVolume: 9155800, Time: start}, trade)

	_, err = ToTrade(lightspeed.Trade{MarketID: "DVX", Symbol: "VN30F1M"})
	require.ErrorContains(t, err, "DVX")
}
