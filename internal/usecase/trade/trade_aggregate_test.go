package trade

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type AggregateSuite struct {
	suite.Suite
	uc   *UseCase
	base time.Time
}

func TestAggregateSuite(t *testing.T) {
	suite.Run(t, new(AggregateSuite))
}

func (s *AggregateSuite) SetupTest() {
	var err error
	s.uc, err = NewUseCase(lightspeed.Resolution1Minute, lightspeed.Resolution5Minutes)
	s.Require().NoError(err)
	s.base = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC) // 09:00 in Vietnam
}

func (s *AggregateSuite) trade(offset time.Duration, price float64, qty int64) domain.Trade {
	return domain.Trade{Symbol: "HPG", Price: price, Quantity: qty, Time: s.base.Add(offset)}
}

func (s *AggregateSuite) aggregate(offset time.Duration, price float64, qty int64) []OHLCUpdate {
	updates, err := s.uc.Aggregate(s.trade(offset, price, qty))
	s.Require().NoError(err)
	return updates
}

func (s *AggregateSuite) TestNewUseCaseRejectsUnsupportedResolutions() {
	for _, r := range []lightspeed.Resolution{lightspeed.Resolution1Day, lightspeed.Resolution1Week, "2"} {
		_, err := NewUseCase(r)
		s.Error(err, "resolution %q", r)
	}
	_, err := NewUseCase()
	s.Error(err)
}

func (s *AggregateSuite) TestFirstTradeOpensOHLC() {
	updates := s.aggregate(10*time.Second, 24.35, 100)

	s.Require().Len(updates, 2, "one update per resolution")
	s.Equal(domain.OHLC{
		Symbol: "HPG", Resolution: "1",
		OpenTime: s.base, CloseTime: s.base.Add(time.Minute),
		Open: 24.35, High: 24.35, Low: 24.35, Close: 24.35, Volume: 100,
	}, updates[0].OHLC)
	s.False(updates[0].Closed)
	s.Equal("5", updates[1].OHLC.Resolution)
	s.Equal(s.base.Add(5*time.Minute), updates[1].OHLC.CloseTime)
}

func (s *AggregateSuite) TestTradesInSamePeriod() {
	s.aggregate(1*time.Second, 24.35, 100)
	s.aggregate(20*time.Second, 24.50, 200)
	s.aggregate(40*time.Second, 24.10, 300)
	updates := s.aggregate(59*time.Second, 24.20, 400)

	got := updates[0].OHLC
	s.Equal(24.35, got.Open)
	s.Equal(24.50, got.High)
	s.Equal(24.10, got.Low)
	s.Equal(24.20, got.Close)
	s.Equal(int64(1000), got.Volume)
}

func (s *AggregateSuite) TestNewPeriodClosesPrevious() {
	s.aggregate(10*time.Second, 24.35, 100)
	updates := s.aggregate(70*time.Second, 24.50, 200)

	// The 1-minute OHLC rolls over; the 5-minute one keeps going.
	s.Require().Len(updates, 3)
	s.True(updates[0].Closed)
	s.Equal(s.base, updates[0].OHLC.OpenTime)
	s.Equal(int64(100), updates[0].OHLC.Volume)

	s.False(updates[1].Closed)
	s.Equal(s.base.Add(time.Minute), updates[1].OHLC.OpenTime)
	s.Equal(24.50, updates[1].OHLC.Open)
	s.Equal(int64(200), updates[1].OHLC.Volume)

	s.False(updates[2].Closed)
	s.Equal("5", updates[2].OHLC.Resolution)
	s.Equal(int64(300), updates[2].OHLC.Volume)
}

func (s *AggregateSuite) TestLateTradeIgnored() {
	s.aggregate(70*time.Second, 24.50, 200)
	updates := s.aggregate(10*time.Second, 99, 100)

	s.Require().Len(updates, 1, "only the 5-minute OHLC still covers the late trade")
	s.Equal("5", updates[0].OHLC.Resolution)

	live, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.Require().True(ok)
	s.Equal(24.50, live.High)
	s.Equal(int64(200), live.Volume)
}

func (s *AggregateSuite) TestSymbolsAreSeparate() {
	s.aggregate(0, 24.35, 100)
	_, err := s.uc.Aggregate(domain.Trade{Symbol: "VNM", Price: 60, Quantity: 10, Time: s.base})
	s.Require().NoError(err)

	hpg, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.Require().True(ok)
	vnm, ok := s.uc.Live("VNM", lightspeed.Resolution1Minute)
	s.Require().True(ok)
	s.Equal(int64(100), hpg.Volume)
	s.Equal(int64(10), vnm.Volume)
}

func (s *AggregateSuite) TestInvalidTrades() {
	valid := s.trade(0, 24.35, 100)
	tests := map[string]func(t *domain.Trade){
		"missing symbol": func(t *domain.Trade) { t.Symbol = "" },
		"zero price":     func(t *domain.Trade) { t.Price = 0 },
		"zero quantity":  func(t *domain.Trade) { t.Quantity = 0 },
		"missing time":   func(t *domain.Trade) { t.Time = time.Time{} },
	}
	for name, mutate := range tests {
		s.Run(name, func() {
			t := valid
			mutate(&t)
			_, err := s.uc.Aggregate(t)
			s.Error(err)
		})
	}
	_, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.False(ok, "invalid trades must not start an OHLC")
}

func (s *AggregateSuite) TestCloseExpired() {
	s.aggregate(10*time.Second, 24.35, 100)

	s.Empty(s.uc.CloseExpired(s.base.Add(59 * time.Second)))

	closed := s.uc.CloseExpired(s.base.Add(time.Minute))
	s.Require().Len(closed, 1)
	s.Equal("1", closed[0].Resolution)

	_, ok := s.uc.Live("HPG", lightspeed.Resolution1Minute)
	s.False(ok)
	_, ok = s.uc.Live("HPG", lightspeed.Resolution5Minutes)
	s.True(ok, "5-minute OHLC is still live")

	// A trade after the expired close starts a fresh OHLC, with nothing to close.
	updates := s.aggregate(80*time.Second, 24.50, 50)
	for _, u := range updates {
		s.False(u.Closed)
	}
}
