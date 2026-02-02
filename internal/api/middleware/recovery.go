package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/sabyabhoi/backend-template/pkg/logger"
)

// RecoveryMiddleware provides panic recovery middleware
type RecoveryMiddleware struct {
	log *logger.Logger
}

// NewRecoveryMiddleware creates a new RecoveryMiddleware
func NewRecoveryMiddleware(log *logger.Logger) *RecoveryMiddleware {
	return &RecoveryMiddleware{
		log: log.WithComponent("recovery"),
	}
}

// Handler returns the recovery middleware handler
func (m *RecoveryMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Generate error ID for tracking
				errorID := uuid.New().String()

				// Get request ID if available
				requestID, _ := c.Get("request_id")
				reqIDStr, _ := requestID.(string)

				// Log the panic with stack trace
				m.log.Error().
					Str("error_id", errorID).
					Str("request_id", reqIDStr).
					Str("method", c.Request.Method).
					Str("path", c.Request.URL.Path).
					Interface("error", err).
					Str("stack", string(debug.Stack())).
					Msg("Panic recovered")

				// Return error response
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"error": gin.H{
						"message":  "Internal server error",
						"error_id": errorID,
					},
				})
			}
		}()

		c.Next()
	}
}
