package rest

import (
	"context"
	"encoding/json"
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

type OHLCUseCase interface {
	GetSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error)
	GetRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error)
}

type OHLCHandler struct {
	ohlc   OHLCUseCase
	logger *otelx.Logger
}

func NewOHLCHandler(ohlc OHLCUseCase, logger *otelx.Logger) *OHLCHandler {
	return &OHLCHandler{
		ohlc:   ohlc,
		logger: logger,
	}
}

func (h *OHLCHandler) ListSymbols(w http.ResponseWriter, r *http.Request) {
	resolution, err := parseResolution(r.URL.Query().Get("resolution"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	symbols, err := h.ohlc.GetSymbols(r.Context(), resolution)
	if err != nil {
		h.internalError(w, "list symbols", err)
		return
	}
	h.writeJSON(w, http.StatusOK, symbols)
}

func (h *OHLCHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	symbol := strings.ToUpper(strings.TrimSpace(query.Get("symbol")))
	if symbol == "" {
		h.writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	resolution, err := parseResolution(query.Get("resolution"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	limit := defaultOHLCLimit
	if s := query.Get("limit"); s != "" {
		if limit, err = strconv.Atoi(s); err != nil || limit < 1 || limit > maxOHLCLimit {
			h.writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be between 1 and %d", maxOHLCLimit))
			return
		}
	}

	candles, err := h.ohlc.GetRecentOHLC(r.Context(), symbol, resolution, limit)
	if err != nil {
		h.internalError(w, "get OHLC history", err)
		return
	}
	h.writeJSON(w, http.StatusOK, candles)
}

func parseResolution(s string) (lightspeed.Resolution, error) {
	if s == "" {
		return lightspeed.Resolution1Minute, nil
	}
	return lightspeed.ParseResolution(s)
}

func (h *OHLCHandler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error(action, otelx.Error(err))
	h.writeError(w, http.StatusInternalServerError, "internal server error")
}

func (h *OHLCHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}

func (h *OHLCHandler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.logger.Debug("write response", otelx.Error(err))
	}
}
