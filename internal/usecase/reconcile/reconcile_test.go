package reconcile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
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

type fakeRepository struct {
	stored          ohlcStore
	reconciledUntil time.Time
	saveErr         error
}

func (r *fakeRepository) ListOHLC(_ context.Context, _ string, _ lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
	return r.stored.list(from, to), nil
}

func (r *fakeRepository) SaveManyOHLC(_ context.Context, ohlc []domain.OHLC) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	for _, o := range ohlc {
		r.stored[o.OpenTime] = o
	}
	return nil
}

func (r *fakeRepository) GetReconciledUntil(context.Context, string, lightspeed.Resolution) (time.Time, error) {
	return r.reconciledUntil, nil
}

func (r *fakeRepository) SaveReconciledUntil(_ context.Context, _ string, _ lightspeed.Resolution, until time.Time) error {
	r.reconciledUntil = until
	return nil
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
	repository *fakeRepository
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
	s.repository = &fakeRepository{stored: ohlcStore{}}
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

func (s *ReconcileSuite) TestFirstRunStoresSettledHistory() {
	s.now = s.now.Truncate(time.Minute)
	s.Require().NoError(s.reconcile())

	s.Len(s.repository.stored, 9)
	s.Equal(s.start.Add(9*time.Minute), s.repository.reconciledUntil, "the last minute may not be settled")
	s.Empty(s.publisher.updates)
}

func (s *ReconcileSuite) TestRepairsHoleBeforeTheLatestStoredOHLC() {
	s.repository.reconciledUntil = s.start.Add(2 * time.Minute)
	for _, o := range []domain.OHLC{s.ohlc(2, 1000), s.ohlc(4, 700), s.ohlc(5, 1000), s.ohlc(6, 1000), s.ohlc(7, 1000), s.ohlc(8, 1000)} {
		s.repository.stored[o.OpenTime] = o
	}

	s.Require().NoError(s.reconcile())

	s.Equal([]domain.OHLCUpdate{
		{OHLC: s.ohlc(3, 1000), State: domain.OHLCCorrected},
		{OHLC: s.ohlc(4, 1000), State: domain.OHLCCorrected},
	}, s.publisher.updates)
	s.Equal(s.ohlc(4, 1000), s.repository.stored[s.start.Add(4*time.Minute)])
}

func (s *ReconcileSuite) TestFailureDoesNotAdvance() {
	before := s.start.Add(2 * time.Minute)
	for name, fail := range map[string]func(){
		"DNSE unavailable": func() { s.history.err = errors.New("unavailable") },
		"save failed":      func() { s.repository.saveErr = errors.New("unavailable") },
	} {
		s.Run(name, func() {
			s.SetupTest()
			s.repository.reconciledUntil = before
			fail()
			s.ErrorContains(s.reconcile(), "reconcile HPG 1")
			s.Equal(before, s.repository.reconciledUntil)
			s.Empty(s.publisher.updates)
		})
	}
}

func (s *ReconcileSuite) TestSkipsWhenNoPeriodClosed() {
	s.Require().NoError(s.reconcile())
	s.now = s.now.Add(10 * time.Second)
	s.Require().NoError(s.reconcile())
	s.Len(s.history.requests, 1)
}

func (s *ReconcileSuite) TestNewTradingDayComparesWholeHistory() {
	s.repository.reconciledUntil = s.start.Add(-10 * time.Hour)
	s.Require().NoError(s.reconcile())
	s.Equal([]time.Time{s.now.Add(-24 * time.Hour)}, s.history.requests)
}

func (s *ReconcileSuite) TestSettledUntil() {
	now := time.Date(2026, 12, 16, 8, 0, 30, 0, time.UTC)
	s.Equal(time.Date(2026, 12, 16, 7, 45, 0, 0, time.UTC), settledUntil(now, lightspeed.Resolution15Minutes))
	s.Equal(time.Date(2026, 12, 15, 7, 59, 30, 0, time.UTC), settledUntil(now, lightspeed.Resolution1Day))
}
