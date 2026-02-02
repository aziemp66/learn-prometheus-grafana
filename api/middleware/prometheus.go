package middleware

import (
	"payment-service/telemetry"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())

		// Use c.FullPath() instead of c.Request.URL.Path to avoid cardinality explosion!
		// c.FullPath() returns "/api/v1/status/:id"
		// c.Request.URL.Path returns "/api/v1/status/12345"
		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}

		// Update RED Metrics
		telemetry.HttpRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
		telemetry.HttpRequestDuration.WithLabelValues(c.Request.Method, path).Observe(duration)
	}
}
