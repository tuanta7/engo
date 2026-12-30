// Package httpapi serves the JSON APIs.
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/tuanta7/engo/pkg/otelx"
)

type responder struct {
	logger *otelx.Logger
}

func (r responder) internalError(w http.ResponseWriter, action string, err error) {
	r.logger.Error(action, otelx.Error(err))
	r.error(w, http.StatusInternalServerError, "internal server error")
}

func (r responder) error(w http.ResponseWriter, status int, message string) {
	r.json(w, status, map[string]string{"error": message})
}

func (r responder) json(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.logger.Debug("write response", otelx.Error(err))
	}
}
