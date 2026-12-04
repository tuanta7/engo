package ohlc

import (
	"context"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type Repository interface {
	GetOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, startTime, endTime int64) ([]*domain.OHLC, error)
	SaveOHLC(ctx context.Context, candle domain.OHLC) error
}

type UseCase struct {
	ohlc Repository
}

func NewUseCase(ohlcRepo Repository) *UseCase {
	return &UseCase{
		ohlc: ohlcRepo,
	}
}
