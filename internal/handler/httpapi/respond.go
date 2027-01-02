package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tuanta7/engo/pkg/otelx"
)

func respondInternalError(c *gin.Context, logger *otelx.Logger, action string, err error) {
	logger.Error(action, otelx.Error(err))
	respondError(c, http.StatusInternalServerError, "internal server error")
}

func respondError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": message,
	})
}
