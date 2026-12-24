package ohlc

import (
	"context"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

type Repository interface {
	// SaveOHLC and SaveManyOHLC upsert by symbol, resolution and open time.
	SaveOHLC(ctx context.Context, candle domain.OHLC) error
	SaveManyOHLC(ctx context.Context, candles []domain.OHLC) error

	// GetLatestOHLC returns the stored OHLC with the latest open time, and false when there is none.
	GetLatestOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution) (domain.OHLC, bool, error)
	GetOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, startTime, endTime int64) ([]*domain.OHLC, error)
}

type DataSource interface {
	GetOHLC(ctx context.Context, params rest.GetOHLCParams) (*rest.GetOHLCResult, error)
}

type UseCase struct {
	ohlc   Repository
	source DataSource
}

func NewUseCase(ohlcRepo Repository, source DataSource) *UseCase {
	return &UseCase{
		ohlc:   ohlcRepo,
		source: source,
	}
}
