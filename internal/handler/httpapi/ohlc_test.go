package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/mocks"
	"github.com/tuanta7/engo/internal/usecase/history"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

func getOHLC(repository history.Repository, query string) *httptest.ResponseRecorder {
	logger := otelx.NewNopLogger()
	router := NewRouter(logger)
	router.GET("/api/ohlc", NewOHLCHandler(history.NewUseCase(repository), logger).GetHistory)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ohlc?"+query, nil))
	return recorder
}

func TestGetHistoryNormalizesSymbolAndFillsDefaults(t *testing.T) {
	repository := mocks.NewHistoryRepository(t)
	repository.EXPECT().
		ListRecentOHLC(mock.Anything, "HPG", lightspeed.Resolution1Minute, history.DefaultLimit).
		Return([]domain.OHLC{}, nil).
		Once()

	response := getOHLC(repository, "symbol=%20hpg")

	require.Equal(t, http.StatusOK, response.Code)
	require.JSONEq(t, `[]`, response.Body.String())
}

func TestGetHistoryRejectsInvalidQueries(t *testing.T) {
	for name, tc := range map[string]struct {
		query    string
		contains string
	}{
		"bad resolution": {
			query:    "symbol=HPG&resolution=7",
			contains: "invalid resolution",
		},
		"limit is not a number": {
			query:    "symbol=HPG&limit=ten",
			contains: "limit must be between",
		},
		"limit out of range": {
			query:    "symbol=HPG&limit=0",
			contains: "limit must be between",
		},
		"missing symbol": {
			contains: "symbol is required",
		},
	} {
		t.Run(name, func(t *testing.T) {
			response := getOHLC(mocks.NewHistoryRepository(t), tc.query)
			require.Equal(t, http.StatusBadRequest, response.Code)
			require.Contains(t, response.Body.String(), tc.contains)
		})
	}
}

func TestGetHistoryHidesInternalErrors(t *testing.T) {
	repository := mocks.NewHistoryRepository(t)
	repository.EXPECT().
		ListRecentOHLC(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, errors.New("mongo password leaked")).
		Once()

	response := getOHLC(repository, "symbol=HPG")

	require.Equal(t, http.StatusInternalServerError, response.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, response.Body.String())
}
