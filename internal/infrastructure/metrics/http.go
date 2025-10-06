package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// PrometheusMiddleware is a Gin middleware that collects HTTP metrics
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip metrics endpoint itself to avoid self-monitoring overhead
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		start := time.Now()

		// Increment in-flight requests
		httpRequestsInFlight.Inc()
		defer httpRequestsInFlight.Dec()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()

		// Get status code
		status := c.Writer.Status()

		// Use the matched route path instead of the actual path to avoid high cardinality
		// For example, /api/devices/123 becomes /api/devices/:id
		path := c.FullPath()
		if path == "" {
			// If no route matched, use a generic label
			path = "unknown"
		}

		// Record metrics
		httpRequestsTotal.WithLabelValues(
			c.Request.Method,
			path,
			strconv.Itoa(status),
		).Inc()

		httpRequestDuration.WithLabelValues(
			c.Request.Method,
			path,
		).Observe(duration)
	}
}

// RecordHTTPMetrics is a helper function to manually record HTTP metrics
// This can be used in places where middleware is not suitable
func RecordHTTPMetrics(method, path string, status int, duration float64) {
	httpRequestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
	httpRequestDuration.WithLabelValues(method, path).Observe(duration)
}
