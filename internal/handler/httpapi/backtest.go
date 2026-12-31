package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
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

type BacktestHandler struct {
	backtests *backtest.UseCase
	logger    *otelx.Logger
}

func NewBacktestHandler(backtests *backtest.UseCase, logger *otelx.Logger) *BacktestHandler {
	return &BacktestHandler{
		backtests: backtests,
		logger:    logger,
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

func (h *BacktestHandler) ListIndicators(c *gin.Context) {
	c.JSON(http.StatusOK, indicator.Specs)
}

func (h *BacktestHandler) Create(c *gin.Context) {
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxBacktestBodyBytes))
	decoder.DisallowUnknownFields()
	var body backtestRequest
	if err := decoder.Decode(&body); err != nil {
		respondError(c, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), backtestTimeout)
	defer cancel()
	request, err := body.toRequest()
	var run backtest.Run
	if err == nil {
		run, err = h.backtests.Run(ctx, request)
	}

	var invalid strategy.ValidationError
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, run)
	case errors.As(err, &invalid):
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":  "invalid backtest",
			"fields": invalid,
		})
	case errors.Is(err, backtest.ErrNoData), errors.Is(err, backtest.ErrTooMuchData):
		respondError(c, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		respondError(c, http.StatusServiceUnavailable, "the backtest took too long, try a shorter range")
	default:
		respondInternalError(c, h.logger, "run backtest", err)
	}
}

func (h *BacktestHandler) Get(c *gin.Context) {
	run, err := h.backtests.GetRun(c.Request.Context(), c.Param("id"))
	switch {
	case errors.Is(err, backtest.ErrNotFound):
		respondError(c, http.StatusNotFound, err.Error())
	case err != nil:
		respondInternalError(c, h.logger, "get backtest", err)
	default:
		c.JSON(http.StatusOK, run)
	}
}

func (h *BacktestHandler) List(c *gin.Context) {
	runs, err := h.backtests.ListRecentRuns(c.Request.Context())
	if err != nil {
		respondInternalError(c, h.logger, "list backtests", err)
		return
	}
	c.JSON(http.StatusOK, runs)
}
