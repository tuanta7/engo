// Package backtest runs user strategies on stored OHLC.
package backtest

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/internal/domain/backtest"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

const (
	maxOHLC            = 200_000
	maxConcurrentRuns  = 4
	recentRunsListed   = 50
	maxInitialCash     = 1_000_000_000_000_000
	maxCostPct         = 10
	defaultFeePct      = 0.15
	defaultSellTaxPct  = 0.1
	defaultSlippagePct = 0
)

var (
	ErrNoData      = errors.New("no reconciled OHLC in this range")
	ErrTooMuchData = fmt.Errorf("the range has more than %d OHLC", maxOHLC)
	ErrNotFound    = errors.New("backtest not found")
)

type Request struct {
	Symbol      string                `json:"symbol"`
	Resolution  lightspeed.Resolution `json:"resolution"`
	From        time.Time             `json:"from"` // inclusive
	To          time.Time             `json:"to"`   // exclusive
	InitialCash int64                 `json:"initialCash"`
	Costs       backtest.Costs        `json:"costs"`
	Strategy    strategy.Definition   `json:"strategy"`
}

func DefaultCosts() backtest.Costs {
	return backtest.Costs{FeePct: defaultFeePct, SellTaxPct: defaultSellTaxPct, SlippagePct: defaultSlippagePct}
}

// Run is a finished backtest.
type Run struct {
	ID        string    `json:"id" bson:"_id"`
	CreatedAt time.Time `json:"createdAt"`
	Request   Request   `json:"request"`
	// FirstOpenTime and LastOpenTime are the range really tested. It can be
	// shorter than requested.
	FirstOpenTime time.Time       `json:"firstOpenTime"`
	LastOpenTime  time.Time       `json:"lastOpenTime"`
	OHLCCount     int             `json:"ohlcCount"`
	Result        backtest.Result `json:"result"`
}

type OHLCRepository interface {
	ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error)
	CountOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) (int64, error)
	GetReconciledUntil(ctx context.Context, symbol string, resolution lightspeed.Resolution) (time.Time, error)
}

type RunRepository interface {
	SaveRun(ctx context.Context, run Run) error
	// GetRun returns ErrNotFound for an unknown id.
	GetRun(ctx context.Context, id string) (Run, error)
	// ListRecentRuns leaves out positions and equity.
	ListRecentRuns(ctx context.Context, limit int) ([]Run, error)
}

type UseCase struct {
	ohlc  OHLCRepository
	runs  RunRepository
	slots chan struct{}
	now   func() time.Time
}

func NewUseCase(ohlc OHLCRepository, runs RunRepository) *UseCase {
	return &UseCase{
		ohlc:  ohlc,
		runs:  runs,
		slots: make(chan struct{}, maxConcurrentRuns),
		now:   time.Now,
	}
}

// Run returns a strategy.ValidationError for an invalid request.
func (u *UseCase) Run(ctx context.Context, request Request) (Run, error) {
	s, err := request.compile()
	if err != nil {
		return Run{}, err
	}

	select {
	case u.slots <- struct{}{}:
		defer func() { <-u.slots }()
	case <-ctx.Done():
		return Run{}, ctx.Err()
	}

	ohlc, err := u.reconciledOHLC(ctx, request)
	if err != nil {
		return Run{}, err
	}
	run := Run{
		ID:            rand.Text(),
		CreatedAt:     u.now().UTC(),
		Request:       request,
		FirstOpenTime: ohlc[0].OpenTime,
		LastOpenTime:  ohlc[len(ohlc)-1].OpenTime,
		OHLCCount:     len(ohlc),
		Result:        backtest.Run(ohlc, s, request.InitialCash, request.Costs),
	}
	if err := u.runs.SaveRun(ctx, run); err != nil {
		return Run{}, fmt.Errorf("save backtest: %w", err)
	}
	return run, nil
}

func (u *UseCase) GetRun(ctx context.Context, id string) (Run, error) {
	return u.runs.GetRun(ctx, id)
}

func (u *UseCase) ListRecentRuns(ctx context.Context) ([]Run, error) {
	return u.runs.ListRecentRuns(ctx, recentRunsListed)
}

// reconciledOHLC leaves out data not yet compared with DNSE, which may have holes.
func (u *UseCase) reconciledOHLC(ctx context.Context, r Request) ([]domain.OHLC, error) {
	reconciledUntil, err := u.ohlc.GetReconciledUntil(ctx, r.Symbol, r.Resolution)
	if err != nil {
		return nil, fmt.Errorf("get reconciled until: %w", err)
	}
	to := r.To
	if reconciledUntil.Before(to) {
		to = reconciledUntil
	}
	count, err := u.ohlc.CountOHLC(ctx, r.Symbol, r.Resolution, r.From, to)
	if err != nil {
		return nil, fmt.Errorf("count OHLC: %w", err)
	}
	if count > maxOHLC {
		return nil, ErrTooMuchData
	}
	ohlc, err := u.ohlc.ListOHLC(ctx, r.Symbol, r.Resolution, r.From, to)
	if err != nil {
		return nil, fmt.Errorf("list OHLC: %w", err)
	}
	if len(ohlc) == 0 {
		return nil, ErrNoData
	}
	return ohlc, nil
}

func (r Request) compile() (*strategy.Strategy, error) {
	var invalid strategy.ValidationError
	check := func(ok bool, path, message string) {
		if !ok {
			invalid = append(invalid, strategy.FieldError{Path: path, Message: message})
		}
	}
	check(r.Symbol != "", "symbol", "is required")
	check(r.Resolution.Valid(), "resolution", "is not supported")
	check(!r.From.IsZero(), "from", "is required")
	check(r.To.After(r.From), "to", "must not be before from")
	check(r.InitialCash > 0 && r.InitialCash <= maxInitialCash, "initialCash", "must be positive, in VND")
	for path, pct := range map[string]float64{
		"costs.feePct":      r.Costs.FeePct,
		"costs.sellTaxPct":  r.Costs.SellTaxPct,
		"costs.slippagePct": r.Costs.SlippagePct,
	} {
		check(pct >= 0 && pct <= maxCostPct, path, fmt.Sprintf("must be from 0 to %d", maxCostPct))
	}

	s, err := strategy.New(r.Strategy)
	var strategyErrors strategy.ValidationError
	if errors.As(err, &strategyErrors) {
		for _, e := range strategyErrors {
			check(false, "strategy."+e.Path, e.Message)
		}
	} else if err != nil {
		return nil, err
	}
	if len(invalid) > 0 {
		return nil, invalid
	}
	return s, nil
}
