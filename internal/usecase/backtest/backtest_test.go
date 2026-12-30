package backtest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

var from = time.Date(2026, 3, 2, 0, 0, 0, 0, domain.MarketLocation)

type fakeOHLC struct {
	reconciledUntil time.Time
	count           int64
}

func (f fakeOHLC) ListOHLC(_ context.Context, _ string, _ lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
	var ohlc []domain.OHLC
	for t := from; t.Before(to); t = t.AddDate(0, 0, 1) {
		ohlc = append(ohlc, domain.OHLC{OpenTime: t, Open: 10, High: 10, Low: 10, Close: 10})
	}
	return ohlc, nil
}

func (f fakeOHLC) CountOHLC(context.Context, string, lightspeed.Resolution, time.Time, time.Time) (int64, error) {
	return f.count, nil
}

func (f fakeOHLC) GetReconciledUntil(context.Context, string, lightspeed.Resolution) (time.Time, error) {
	return f.reconciledUntil, nil
}

type fakeRuns struct{ saved []Run }

func (f *fakeRuns) SaveRun(_ context.Context, run Run) error {
	f.saved = append(f.saved, run)
	return nil
}
func (f *fakeRuns) GetRun(context.Context, string) (Run, error)        { return Run{}, ErrNotFound }
func (f *fakeRuns) ListRecentRuns(context.Context, int) ([]Run, error) { return f.saved, nil }

func validRequest() Request {
	return Request{
		Symbol: "HPG", Resolution: lightspeed.Resolution1Day, From: from, To: from.AddDate(0, 0, 10),
		InitialCash: 10_000_000, Costs: DefaultCosts(),
		Strategy: strategy.Definition{
			Name:  "always in",
			Entry: &strategy.Condition{Left: &strategy.Operand{Reference: "close"}, Operator: strategy.GreaterThan, Right: &strategy.Operand{}},
			Risk:  strategy.Risk{StopLossPct: 5},
		},
	}
}

func TestRunUsesOnlyReconciledData(t *testing.T) {
	runs := &fakeRuns{}
	run, err := NewUseCase(fakeOHLC{reconciledUntil: from.AddDate(0, 0, 4)}, runs).Run(context.Background(), validRequest())

	require.NoError(t, err)
	require.Equal(t, 4, run.OHLCCount)
	require.Equal(t, from.AddDate(0, 0, 3), run.LastOpenTime)
	require.Equal(t, []Run{run}, runs.saved)
}

func TestRunRejectsUnusableRanges(t *testing.T) {
	_, err := NewUseCase(fakeOHLC{}, &fakeRuns{}).Run(context.Background(), validRequest())
	require.ErrorIs(t, err, ErrNoData, "never reconciled")

	_, err = NewUseCase(fakeOHLC{reconciledUntil: from.AddDate(1, 0, 0), count: maxOHLC + 1}, &fakeRuns{}).Run(context.Background(), validRequest())
	require.ErrorIs(t, err, ErrTooMuchData)
}

func TestRunReportsEveryInvalidField(t *testing.T) {
	request := validRequest()
	request.Symbol, request.InitialCash, request.Costs.FeePct = "", 0, 50
	request.To = request.From
	request.Strategy.Entry = nil

	_, err := NewUseCase(fakeOHLC{}, &fakeRuns{}).Run(context.Background(), request)

	var invalid strategy.ValidationError
	require.ErrorAs(t, err, &invalid)
	var paths []string
	for _, field := range invalid {
		paths = append(paths, field.Path)
	}
	require.ElementsMatch(t, []string{"symbol", "to", "initialCash", "costs.feePct", "strategy.entry"}, paths)
}
