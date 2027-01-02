package backtest_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/internal/mocks"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

var from = time.Date(2026, 3, 2, 0, 0, 0, 0, domain.MarketLocation)

func dailyOHLC(from time.Time, days int) []domain.OHLC {
	ohlc := make([]domain.OHLC, days)
	for day := range ohlc {
		ohlc[day] = domain.OHLC{
			OpenTime: from.AddDate(0, 0, day),
			Open:     10,
			High:     10,
			Low:      10,
			Close:    10,
		}
	}
	return ohlc
}

func validRequest() backtest.Request {
	return backtest.Request{
		Symbol:      "HPG",
		Resolution:  lightspeed.Resolution1Day,
		From:        from,
		To:          from.AddDate(0, 0, 10),
		InitialCash: 10_000_000,
		Costs:       backtest.DefaultCosts(),
		Strategy: strategy.Definition{
			Name: "always in",
			Entry: &strategy.Condition{
				Left: &strategy.Operand{
					Reference: "close",
				},
				Operator: strategy.GreaterThan,
				Right:    &strategy.Operand{},
			},
			Risk: strategy.Risk{
				StopLossPct: 5,
			},
		},
	}
}

func TestRunUsesOnlyReconciledData(t *testing.T) {
	reconciledUntil := from.AddDate(0, 0, 4)
	ohlc := mocks.NewBacktestOHLCRepository(t)
	ohlc.EXPECT().GetReconciledUntil(mock.Anything, "HPG", lightspeed.Resolution1Day).Return(reconciledUntil, nil)
	ohlc.EXPECT().CountOHLC(mock.Anything, "HPG", lightspeed.Resolution1Day, from, reconciledUntil).Return(4, nil)
	ohlc.EXPECT().ListOHLC(mock.Anything, "HPG", lightspeed.Resolution1Day, from, reconciledUntil).Return(dailyOHLC(from, 4), nil)
	var saved backtest.Run
	runs := mocks.NewBacktestRunRepository(t)
	runs.EXPECT().SaveRun(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, run backtest.Run) error {
			saved = run
			return nil
		}).
		Once()

	run, err := backtest.NewUseCase(ohlc, runs).Run(context.Background(), validRequest())

	require.NoError(t, err)
	require.Equal(t, 4, run.OHLCCount)
	require.Equal(t, from.AddDate(0, 0, 3), run.LastOpenTime)
	require.Equal(t, run, saved)
}

func TestRunRejectsNeverReconciledSeries(t *testing.T) {
	neverReconciled := time.Time{}
	ohlc := mocks.NewBacktestOHLCRepository(t)
	ohlc.EXPECT().GetReconciledUntil(mock.Anything, mock.Anything, mock.Anything).Return(neverReconciled, nil)
	ohlc.EXPECT().CountOHLC(mock.Anything, mock.Anything, mock.Anything, from, neverReconciled).Return(0, nil)
	ohlc.EXPECT().ListOHLC(mock.Anything, mock.Anything, mock.Anything, from, neverReconciled).Return(nil, nil)

	_, err := backtest.NewUseCase(ohlc, mocks.NewBacktestRunRepository(t)).Run(context.Background(), validRequest())

	require.ErrorIs(t, err, backtest.ErrNoData)
}

func TestRunRejectsTooMuchDataWithoutLoadingIt(t *testing.T) {
	ohlc := mocks.NewBacktestOHLCRepository(t)
	ohlc.EXPECT().GetReconciledUntil(mock.Anything, mock.Anything, mock.Anything).Return(from.AddDate(1, 0, 0), nil)
	ohlc.EXPECT().CountOHLC(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(backtest.MaxOHLC+1, nil)

	_, err := backtest.NewUseCase(ohlc, mocks.NewBacktestRunRepository(t)).Run(context.Background(), validRequest())

	require.ErrorIs(t, err, backtest.ErrTooMuchData)
}

func TestRunReportsEveryInvalidField(t *testing.T) {
	request := validRequest()
	request.Symbol, request.InitialCash, request.Costs.FeePct = "", 0, 50
	request.To = request.From
	request.Strategy.Entry = nil

	_, err := backtest.NewUseCase(mocks.NewBacktestOHLCRepository(t), mocks.NewBacktestRunRepository(t)).Run(context.Background(), request)

	var invalid strategy.ValidationError
	require.ErrorAs(t, err, &invalid)
	var paths []string
	for _, field := range invalid {
		paths = append(paths, field.Path)
	}
	require.ElementsMatch(t, []string{"symbol", "to", "initialCash", "costs.feePct", "strategy.entry"}, paths)
}
