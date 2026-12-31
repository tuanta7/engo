package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/mocks"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

type backtestRepositories struct {
	ohlc *mocks.BacktestOHLCRepository
	runs *mocks.BacktestRunRepository
}

func newBacktestRepositories(t *testing.T) backtestRepositories {
	return backtestRepositories{
		ohlc: mocks.NewBacktestOHLCRepository(t),
		runs: mocks.NewBacktestRunRepository(t),
	}
}

func (r backtestRepositories) expectOHLC(ohlc ...domain.OHLC) {
	reconciledUntil := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	r.ohlc.EXPECT().GetReconciledUntil(mock.Anything, "HPG", lightspeed.Resolution1Day).Return(reconciledUntil, nil).Once()
	r.ohlc.EXPECT().CountOHLC(mock.Anything, "HPG", lightspeed.Resolution1Day, firstDay, dayAfterLast).Return(int64(len(ohlc)), nil).Once()
	r.ohlc.EXPECT().ListOHLC(mock.Anything, "HPG", lightspeed.Resolution1Day, firstDay, dayAfterLast).Return(ohlc, nil).Once()
}

func (r backtestRepositories) expectOHLCError(err error) {
	r.ohlc.EXPECT().GetReconciledUntil(mock.Anything, mock.Anything, mock.Anything).Return(time.Time{}, err).Once()
}

func (r backtestRepositories) serve(request *http.Request) *httptest.ResponseRecorder {
	logger := otelx.NewNopLogger()
	handler := NewBacktestHandler(backtest.NewUseCase(r.ohlc, r.runs), logger)
	router := NewRouter(logger)
	router.POST("/api/backtests", handler.Create)
	router.GET("/api/backtests/:id", handler.Get)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func (r backtestRepositories) post(body string) *httptest.ResponseRecorder {
	return r.serve(httptest.NewRequest(http.MethodPost, "/api/backtests", strings.NewReader(body)))
}

var (
	firstDay     = time.Date(2026, 1, 1, 0, 0, 0, 0, domain.MarketLocation)
	dayAfterLast = time.Date(2026, 2, 1, 0, 0, 0, 0, domain.MarketLocation)
)

const (
	validBody = `{
		"symbol": " hpg ", "resolution": "1D", "from": "2026-01-01", "to": "2026-01-31", "initialCash": 1000,
		"strategy": {
			"name": "always in",
			"entry": {"left": "close", "op": "gt", "right": 0},
			"risk": {"stopLossPct": 5}
		}
	}`
	bodyWithoutEntry = `{
		"symbol": "HPG", "resolution": "1D", "from": "2026-01-01", "to": "2026-01-31", "initialCash": 1000,
		"strategy": {"name": "no entry", "risk": {"stopLossPct": 5}}
	}`
)

func TestCreateBacktestIncludesTheLastDay(t *testing.T) {
	repositories := newBacktestRepositories(t)
	repositories.expectOHLC(domain.OHLC{
		OpenTime: firstDay,
		Open:     10,
		High:     10,
		Low:      10,
		Close:    10,
	})
	var saved backtest.Run
	repositories.runs.EXPECT().SaveRun(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, run backtest.Run) error {
			saved = run
			return nil
		}).
		Once()

	response := repositories.post(validBody)

	require.Equal(t, http.StatusCreated, response.Code, response.Body.String())
	require.Equal(t, "HPG", saved.Request.Symbol)
	require.Equal(t, firstDay, saved.Request.From)
	require.Equal(t, dayAfterLast, saved.Request.To)
	require.Equal(t, backtest.DefaultCosts(), saved.Request.Costs)
}

func TestGetUnknownBacktest(t *testing.T) {
	repositories := newBacktestRepositories(t)
	repositories.runs.EXPECT().GetRun(mock.Anything, "unknown").Return(backtest.Run{}, backtest.ErrNotFound).Once()

	response := repositories.serve(httptest.NewRequest(http.MethodGet, "/api/backtests/unknown", nil))

	require.Equal(t, http.StatusNotFound, response.Code)
}

func TestCreateBacktestErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		body     string
		expect   func(backtestRepositories)
		want     int
		contains string
	}{
		"malformed JSON": {
			body:     `{`,
			want:     http.StatusBadRequest,
			contains: "invalid JSON",
		},
		"unknown field": {
			body:     `{"symbl":"HPG"}`,
			want:     http.StatusBadRequest,
			contains: "symbl",
		},
		"bad operand": {
			body:     `{"strategy":{"entry":{"left":true}}}`,
			want:     http.StatusBadRequest,
			contains: "operand",
		},
		"bad date": {
			body:     `{"from":"01/02/2026","to":"2026-01-31"}`,
			want:     http.StatusUnprocessableEntity,
			contains: `"path":"from"`,
		},
		"invalid field": {
			body:     bodyWithoutEntry,
			want:     http.StatusUnprocessableEntity,
			contains: "strategy.entry",
		},
		"no data": {
			body: validBody,
			expect: func(r backtestRepositories) {
				r.expectOHLC()
			},
			want:     http.StatusUnprocessableEntity,
			contains: "no reconciled OHLC",
		},
		"timeout": {
			body: validBody,
			expect: func(r backtestRepositories) {
				r.expectOHLCError(context.DeadlineExceeded)
			},
			want:     http.StatusServiceUnavailable,
			contains: "too long",
		},
		"internal": {
			body: validBody,
			expect: func(r backtestRepositories) {
				r.expectOHLCError(errors.New("mongo password leaked"))
			},
			want:     http.StatusInternalServerError,
			contains: "internal server error",
		},
	} {
		t.Run(name, func(t *testing.T) {
			repositories := newBacktestRepositories(t)
			if tc.expect != nil {
				tc.expect(repositories)
			}
			response := repositories.post(tc.body)
			require.Equal(t, tc.want, response.Code)
			require.Contains(t, response.Body.String(), tc.contains)
			require.NotContains(t, response.Body.String(), "password")
		})
	}
}
