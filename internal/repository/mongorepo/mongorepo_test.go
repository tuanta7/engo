package mongorepo

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/tuanta7/engo/internal/domain"
	domainbacktest "github.com/tuanta7/engo/internal/domain/backtest"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/internal/testservices"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

var openTime = time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)

type MongoSuite struct {
	suite.Suite
	ctx       context.Context
	ohlc      *OHLCRepository
	backtests *BacktestRepository
}

func TestMongoSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}
	suite.Run(t, new(MongoSuite))
}

func (s *MongoSuite) SetupSuite() {
	s.ctx = context.Background()
	database := testservices.NewMongoDatabase(s.T())
	s.ohlc, s.backtests = NewOHLCRepository(database), NewBacktestRepository(database)
	s.Require().NoError(s.ohlc.EnsureIndexes(s.ctx))
	s.Require().NoError(s.backtests.EnsureIndexes(s.ctx))
}

func minute(symbol string, n int, volume int64) domain.OHLC {
	open := openTime.Add(time.Duration(n) * time.Minute)
	return domain.OHLC{Symbol: symbol, Resolution: "1", OpenTime: open, CloseTime: open.Add(time.Minute), Volume: volume}
}

func (s *MongoSuite) TestSavingAgainReplaces() {
	s.Require().NoError(s.ohlc.SaveManyOHLC(s.ctx, []domain.OHLC{minute("HPG", 0, 1), minute("HPG", 1, 2), minute("HPG", 2, 3)}))
	s.Require().NoError(s.ohlc.SaveManyOHLC(s.ctx, []domain.OHLC{minute("HPG", 1, 20)}))

	inRange, err := s.ohlc.ListOHLC(s.ctx, "HPG", "1", openTime, openTime.Add(2*time.Minute))
	s.Require().NoError(err)
	s.Equal([]domain.OHLC{minute("HPG", 0, 1), minute("HPG", 1, 20)}, inRange)

	recent, err := s.ohlc.ListRecentOHLC(s.ctx, "HPG", "1", 2)
	s.Require().NoError(err)
	s.Equal([]domain.OHLC{minute("HPG", 1, 20), minute("HPG", 2, 3)}, recent)

	count, err := s.ohlc.CountOHLC(s.ctx, "HPG", "1", openTime, openTime.Add(time.Hour))
	s.Require().NoError(err)
	s.Equal(int64(3), count)
}

func (s *MongoSuite) TestReconciledUntil() {
	until, err := s.ohlc.GetReconciledUntil(s.ctx, "HPG", lightspeed.Resolution1Minute)
	s.Require().NoError(err)
	s.True(until.IsZero())

	for _, want := range []time.Time{openTime, openTime.Add(time.Minute)} {
		s.Require().NoError(s.ohlc.SaveReconciledUntil(s.ctx, "HPG", lightspeed.Resolution1Minute, want))
		until, err = s.ohlc.GetReconciledUntil(s.ctx, "HPG", lightspeed.Resolution1Minute)
		s.Require().NoError(err)
		s.Equal(want, until)
	}
}

func (s *MongoSuite) TestBacktestSurvivesStorage() {
	sharpe := 1.5
	run := backtest.Run{
		ID: "run-1", CreatedAt: openTime,
		Request: backtest.Request{
			Symbol: "HPG", Resolution: "1D", From: openTime, To: openTime, InitialCash: 1,
			Strategy: strategy.Definition{
				Name:       "nested",
				Indicators: map[string]strategy.IndicatorDefinition{"rsi": {Type: "rsi", Params: map[string]float64{"period": 14}}},
				Entry: &strategy.Condition{All: []strategy.Condition{
					{Left: &strategy.Operand{Reference: "rsi.value"}, Operator: strategy.LessThan, Right: &strategy.Operand{Value: 30}},
				}},
			},
		},
		FirstOpenTime: openTime, LastOpenTime: openTime, OHLCCount: 1,
		Result: domainbacktest.Result{
			Metrics:   domainbacktest.Metrics{SharpeRatio: &sharpe},
			Positions: []domainbacktest.Position{{EntryTime: openTime, ExitTime: openTime, ExitReason: domainbacktest.ExitSignal}},
			Equity:    []domainbacktest.DailyEquity{{Day: openTime, Equity: 5}},
		},
	}
	s.Require().NoError(s.backtests.SaveRun(s.ctx, run))

	got, err := s.backtests.GetRun(s.ctx, "run-1")
	s.Require().NoError(err)
	wantJSON, gotJSON := toJSON(s, run), toJSON(s, got)
	s.JSONEq(wantJSON, gotJSON)

	recent, err := s.backtests.ListRecentRuns(s.ctx, 10)
	s.Require().NoError(err)
	s.Require().Len(recent, 1)
	s.Empty(recent[0].Result.Equity)
	s.Equal(&sharpe, recent[0].Result.Metrics.SharpeRatio)

	_, err = s.backtests.GetRun(s.ctx, "unknown")
	s.ErrorIs(err, backtest.ErrNotFound)
}

func toJSON(s *MongoSuite, v any) string {
	encoded, err := json.Marshal(v)
	s.Require().NoError(err)
	return string(encoded)
}
