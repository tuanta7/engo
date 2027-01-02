package history

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/mocks"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

func TestListRecentOHLCRejectsInvalidRequests(t *testing.T) {
	for name, tc := range map[string]struct {
		symbol string
		limit  int
		want   error
	}{
		"missing symbol": {
			limit: 1,
			want:  ErrSymbolRequired,
		},
		"limit too low": {
			symbol: "HPG",
			limit:  0,
			want:   ErrLimitOutOfRange,
		},
		"limit too high": {
			symbol: "HPG",
			limit:  maxLimit + 1,
			want:   ErrLimitOutOfRange,
		},
	} {
		t.Run(name, func(t *testing.T) {
			useCase := NewUseCase(mocks.NewHistoryRepository(t))
			_, err := useCase.ListRecentOHLC(context.Background(), tc.symbol, lightspeed.Resolution1Minute, tc.limit)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestListRecentOHLCAcceptsBothLimitBounds(t *testing.T) {
	stored := []domain.OHLC{
		{
			Symbol: "HPG",
		},
	}
	for _, limit := range []int{1, maxLimit} {
		repository := mocks.NewHistoryRepository(t)
		repository.EXPECT().
			ListRecentOHLC(mock.Anything, "HPG", lightspeed.Resolution1Minute, limit).
			Return(stored, nil).
			Once()

		got, err := NewUseCase(repository).ListRecentOHLC(context.Background(), "HPG", lightspeed.Resolution1Minute, limit)
		require.NoError(t, err)
		require.Equal(t, stored, got)
	}
}
