package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/sabyabhoi/backend-template/pkg/logger"
)

// RequestLoggerMiddleware provides request logging middleware
type RequestLoggerMiddleware struct {
	log *logger.Logger
}

// NewRequestLoggerMiddleware creates a new RequestLoggerMiddleware
func NewRequestLoggerMiddleware(log *logger.Logger) *RequestLoggerMiddleware {
	return &RequestLoggerMiddleware{
		log: log.WithComponent("http"),
	}
}

// Handler returns the request logging middleware handler
func (m *RequestLoggerMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Generate or get request ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Set request ID in context and response header
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get client IP
		clientIP := c.ClientIP()

		// Get status code
		status := c.Writer.Status()

		// Log the request
		logEvent := m.log.Info()
		if status >= 500 {
			logEvent = m.log.Error()
		} else if status >= 400 {
			logEvent = m.log.Warn()
		}

		logEvent.
			Str("request_id", requestID).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Int("status", status).
			Dur("latency", latency).
			Str("client_ip", clientIP).
			Str("user_agent", c.Request.UserAgent()).
			Int("body_size", c.Writer.Size()).
			Msg("Request completed")
	}
}

// GetRequestID extracts the request ID from the context
func GetRequestID(c *gin.Context) string {
	requestID, exists := c.Get("request_id")
	if !exists {
		return ""
	}
	return requestID.(string)
}
