package trade

import (
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

func (s *AggregateSuite) ohlc(symbol string, r lightspeed.Resolution, openTime time.Time, volume int64) domain.OHLC {
	return domain.OHLC{
		Symbol:     symbol,
		Resolution: string(r),
		OpenTime:   openTime,
		CloseTime:  openTime.Add(r.Duration()),
		Open:       24,
		High:       25,
		Low:        23,
		Close:      24.5,
		Volume:     volume,
	}
}

func (s *AggregateSuite) TestRestoreRunningPeriod() {
	saved := s.ohlc("HPG", lightspeed.Resolution5Minutes, s.base, 1000)

	closed := s.uc.Restore([]domain.OHLC{saved}, s.base.Add(2*time.Minute))
	s.Empty(closed)

	live, ok := s.uc.Live("HPG", lightspeed.Resolution5Minutes)
	s.Require().True(ok)
	s.Equal(saved, live)

	// Trades continue the restored OHLC instead of starting a new one.
	updates := s.aggregate(3*time.Minute, 26, 500)
	s.Equal(int64(1500), updates[1].OHLC.Volume)
	s.Equal(26.0, updates[1].OHLC.High)
	s.Equal(24.0, updates[1].OHLC.Open)
}

func (s *AggregateSuite) TestRestoreEndedPeriodIsReturnedClosed() {
	saved := s.ohlc("HPG", lightspeed.Resolution1Minute, s.base, 1000)

	closed := s.uc.Restore([]domain.OHLC{saved}, s.base.Add(time.Minute))
	s.Equal([]domain.OHLC{saved}, closed)

	_, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.False(ok)
}

func (s *AggregateSuite) TestRestoreIgnoresUnsupportedAndInvalid() {
	closed := s.uc.Restore([]domain.OHLC{
		s.ohlc("HPG", lightspeed.Resolution15Minutes, s.base, 1000), // not aggregated by this use case
		s.ohlc("", lightspeed.Resolution1Minute, s.base, 1000),
		{Symbol: "HPG", Resolution: "1"}, // no open time
	}, s.base)

	s.Empty(closed)
	_, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.False(ok)
	_, ok = s.uc.Live("HPG", lightspeed.Resolution15Minutes)
	s.False(ok)
}

func (s *AggregateSuite) TestRestoreKeepsNewerState() {
	s.aggregate(10*time.Second, 24.35, 300)

	s.uc.Restore([]domain.OHLC{s.ohlc("HPG", lightspeed.Resolution1Minute, s.base, 100)}, s.base)
	live, _ := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.Equal(int64(300), live.Volume, "older state must not overwrite")

	s.uc.Restore([]domain.OHLC{s.ohlc("HPG", lightspeed.Resolution1Minute, s.base, 900)}, s.base)
	live, _ = s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.Equal(int64(900), live.Volume, "same period with more volume wins")
}
