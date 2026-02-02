package telemetry

import (
	"errors"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Standard Prometheus Metrics
var (
	// RPS - Requests Per Second (Counter)
	RPS = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "payment_rps_total",
			Help: "Total number of requests processed",
		},
		[]string{"feature", "stage"},
	)

	// SuccessRate - Successful operations counter
	SuccessRate = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "payment_success_total",
			Help: "Total number of successful operations",
		},
		[]string{"feature", "stage"},
	)

	// ErrorRate - Failed operations counter with error type
	ErrorRate = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "payment_error_total",
			Help: "Total number of failed operations",
		},
		[]string{"feature", "stage", "error_type"},
	)

	// Latency - Operation duration histogram
	Latency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "payment_latency_seconds",
			Help:    "Latency of operations in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"feature", "stage"},
	)

	// HTTP Metrics - kept for backward compatibility with middleware
	HttpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed, labeled by status, method, and path.",
		},
		[]string{"method", "path", "status"},
	)

	HttpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Histogram of response latency (seconds).",
			Buckets: prometheus.ExponentialBuckets(0.01, 2, 10),
		},
		[]string{"method", "path"},
	)
)

// Init registers all metrics with Prometheus
func Init() {
	// Standard metrics are auto-registered via promauto
	// Only need to register HTTP metrics
	prometheus.MustRegister(HttpRequestsTotal)
	prometheus.MustRegister(HttpRequestDuration)
}

// RecordServiceMetrics records RPS, success/error metrics for a service operation
// It should be called with defer and a pointer to the error variable
func RecordServiceMetrics(feature, stage string, err *error) {
	defer func() {
		if r := recover(); r != nil {
			// Log panic and continue - don't let metrics crash the app
		}
	}()

	// Increment request count
	RPS.WithLabelValues(feature, stage).Inc()

	if *err != nil {
		// Classify and count error
		errorType := classifyError(*err)
		ErrorRate.WithLabelValues(feature, stage, errorType).Inc()
	} else {
		// Count success
		SuccessRate.WithLabelValues(feature, stage).Inc()
	}
}

// RecordLatencyMetrics records the latency of an operation
func RecordLatencyMetrics(feature, stage string, start time.Time) {
	duration := time.Since(start).Seconds()
	Latency.WithLabelValues(feature, stage).Observe(duration)
}

// classifyError determines the error type based on error content
func classifyError(err error) string {
	if err == nil {
		return ""
	}

	errMsg := strings.ToLower(err.Error())

	// Check for specific error patterns
	switch {
	case strings.Contains(errMsg, "validation") || strings.Contains(errMsg, "invalid") ||
		strings.Contains(errMsg, "required") || strings.Contains(errMsg, "bad request"):
		return "validation"

	case strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "no rows"):
		return "not_found"

	case strings.Contains(errMsg, "unauthorized") || strings.Contains(errMsg, "forbidden") ||
		strings.Contains(errMsg, "permission denied"):
		return "unauthorized"

	case strings.Contains(errMsg, "processing") || strings.Contains(errMsg, "failed"):
		return "processing"

	case strings.Contains(errMsg, "database") || strings.Contains(errMsg, "connection") ||
		strings.Contains(errMsg, "timeout") || strings.Contains(errMsg, "context"):
		return "internal"

	default:
		return "unknown"
	}
}

// Common error types
var (
	ErrValidation   = errors.New("validation error")
	ErrNotFound     = errors.New("not found")
	ErrProcessing   = errors.New("processing error")
	ErrInternal     = errors.New("internal error")
	ErrUnauthorized = errors.New("unauthorized")
)
