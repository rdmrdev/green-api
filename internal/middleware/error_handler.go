package middleware

import (
	"green-api-test/internal/errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if appErr, ok := err.(*errors.AppError); ok {
				logger.Error("request error",
					zap.String("type", string(appErr.Type)),
					zap.String("message", appErr.Message),
					zap.Error(appErr.Cause),
					zap.String("path", c.Request.URL.Path),
				)

				c.JSON(appErr.StatusCode, gin.H{
					"error":   string(appErr.Type),
					"message": appErr.Message,
					"details": appErr.Details,
				})
			} else {
				logger.Error("unexpected error",
					zap.Error(err),
					zap.String("path", c.Request.URL.Path),
				)

				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "INTERNAL_ERROR",
					"message": "An unexpected error occurred",
				})
			}
		}
	}
}
