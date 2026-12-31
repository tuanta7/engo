package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/pkg/otelx"
)

func TestRouterSharedBehavior(t *testing.T) {
	router := NewRouter(otelx.NewNopLogger())
	router.GET("/panic", func(*gin.Context) {
		panic("secret detail")
	})

	serve := func(method, path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
		return recorder
	}

	require.Equal(t, http.StatusNoContent, serve(http.MethodGet, "/healthz").Code)
	require.Equal(t, http.StatusMethodNotAllowed, serve(http.MethodPost, "/healthz").Code)

	response := serve(http.MethodGet, "/panic")
	require.Equal(t, http.StatusInternalServerError, response.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, response.Body.String())
}
