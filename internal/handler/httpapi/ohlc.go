package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"github.com/tuanta7/engo/pkg/otelx"
)

const (
	defaultOHLCLimit = 1000
	maxOHLCLimit     = 5000
)

type OHLCRepository interface {
	ListSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error)
	ListRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error)
}

type OHLCHandler struct {
	ohlc    OHLCRepository
	respond responder
}

func NewOHLCHandler(ohlc OHLCRepository, logger *otelx.Logger) *OHLCHandler {
	return &OHLCHandler{
		ohlc:    ohlc,
		respond: responder{logger: logger},
	}
}

func (h *OHLCHandler) ListSymbols(w http.ResponseWriter, r *http.Request) {
	resolution, err := parseResolution(r.URL.Query().Get("resolution"))
	if err != nil {
		h.respond.error(w, http.StatusBadRequest, err.Error())
		return
	}

	symbols, err := h.ohlc.ListSymbols(r.Context(), resolution)
	if err != nil {
		h.respond.internalError(w, "list symbols", err)
		return
	}
	h.respond.json(w, http.StatusOK, symbols)
}

func (h *OHLCHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	symbol := strings.ToUpper(strings.TrimSpace(query.Get("symbol")))
	if symbol == "" {
		h.respond.error(w, http.StatusBadRequest, "symbol is required")
		return
	}

	resolution, err := parseResolution(query.Get("resolution"))
	if err != nil {
		h.respond.error(w, http.StatusBadRequest, err.Error())
		return
	}

	limit := defaultOHLCLimit
	if s := query.Get("limit"); s != "" {
		if limit, err = strconv.Atoi(s); err != nil || limit < 1 || limit > maxOHLCLimit {
			h.respond.error(w, http.StatusBadRequest, fmt.Sprintf("limit must be between 1 and %d", maxOHLCLimit))
			return
		}
	}

	history, err := h.ohlc.ListRecentOHLC(r.Context(), symbol, resolution, limit)
	if err != nil {
		h.respond.internalError(w, "get OHLC history", err)
		return
	}
	h.respond.json(w, http.StatusOK, history)
}

func parseResolution(s string) (lightspeed.Resolution, error) {
	if s == "" {
		return lightspeed.Resolution1Minute, nil
	}
	return lightspeed.ParseResolution(s)
}
