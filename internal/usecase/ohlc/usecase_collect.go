package ohlc

import (
	"context"
	"fmt"

	"github.com/tuanta7/engo/internal/domain"
)

func (u *UseCase) SaveOHLC(ctx context.Context, candle domain.OHLC) error {
	if err := u.ohlc.SaveOHLC(ctx, candle); err != nil {
		return fmt.Errorf("save OHLC candle: %w", err)
	}
	return nil
}
