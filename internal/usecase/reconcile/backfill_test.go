package reconcile

import (
	"context"
	"errors"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

func (s *ReconcileSuite) backfill(from, to time.Time) (BackfillResult, error) {
	return Backfill(context.Background(), s.repository, s.history, "HPG", lightspeed.Resolution1Minute, from, to, s.now)
}

// The repository mock fails the test if reconciledUntil is read or moved.
func (s *ReconcileSuite) TestBackfillSavesOnlyDifferencesInTheRange() {
	s.expectStored(s.ohlc(2, 1000), s.ohlc(3, 700))
	s.repository.EXPECT().SaveManyOHLC(mock.Anything, s.history.ohlc.list(s.start.Add(3*time.Minute), s.start.Add(5*time.Minute))).Return(nil).Once()

	result, err := s.backfill(s.start.Add(2*time.Minute), s.start.Add(5*time.Minute))

	s.Require().NoError(err)
	s.Equal(BackfillResult{
		Fetched: 3,
		Saved:   2,
	}, result)
}

func (s *ReconcileSuite) TestBackfillLeavesOutUnsettledPeriods() {
	s.expectStored()
	s.repository.EXPECT().SaveManyOHLC(mock.Anything, s.history.ohlc.list(s.start, s.start.Add(9*time.Minute))).Return(nil).Once()

	result, err := s.backfill(s.start, s.start.Add(time.Hour))

	s.Require().NoError(err)
	s.Equal(9, result.Fetched)
}

func (s *ReconcileSuite) TestBackfillRejectsRangeWithNothingSettled() {
	_, err := s.backfill(s.now, s.now.Add(time.Hour))

	s.ErrorIs(err, ErrNothingSettled)
}

func (s *ReconcileSuite) TestBackfillSavesNothingWhenDNSEFails() {
	s.history.err = errors.New("unavailable")

	_, err := s.backfill(s.start, s.start.Add(5*time.Minute))

	s.ErrorContains(err, "unavailable")
}
