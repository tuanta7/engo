package ingest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type AggregatorSuite struct {
	suite.Suite
	aggregator *Aggregator
	start      time.Time
	dayVolume  int64
}

func TestAggregatorSuite(t *testing.T) {
	suite.Run(t, new(AggregatorSuite))
}

func (s *AggregatorSuite) SetupTest() {
	var err error
	s.aggregator, err = NewAggregator(lightspeed.Resolution1Minute)
	s.Require().NoError(err)
	s.start = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC) // 09:00 in Vietnam
	s.dayVolume = 0
}

// trade returns the next trade of the day, in sequence.
func (s *AggregatorSuite) trade(offset time.Duration, price float64, quantity int64) domain.Trade {
	s.dayVolume += quantity
	return domain.Trade{Symbol: "HPG", Price: price, Quantity: quantity, DayVolume: s.dayVolume, Time: s.start.Add(offset)}
}

func (s *AggregatorSuite) add(t domain.Trade) AddResult {
	result, err := s.aggregator.Add(t)
	s.Require().NoError(err)
	return result
}

func (s *AggregatorSuite) ohlc(minute int, open, high, low, close float64, volume int64) domain.OHLC {
	openTime := s.start.Add(time.Duration(minute) * time.Minute)
	return domain.OHLC{
		Symbol: "HPG", Resolution: "1", OpenTime: openTime, CloseTime: openTime.Add(time.Minute),
		Open: open, High: high, Low: low, Close: close, Volume: volume,
	}
}

func live(o domain.OHLC) domain.OHLCUpdate {
	return domain.OHLCUpdate{OHLC: o, State: domain.OHLCLive}
}

func closed(o domain.OHLC) domain.OHLCUpdate {
	return domain.OHLCUpdate{OHLC: o, State: domain.OHLCClosed}
}

func (s *AggregatorSuite) TestUnsupportedResolutions() {
	for _, r := range []lightspeed.Resolution{lightspeed.Resolution1Day, "2"} {
		_, err := NewAggregator(r)
		s.Error(err, "resolution %q", r)
	}
	_, err := NewAggregator()
	s.Error(err)
}

func (s *AggregatorSuite) TestTradesInOnePeriod() {
	s.add(s.trade(1*time.Second, 24.35, 100))
	s.add(s.trade(20*time.Second, 24.50, 200))
	s.add(s.trade(40*time.Second, 24.10, 300))
	result := s.add(s.trade(59*time.Second, 24.20, 400))

	s.Equal([]domain.OHLCUpdate{live(s.ohlc(0, 24.35, 24.50, 24.10, 24.20, 1000))}, result.Updates)
	s.Zero(result.MissedShares)
}

func (s *AggregatorSuite) TestNewPeriodClosesPrevious() {
	s.add(s.trade(10*time.Second, 24.35, 100))
	result := s.add(s.trade(70*time.Second, 24.50, 200))

	s.Equal([]domain.OHLCUpdate{
		closed(s.ohlc(0, 24.35, 24.35, 24.35, 24.35, 100)),
		live(s.ohlc(1, 24.50, 24.50, 24.50, 24.50, 200)),
	}, result.Updates)
}

func (s *AggregatorSuite) TestEachResolutionHasItsOwnPeriod() {
	var err error
	s.aggregator, err = NewAggregator(lightspeed.Resolution1Minute, lightspeed.Resolution5Minutes)
	s.Require().NoError(err)

	s.add(s.trade(10*time.Second, 24.35, 100))
	result := s.add(s.trade(70*time.Second, 24.50, 200))

	s.Require().Len(result.Updates, 3)
	s.Equal("5", result.Updates[2].Resolution)
	s.Equal(int64(300), result.Updates[2].Volume)
}

func (s *AggregatorSuite) TestReplayedTradesChangeNothing() {
	first := s.trade(1*time.Second, 24.35, 100)
	second := s.trade(2*time.Second, 24.50, 200)
	s.add(first)
	s.add(second)

	s.Empty(s.add(first).Updates)
	s.Empty(s.add(second).Updates)
	s.Equal(int64(400), s.add(s.trade(3*time.Second, 24.50, 100)).Updates[0].Volume)
}

func (s *AggregatorSuite) TestMissedTradesInOnePeriodKeepVolumeExact() {
	s.add(s.trade(1*time.Second, 24.35, 100))
	s.trade(2*time.Second, 24.90, 500) // never arrives
	result := s.add(s.trade(3*time.Second, 24.40, 200))

	s.Equal(int64(500), result.MissedShares)
	s.Equal(int64(800), result.Updates[0].Volume)
}

func (s *AggregatorSuite) TestMissedTradesAcrossPeriodsAreNotAttributed() {
	s.add(s.trade(1*time.Second, 24.35, 100))
	s.trade(50*time.Second, 24.90, 500) // never arrives
	result := s.add(s.trade(65*time.Second, 24.40, 200))

	s.Equal(int64(500), result.MissedShares)
	s.Equal(int64(200), result.Updates[1].Volume)
}

func (s *AggregatorSuite) TestDayVolumeRestartsEveryDay() {
	s.add(s.trade(0, 24.35, 1000))
	s.dayVolume = 0

	result := s.add(s.trade(24*time.Hour, 24.50, 100))
	s.Zero(result.MissedShares)
	s.Len(result.Updates, 2)
}

func (s *AggregatorSuite) TestStartingMidDayIsNotAGap() {
	s.dayVolume = 50_000
	s.Zero(s.add(s.trade(0, 24.35, 100)).MissedShares)
}

func (s *AggregatorSuite) TestLateTradeDoesNotReopenAClosedPeriod() {
	s.add(s.trade(10*time.Second, 24.35, 100))
	s.Empty(s.aggregator.CloseEnded(s.start.Add(59 * time.Second)))
	s.Equal([]domain.OHLCUpdate{closed(s.ohlc(0, 24.35, 24.35, 24.35, 24.35, 100))}, s.aggregator.CloseEnded(s.start.Add(time.Minute)))
	s.Empty(s.aggregator.CloseEnded(s.start.Add(time.Hour)))

	s.Empty(s.add(s.trade(59*time.Second, 24.90, 100)).Updates)
	s.Equal(
		[]domain.OHLCUpdate{live(s.ohlc(1, 24.50, 24.50, 24.50, 24.50, 50))},
		s.add(s.trade(61*time.Second, 24.50, 50)).Updates,
	)
}

func (s *AggregatorSuite) TestMergeCompletesTheLivePeriod() {
	now := s.start.Add(30 * time.Second)
	s.add(s.trade(20*time.Second, 24.35, 100))

	update, changed := s.aggregator.Merge(s.ohlc(0, 24.00, 24.90, 23.80, 24.30, 5000), now)
	s.True(changed)
	s.Equal(live(s.ohlc(0, 24.00, 24.90, 23.80, 24.35, 5000)), update, "the close stays the latest trade")

	_, changed = s.aggregator.Merge(s.ohlc(0, 24.00, 24.80, 23.90, 24.30, 4000), now)
	s.False(changed, "an older state adds nothing")
}

func (s *AggregatorSuite) TestMergeStartsAPeriodWithoutTrades() {
	now := s.start.Add(30 * time.Second)
	o := s.ohlc(0, 24.00, 24.90, 23.80, 24.30, 5000)

	update, changed := s.aggregator.Merge(o, now)
	s.True(changed)
	s.Equal(live(o), update)
}

func (s *AggregatorSuite) TestMergeIgnoresEndedAndClosedPeriods() {
	s.add(s.trade(10*time.Second, 24.35, 100))
	s.aggregator.CloseEnded(s.start.Add(time.Minute))

	_, changed := s.aggregator.Merge(s.ohlc(0, 24, 25, 23, 24, 900), s.start.Add(59*time.Second))
	s.False(changed, "already closed")
	_, changed = s.aggregator.Merge(s.ohlc(1, 24, 25, 23, 24, 900), s.start.Add(2*time.Minute))
	s.False(changed, "already ended")
}

func (s *AggregatorSuite) TestInvalidTrades() {
	for name, mutate := range map[string]func(t *domain.Trade){
		"missing symbol":            func(t *domain.Trade) { t.Symbol = "" },
		"zero price":                func(t *domain.Trade) { t.Price = 0 },
		"zero quantity":             func(t *domain.Trade) { t.Quantity = 0 },
		"day volume below quantity": func(t *domain.Trade) { t.DayVolume = t.Quantity - 1 },
		"missing time":              func(t *domain.Trade) { t.Time = time.Time{} },
	} {
		s.Run(name, func() {
			s.dayVolume = 0
			t := s.trade(0, 24.35, 100)
			mutate(&t)
			_, err := s.aggregator.Add(t)
			s.Error(err)
		})
	}
	s.Empty(s.aggregator.CloseEnded(s.start.Add(time.Hour)))
}
