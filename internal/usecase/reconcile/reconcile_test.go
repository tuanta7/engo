package reconcile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/mocks"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

type ohlcStore map[time.Time]domain.OHLC

func (o ohlcStore) list(from, to time.Time) []domain.OHLC {
	var ohlc []domain.OHLC
	for t := from; t.Before(to); t = t.Add(time.Minute) {
		if period, ok := o[t]; ok {
			ohlc = append(ohlc, period)
		}
	}
	return ohlc
}

type fakeHistory struct {
	ohlc     ohlcStore
	err      error
	requests []time.Time // from
}

func (h *fakeHistory) ListOHLC(_ context.Context, _ string, _ lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
	h.requests = append(h.requests, from)
	return h.ohlc.list(from, to), h.err
}

type fakePublisher struct{ updates []domain.OHLCUpdate }

func (p *fakePublisher) PublishOHLC(_ context.Context, u domain.OHLCUpdate) error {
	p.updates = append(p.updates, u)
	return nil
}

type ReconcileSuite struct {
	suite.Suite
	start      time.Time
	now        time.Time
	repository *mocks.ReconcileRepository
	history    *fakeHistory
	publisher  *fakePublisher
	useCase    *UseCase
}

func TestReconcileSuite(t *testing.T) {
	suite.Run(t, new(ReconcileSuite))
}

func (s *ReconcileSuite) SetupTest() {
	s.start = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)
	s.now = s.start.Add(10*time.Minute + 30*time.Second)
	s.repository = mocks.NewReconcileRepository(s.T())
	s.history = &fakeHistory{ohlc: ohlcStore{}}
	s.publisher = &fakePublisher{}
	for minute := range 60 {
		o := s.ohlc(minute, 1000)
		s.history.ohlc[o.OpenTime] = o
	}
	s.useCase = NewUseCase([]string{"HPG"},
		map[lightspeed.Resolution]time.Duration{lightspeed.Resolution1Minute: 24 * time.Hour},
		s.repository, s.history, s.publisher, otelx.NewNopLogger(), func() time.Time { return s.now })
}

func (s *ReconcileSuite) ohlc(minute int, volume int64) domain.OHLC {
	openTime := s.start.Add(time.Duration(minute) * time.Minute)
	return domain.OHLC{Symbol: "HPG", Resolution: "1", OpenTime: openTime, CloseTime: openTime.Add(time.Minute), Volume: volume}
}

func (s *ReconcileSuite) reconcile() error {
	return s.useCase.ReconcileAll(context.Background())
}

func (s *ReconcileSuite) expectReconciledUntil(until time.Time) {
	s.repository.EXPECT().GetReconciledUntil(mock.Anything, "HPG", lightspeed.Resolution1Minute).Return(until, nil).Once()
}

func (s *ReconcileSuite) expectStored(ohlc ...domain.OHLC) {
	s.repository.EXPECT().
		ListOHLC(mock.Anything, "HPG", lightspeed.Resolution1Minute, mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, _ lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
			stored := ohlcStore{}
			for _, o := range ohlc {
				stored[o.OpenTime] = o
			}
			return stored.list(from, to), nil
		}).
		Once()
}

func (s *ReconcileSuite) expectAdvanceTo(until time.Time) {
	s.repository.EXPECT().SaveReconciledUntil(mock.Anything, "HPG", lightspeed.Resolution1Minute, until).Return(nil).Once()
}

func (s *ReconcileSuite) TestFirstRunStoresSettledHistory() {
	s.now = s.now.Truncate(time.Minute)
	var settled []domain.OHLC
	for minute := range 9 { // the last minute may not be settled
		settled = append(settled, s.ohlc(minute, 1000))
	}
	s.expectReconciledUntil(time.Time{})
	s.expectStored()
	s.repository.EXPECT().SaveManyOHLC(mock.Anything, settled).Return(nil).Once()
	s.expectAdvanceTo(s.start.Add(9 * time.Minute))

	s.Require().NoError(s.reconcile())

	s.Empty(s.publisher.updates)
}

func (s *ReconcileSuite) TestRepairsHoleBeforeTheLatestStoredOHLC() {
	corrections := []domain.OHLC{s.ohlc(3, 1000), s.ohlc(4, 1000)}
	s.expectReconciledUntil(s.start.Add(2 * time.Minute))
	s.expectStored(s.ohlc(2, 1000), s.ohlc(4, 700), s.ohlc(5, 1000), s.ohlc(6, 1000), s.ohlc(7, 1000), s.ohlc(8, 1000))
	s.repository.EXPECT().SaveManyOHLC(mock.Anything, corrections).Return(nil).Once()
	s.expectAdvanceTo(s.start.Add(9 * time.Minute))

	s.Require().NoError(s.reconcile())

	s.Equal([]domain.OHLCUpdate{
		{
			OHLC:  corrections[0],
			State: domain.OHLCCorrected,
		},
		{
			OHLC:  corrections[1],
			State: domain.OHLCCorrected,
		},
	}, s.publisher.updates)
}

// The mock fails the test on any call that is not expected, here SaveReconciledUntil.
func (s *ReconcileSuite) TestFailureDoesNotAdvance() {
	for name, fail := range map[string]func(){
		"DNSE unavailable": func() {
			s.history.err = errors.New("unavailable")
		},
		"save failed": func() {
			s.expectStored()
			s.repository.EXPECT().SaveManyOHLC(mock.Anything, mock.Anything).Return(errors.New("unavailable")).Once()
		},
	} {
		s.Run(name, func() {
			s.SetupTest()
			s.expectReconciledUntil(s.start.Add(2 * time.Minute))
			fail()
			s.ErrorContains(s.reconcile(), "reconcile HPG 1")
			s.Empty(s.publisher.updates)
		})
	}
}

func (s *ReconcileSuite) TestSkipsWhenNoPeriodClosed() {
	s.expectReconciledUntil(s.start.Add(9 * time.Minute))
	s.Require().NoError(s.reconcile())
	s.Empty(s.history.requests)
}

func (s *ReconcileSuite) TestNewTradingDayComparesWholeHistory() {
	s.now = s.now.Truncate(time.Minute)
	s.expectReconciledUntil(s.start.Add(-10 * time.Hour))
	s.expectStored()
	s.repository.EXPECT().SaveManyOHLC(mock.Anything, mock.Anything).Return(nil).Once()
	s.expectAdvanceTo(s.start.Add(9 * time.Minute))

	s.Require().NoError(s.reconcile())

	s.Equal([]time.Time{s.now.Add(-24 * time.Hour)}, s.history.requests)
}

func (s *ReconcileSuite) TestSettledUntil() {
	now := time.Date(2026, 12, 16, 8, 0, 30, 0, time.UTC)
	s.Equal(time.Date(2026, 12, 16, 7, 45, 0, 0, time.UTC), settledUntil(now, lightspeed.Resolution15Minutes))
	s.Equal(time.Date(2026, 12, 15, 7, 59, 30, 0, time.UTC), settledUntil(now, lightspeed.Resolution1Day))
}
