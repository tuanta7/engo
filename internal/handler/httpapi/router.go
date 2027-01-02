// Package httpapi serves the JSON APIs.
package httpapi

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tuanta7/engo/pkg/otelx"
)

// NewRouter returns a router with the behavior every service shares: panic
// recovery, 405 responses and the health check.
func NewRouter(logger *otelx.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(recoverPanics(logger))
	router.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return router
}

func recoverPanics(logger *otelx.Logger) gin.HandlerFunc {
	// The nil writer turns off gin's own plain-text log.
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		respondInternalError(c, logger, "recover from panic", fmt.Errorf("panic: %v", recovered))
	})
}
