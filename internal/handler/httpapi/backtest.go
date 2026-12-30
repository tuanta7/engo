package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	domainbacktest "github.com/tuanta7/engo/internal/domain/backtest"
	"github.com/tuanta7/engo/internal/domain/indicator"
	"github.com/tuanta7/engo/internal/domain/strategy"
	"github.com/tuanta7/engo/internal/usecase/backtest"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

const (
	maxBacktestBodyBytes = 64 << 10
	backtestTimeout      = 30 * time.Second
)

type BacktestUseCase interface {
	Run(ctx context.Context, request backtest.Request) (backtest.Run, error)
	GetRun(ctx context.Context, id string) (backtest.Run, error)
	ListRecentRuns(ctx context.Context) ([]backtest.Run, error)
}

type BacktestHandler struct {
	backtests BacktestUseCase
	respond   responder
}

func NewBacktestHandler(backtests BacktestUseCase, logger *otelx.Logger) *BacktestHandler {
	return &BacktestHandler{
		backtests: backtests,
		respond:   responder{logger: logger},
	}
}

// backtestRequest takes whole days in Vietnam time, both ends included.
type backtestRequest struct {
	Symbol      string                `json:"symbol"`
	Resolution  string                `json:"resolution"`
	From        string                `json:"from"`
	To          string                `json:"to"`
	InitialCash int64                 `json:"initialCash"`
	Costs       *domainbacktest.Costs `json:"costs"`
	Strategy    strategy.Definition   `json:"strategy"`
}

func (r backtestRequest) toRequest() (backtest.Request, error) {
	var invalid strategy.ValidationError
	parseDay := func(path, day string) time.Time {
		t, err := time.ParseInLocation(time.DateOnly, day, domain.MarketLocation)
		if err != nil {
			invalid = append(invalid, strategy.FieldError{Path: path, Message: "must be a date such as 2026-01-31"})
		}
		return t
	}
	from, to := parseDay("from", r.From), parseDay("to", r.To)
	if len(invalid) > 0 {
		return backtest.Request{}, invalid
	}

	costs := backtest.DefaultCosts()
	if r.Costs != nil {
		costs = *r.Costs
	}
	return backtest.Request{
		Symbol:      strings.ToUpper(strings.TrimSpace(r.Symbol)),
		Resolution:  lightspeed.Resolution(r.Resolution),
		From:        from,
		To:          to.AddDate(0, 0, 1),
		InitialCash: r.InitialCash,
		Costs:       costs,
		Strategy:    r.Strategy,
	}, nil
}

func (h *BacktestHandler) ListIndicators(w http.ResponseWriter, _ *http.Request) {
	h.respond.json(w, http.StatusOK, indicator.Specs)
}

func (h *BacktestHandler) Create(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBacktestBodyBytes))
	decoder.DisallowUnknownFields()
	var body backtestRequest
	if err := decoder.Decode(&body); err != nil {
		h.respond.error(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), backtestTimeout)
	defer cancel()
	request, err := body.toRequest()
	var run backtest.Run
	if err == nil {
		run, err = h.backtests.Run(ctx, request)
	}

	var invalid strategy.ValidationError
	switch {
	case err == nil:
		h.respond.json(w, http.StatusCreated, run)
	case errors.As(err, &invalid):
		h.respond.json(w, http.StatusUnprocessableEntity, map[string]any{"error": "invalid backtest", "fields": invalid})
	case errors.Is(err, backtest.ErrNoData), errors.Is(err, backtest.ErrTooMuchData):
		h.respond.error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		h.respond.error(w, http.StatusServiceUnavailable, "the backtest took too long, try a shorter range")
	default:
		h.respond.internalError(w, "run backtest", err)
	}
}

func (h *BacktestHandler) Get(w http.ResponseWriter, r *http.Request) {
	run, err := h.backtests.GetRun(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, backtest.ErrNotFound):
		h.respond.error(w, http.StatusNotFound, err.Error())
	case err != nil:
		h.respond.internalError(w, "get backtest", err)
	default:
		h.respond.json(w, http.StatusOK, run)
	}
}

func (h *BacktestHandler) List(w http.ResponseWriter, r *http.Request) {
	runs, err := h.backtests.ListRecentRuns(r.Context())
	if err != nil {
		h.respond.internalError(w, "list backtests", err)
		return
	}
	h.respond.json(w, http.StatusOK, runs)
}
