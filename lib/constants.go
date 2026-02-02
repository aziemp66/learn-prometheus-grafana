package lib

// Metrics Feature Constants
const (
	// Payment Processing Feature
	MetricsFeaturePaymentProcess = "payment_process"

	// Payment Status Check Feature
	MetricsFeaturePaymentStatus = "payment_status"
)

// Metrics Stage Constants
const (
	// Handler Stage
	MetricsStagePaymentHandler = "handler"

	// Service Stage
	MetricsStagePaymentService = "service"

	// Repository Stage
	MetricsStagePaymentRepository = "repository"
)

// Metrics Error Type Constants
const (
	// Validation errors (bad input, missing fields, etc.)
	MetricsErrorTypeValidation = "validation"

	// Processing errors (business logic failures)
	MetricsErrorTypeProcessing = "processing"

	// Not found errors
	MetricsErrorTypeNotFound = "not_found"

	// Internal errors (database, network, etc.)
	MetricsErrorTypeInternal = "internal"

	// Unauthorized/Authentication errors
	MetricsErrorTypeUnauthorized = "unauthorized"

	// Generic/Unknown errors
	MetricsErrorTypeUnknown = "unknown"
)
