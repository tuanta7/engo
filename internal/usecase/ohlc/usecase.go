package ohlc

import (
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type Repository interface {
	GetOHLC(symbol string, resolution lightspeed.Resolution, startTime int64, endTime int64) ([]*domain.OHLC, error)
}

type UseCase struct {
	ohlc Repository
}

func NewUseCase(ohlcRepo Repository) *UseCase {
	return &UseCase{
		ohlc: ohlcRepo,
	}
}
