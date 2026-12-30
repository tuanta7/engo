package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/otelx"
)

type fakeBacktests struct {
	request backtest.Request
	err     error
}

func (f *fakeBacktests) Run(_ context.Context, r backtest.Request) (backtest.Run, error) {
	f.request = r
	return backtest.Run{ID: "1"}, f.err
}
func (f *fakeBacktests) GetRun(context.Context, string) (backtest.Run, error) {
	return backtest.Run{}, f.err
}
func (f *fakeBacktests) ListRecentRuns(context.Context) ([]backtest.Run, error) { return nil, f.err }

func post(backtests *fakeBacktests, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/backtests", strings.NewReader(body))
	NewBacktestHandler(backtests, otelx.NewNopLogger()).Create(recorder, request)
	return recorder
}

const validBody = `{"symbol":" hpg ","resolution":"1D","from":"2026-01-01","to":"2026-01-31","initialCash":1000}`

func TestCreateBacktestIncludesTheLastDay(t *testing.T) {
	backtests := &fakeBacktests{}

	require.Equal(t, http.StatusCreated, post(backtests, validBody).Code)

	require.Equal(t, "HPG", backtests.request.Symbol)
	require.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, domain.MarketLocation), backtests.request.From)
	require.Equal(t, time.Date(2026, 2, 1, 0, 0, 0, 0, domain.MarketLocation), backtests.request.To)
	require.Equal(t, backtest.DefaultCosts(), backtests.request.Costs)
}

func TestCreateBacktestErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		body     string
		err      error
		want     int
		contains string
	}{
		"malformed JSON": {`{`, nil, http.StatusBadRequest, "invalid JSON"},
		"unknown field":  {`{"symbl":"HPG"}`, nil, http.StatusBadRequest, "symbl"},
		"bad operand":    {`{"strategy":{"entry":{"left":true}}}`, nil, http.StatusBadRequest, "operand"},
		"bad date":       {`{"from":"01/02/2026","to":"2026-01-31"}`, nil, http.StatusUnprocessableEntity, `"path":"from"`},
		"invalid field":  {validBody, strategy.ValidationError{{Path: "strategy.entry", Message: "is required"}}, http.StatusUnprocessableEntity, "strategy.entry"},
		"no data":        {validBody, backtest.ErrNoData, http.StatusUnprocessableEntity, "no reconciled OHLC"},
		"timeout":        {validBody, context.DeadlineExceeded, http.StatusServiceUnavailable, "too long"},
		"internal":       {validBody, errors.New("mongo password leaked"), http.StatusInternalServerError, "internal server error"},
	} {
		t.Run(name, func(t *testing.T) {
			response := post(&fakeBacktests{err: tc.err}, tc.body)
			require.Equal(t, tc.want, response.Code)
			require.Contains(t, response.Body.String(), tc.contains)
			require.NotContains(t, response.Body.String(), "password")
		})
	}
}
