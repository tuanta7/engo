package ohlc

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

type seriesKey struct {
	symbol     string
	resolution string
}

// memoryRepository stores OHLC like the Mongo repository: one per period.
type memoryRepository struct {
	series  map[seriesKey]map[time.Time]domain.OHLC
	saveErr error
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{series: make(map[seriesKey]map[time.Time]domain.OHLC)}
}

func (r *memoryRepository) SaveOHLC(_ context.Context, c domain.OHLC) error {
	return r.SaveManyOHLC(context.Background(), []domain.OHLC{c})
}

func (r *memoryRepository) SaveManyOHLC(_ context.Context, candles []domain.OHLC) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	for _, c := range candles {
		key := seriesKey{c.Symbol, c.Resolution}
		if r.series[key] == nil {
			r.series[key] = make(map[time.Time]domain.OHLC)
		}
		r.series[key][c.OpenTime] = c
	}
	return nil
}

func (r *memoryRepository) GetOHLC(context.Context, string, lightspeed.Resolution, int64, int64) ([]*domain.OHLC, error) {
	return nil, errors.New("not used")
}

func (r *memoryRepository) LatestOHLC(_ context.Context, symbol string, res lightspeed.Resolution) (domain.OHLC, bool, error) {
	all := r.list(symbol, string(res))
	if len(all) == 0 {
		return domain.OHLC{}, false, nil
	}
	return all[len(all)-1], true, nil
}

// list returns a series oldest first.
func (r *memoryRepository) list(symbol, res string) []domain.OHLC {
	var out []domain.OHLC
	for _, c := range r.series[seriesKey{symbol, res}] {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b domain.OHLC) int { return a.OpenTime.Compare(b.OpenTime) })
	return out
}

// fakeHistory returns one OHLC for every period that opens within the
// requested range, both ends included, the way an inclusive "to" would.
type fakeHistory struct {
	requests []rest.GetOHLCParams
	volume   int64
	offset   time.Duration // shifts every open time, to fake misaligned data
	failFor  string        // symbol whose requests fail
}

func (h *fakeHistory) GetOHLC(_ context.Context, p rest.GetOHLCParams) (*rest.GetOHLCResult, error) {
	h.requests = append(h.requests, p)
	if p.Symbol == h.failFor {
		return nil, errors.New("DNSE unavailable")
	}

	d := p.Resolution.Duration()
	var out []lightspeed.OHLC
	for t := p.From.Truncate(d); !t.After(p.To); t = t.Add(d) {
		if t.Before(p.From) {
			continue
		}
		out = append(out, lightspeed.OHLC{
			Symbol:     p.Symbol,
			Resolution: p.Resolution,
			Time:       t.Add(h.offset).Unix(),
			Open:       24, High: 25, Low: 23, Close: 24.5,
			Volume: lightspeed.Int64(h.volume),
		})
	}
	return &rest.GetOHLCResult{OHLC: out}, nil
}

type BackfillSuite struct {
	suite.Suite
	ctx     context.Context
	repo    *memoryRepository
	history *fakeHistory
	uc      *UseCase
	now     time.Time
}

func TestBackfillSuite(t *testing.T) {
	suite.Run(t, new(BackfillSuite))
}

func (s *BackfillSuite) SetupTest() {
	s.ctx = context.Background()
	s.repo = newMemoryRepository()
	s.history = &fakeHistory{volume: 1000}
	s.uc = NewUseCase(s.repo, s.history)
	s.now = time.Date(2026, 12, 16, 3, 10, 30, 0, time.UTC) // 10:10:30 in Vietnam
}

func (s *BackfillSuite) request(lookback time.Duration, symbols ...string) BackfillRequest {
	return BackfillRequest{
		Symbols:     symbols,
		Resolutions: []lightspeed.Resolution{lightspeed.Resolution5Minutes},
		Lookback:    lookback,
		Now:         s.now,
	}
}

func (s *BackfillSuite) TestEmptyStoreStartsAtLookback() {
	saved, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))
	s.Require().NoError(err)

	got := s.repo.list("HPG", "5")
	s.Require().NotEmpty(got)
	s.Equal(time.Date(2026, 12, 16, 2, 15, 0, 0, time.UTC), got[0].OpenTime, "first full period after now-1h")
	s.Equal(time.Date(2026, 12, 16, 3, 5, 0, 0, time.UTC), got[len(got)-1].OpenTime, "last period closed before now")
	s.Len(got, 11)
	s.Equal(11, saved)

	c := got[0]
	s.Equal(c.OpenTime.Add(5*time.Minute), c.CloseTime)
	s.Equal(int64(1000), c.Volume)
	s.Equal(24.5, c.Close)
}

func (s *BackfillSuite) TestLivePeriodIsNotStored() {
	_, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))
	s.Require().NoError(err)

	for _, c := range s.repo.list("HPG", "5") {
		s.False(c.CloseTime.After(s.now), "period %s is still live", c.OpenTime)
	}
}

func (s *BackfillSuite) TestResumesFromLatestStoredAndReplacesIt() {
	partial := domain.OHLC{
		Symbol: "HPG", Resolution: "5",
		OpenTime:  time.Date(2026, 12, 16, 2, 50, 0, 0, time.UTC),
		CloseTime: time.Date(2026, 12, 16, 2, 55, 0, 0, time.UTC),
		Volume:    10, // saved after an outage, trades missing
	}
	s.Require().NoError(s.repo.SaveOHLC(s.ctx, partial))

	saved, err := s.uc.Backfill(s.ctx, s.request(24*time.Hour, "HPG"))
	s.Require().NoError(err)

	s.Require().Len(s.history.requests, 1)
	s.Equal(partial.OpenTime, s.history.requests[0].From, "lookback is ignored once data exists")

	got := s.repo.list("HPG", "5")
	s.Len(got, 4) // 02:50 (replaced), 02:55, 03:00, 03:05
	s.Equal(4, saved)
	s.Equal(partial.OpenTime, got[0].OpenTime)
	s.Equal(int64(1000), got[0].Volume, "the partial OHLC is replaced by DNSE's")
}

func (s *BackfillSuite) TestUpToDateSeriesOnlyRefetchesLatest() {
	_, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))
	s.Require().NoError(err)
	s.history.requests = nil

	saved, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))
	s.Require().NoError(err)
	s.Equal(1, saved)
	s.Len(s.history.requests, 1)
	s.Len(s.repo.list("HPG", "5"), 11, "running again adds no duplicates")
}

func (s *BackfillSuite) TestSplitsLongRangesIntoWindows() {
	req := s.request(3*24*time.Hour, "HPG")
	req.Resolutions = []lightspeed.Resolution{lightspeed.Resolution1Minute}

	saved, err := s.uc.Backfill(s.ctx, req)
	s.Require().NoError(err)

	window := backfillBarsPerRequest * time.Minute
	s.Require().Len(s.history.requests, 5) // 4320 minutes in windows of 1000
	for i, p := range s.history.requests {
		if i > 0 {
			s.Equal(s.history.requests[i-1].To, p.From, "windows are contiguous")
		}
		s.LessOrEqual(p.To.Sub(p.From), window)
	}
	s.Equal(s.now, s.history.requests[4].To)

	got := s.repo.list("HPG", "1")
	s.Equal(saved, len(got), "inclusive window edges are not saved twice")
	for i := 1; i < len(got); i++ {
		s.Equal(time.Minute, got[i].OpenTime.Sub(got[i-1].OpenTime), "no gaps")
	}
}

func (s *BackfillSuite) TestMisalignedDataFailsTheSeries() {
	s.history.offset = 2 * time.Minute

	_, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))

	s.ErrorContains(err, "backfill HPG 5")
	s.ErrorContains(err, "not aligned")
	s.Empty(s.repo.list("HPG", "5"))
}

func (s *BackfillSuite) TestDailyIsNotCheckedForAlignment() {
	s.history.offset = -7 * time.Hour // midnight in Vietnam
	req := s.request(10*24*time.Hour, "HPG")
	req.Resolutions = []lightspeed.Resolution{lightspeed.Resolution1Day}

	saved, err := s.uc.Backfill(s.ctx, req)
	s.Require().NoError(err)
	s.Positive(saved)
}

func (s *BackfillSuite) TestFailingSeriesDoesNotStopOthers() {
	s.history.failFor = "VNM"

	saved, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG", "VNM", "FPT"))

	s.ErrorContains(err, "backfill VNM 5")
	s.ErrorContains(err, "DNSE unavailable")
	s.NotContains(err.Error(), "HPG")
	s.Equal(22, saved)
	s.Len(s.repo.list("HPG", "5"), 11)
	s.Len(s.repo.list("FPT", "5"), 11)
}

func (s *BackfillSuite) TestSaveError() {
	s.repo.saveErr = errors.New("mongo down")

	saved, err := s.uc.Backfill(s.ctx, s.request(time.Hour, "HPG"))

	s.Zero(saved)
	s.ErrorContains(err, "mongo down")
}

func (s *BackfillSuite) TestCancelledContextStops() {
	ctx, cancel := context.WithCancel(s.ctx)
	cancel()

	_, err := s.uc.Backfill(ctx, s.request(time.Hour, "HPG", "VNM"))

	s.ErrorIs(err, context.Canceled)
	s.Len(s.history.requests, 1, "no series after the first")
}

func (s *BackfillSuite) TestInvalidRequest() {
	valid := s.request(time.Hour, "HPG")
	for name, mutate := range map[string]func(*BackfillRequest){
		"no symbols":         func(r *BackfillRequest) { r.Symbols = nil },
		"no resolutions":     func(r *BackfillRequest) { r.Resolutions = nil },
		"invalid resolution": func(r *BackfillRequest) { r.Resolutions = []lightspeed.Resolution{"2"} },
		"no lookback":        func(r *BackfillRequest) { r.Lookback = 0 },
		"no now":             func(r *BackfillRequest) { r.Now = time.Time{} },
	} {
		s.Run(name, func() {
			req := valid
			mutate(&req)
			_, err := s.uc.Backfill(s.ctx, req)
			s.Error(err)
			s.Empty(s.history.requests)
		})
	}
}
