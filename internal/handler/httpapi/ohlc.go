package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tuanta7/engo/internal/usecase/history"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

type OHLCHandler struct {
	history *history.UseCase
	logger  *otelx.Logger
}

func NewOHLCHandler(history *history.UseCase, logger *otelx.Logger) *OHLCHandler {
	return &OHLCHandler{
		history: history,
		logger:  logger,
	}
}

func (h *OHLCHandler) ListSymbols(c *gin.Context) {
	resolution, err := parseResolution(c.Query("resolution"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	symbols, err := h.history.ListSymbols(c.Request.Context(), resolution)
	if err != nil {
		respondInternalError(c, h.logger, "list symbols", err)
		return
	}
	c.JSON(http.StatusOK, symbols)
}

func (h *OHLCHandler) GetHistory(c *gin.Context) {
	resolution, err := parseResolution(c.Query("resolution"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	limit, err := parseLimit(c.Query("limit"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	symbol := strings.ToUpper(strings.TrimSpace(c.Query("symbol")))
	ohlc, err := h.history.ListRecentOHLC(c.Request.Context(), symbol, resolution, limit)
	switch {
	case errors.Is(err, history.ErrSymbolRequired), errors.Is(err, history.ErrLimitOutOfRange):
		respondError(c, http.StatusBadRequest, err.Error())
	case err != nil:
		respondInternalError(c, h.logger, "get OHLC history", err)
	default:
		c.JSON(http.StatusOK, ohlc)
	}
}

func parseResolution(s string) (lightspeed.Resolution, error) {
	if s == "" {
		return lightspeed.Resolution1Minute, nil
	}
	return lightspeed.ParseResolution(s)
}

func parseLimit(s string) (int, error) {
	if s == "" {
		return history.DefaultLimit, nil
	}
	limit, err := strconv.Atoi(s)
	if err != nil {
		return 0, history.ErrLimitOutOfRange
	}
	return limit, nil
}
