// Package history reads the stored OHLC that charts are drawn from.
package history

import (
	"context"
	"errors"
	"fmt"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

const (
	DefaultLimit = 1000
	maxLimit     = 5000
)

var (
	ErrSymbolRequired  = errors.New("symbol is required")
	ErrLimitOutOfRange = fmt.Errorf("limit must be between 1 and %d", maxLimit)
)

type Repository interface {
	ListSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error)
	// ListRecentOHLC returns the latest limit periods, oldest first.
	ListRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error)
}

type UseCase struct {
	repository Repository
}

func NewUseCase(repository Repository) *UseCase {
	return &UseCase{
		repository: repository,
	}
}

// ListSymbols returns the symbols that have OHLC of resolution.
func (u *UseCase) ListSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error) {
	return u.repository.ListSymbols(ctx, resolution)
}

// ListRecentOHLC returns the latest limit periods, oldest first. It returns
// ErrSymbolRequired or ErrLimitOutOfRange for an invalid request.
func (u *UseCase) ListRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error) {
	if symbol == "" {
		return nil, ErrSymbolRequired
	}
	if limit < 1 || limit > maxLimit {
		return nil, ErrLimitOutOfRange
	}
	return u.repository.ListRecentOHLC(ctx, symbol, resolution, limit)
}
