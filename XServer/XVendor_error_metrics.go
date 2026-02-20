package XServer

import (
	shared "Translator/XSERVICE/SHARED"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

const (

	// Custom internal error codes (non-HTTP)
	network_error = "50"
	ssl_error     = "51"
	dns_error     = "52"

	// HTTP status codes
	timeout_error      = "408"
	auth_error         = "401"
	rate_limit_error   = "429"
	parse_error        = "400"
	unclassified_error = "500"
	unknown_error      = "520"
)

var (
	// New vendor errors counter metric
	addiVendorErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "addi_vendor_errors",
		Help: "Total number of vendor API errors",
	}, []string{"vendor", "service_type", "error_code", "vm_host_name"})

	// Mutex for thread-safe vendor error metrics operations
	vendorErrorMetricsMutex sync.RWMutex

	// Flag to track if vendor error metrics are enabled
	vendorErrorMetricsEnabled = true
)

// InitializeVendorErrorMetrics initializes vendor error metrics configuration
func InitializeVendorErrorMetrics() {
	// Check VENDOR_ERROR_METRICS_ENABLED environment variable
	vendorErrorMetricsEnv := os.Getenv("VENDOR_ERROR_METRICS_ENABLED")
	if vendorErrorMetricsEnv != "" {
		enabled, err := strconv.ParseBool(vendorErrorMetricsEnv)
		if err != nil {
			log.Warn().Str("value", vendorErrorMetricsEnv).Msg("Invalid VENDOR_ERROR_METRICS_ENABLED value, defaulting to true")
			vendorErrorMetricsEnabled = true
		} else {
			vendorErrorMetricsEnabled = enabled
		}
	}

	// Check general METRICS_ENABLED flag
	metricsEnabledEnv := os.Getenv("METRICS_ENABLED")
	if metricsEnabledEnv != "" {
		enabled, err := strconv.ParseBool(metricsEnabledEnv)
		if err != nil {
			log.Warn().Str("value", metricsEnabledEnv).Msg("Invalid METRICS_ENABLED value")
		} else if !enabled {
			// If general metrics are disabled, disable vendor error metrics too
			vendorErrorMetricsEnabled = false
		}
	}

	log.Info().Bool("enabled", vendorErrorMetricsEnabled).Msg("Vendor error metrics initialization complete")
}

// RecordVendorError records a vendor API error
func (mc *MetricsCollector) RecordVendorError(vendor, serviceType, errorCode string) {
	if !vendorErrorMetricsEnabled {
		return
	}

	vendorErrorMetricsMutex.Lock()
	defer vendorErrorMetricsMutex.Unlock()

	// Get vm_host from global variable
	vmHost := vm_host
	if vmHost == "" {
		vmHost = "unknown"
	}

	// Sanitize labels
	vendor = sanitizeVendorLabel(vendor)
	serviceType = sanitizeServiceTypeLabel(serviceType)
	errorCode = sanitizeErrorCodeLabel(errorCode)

	// Increment the counter
	addiVendorErrors.WithLabelValues(vendor, serviceType, errorCode, vmHost).Inc()

	log.Debug().
		Str("vendor", vendor).
		Str("service_type", serviceType).
		Str("error_code", errorCode).
		Str("vm_host_name", vmHost).
		Msg("Vendor error metric recorded")
}

// ClassifyError classifies an error into appropriate error_code label
func ClassifyError(err error, statusCode int) string {
	if err == nil && statusCode == 0 {
		return unknown_error
	}
	if statusCode >= 400 {
		return strconv.Itoa(statusCode)
	}

	// Error message classification with more comprehensive patterns
	if err != nil {
		errStr := strings.ToLower(err.Error())

		// Log the original error for debugging unknown errors
		log.Debug().Str("vendor_error_message", err.Error()).Msg("Classifying vendor error")

		// Network errors
		if containsAny(errStr, []string{
			"network", "connection refused",
			"connection reset", "network is unreachable",
		}) {
			return network_error
		}

		// Timeout errors
		if containsAny(errStr, []string{
			"timeout", "deadline exceeded", "context canceled",
			"context deadline exceeded", "request timeout",
		}) {
			return timeout_error
		}

		// Authentication errors
		if containsAny(errStr, []string{
			"auth", "unauthorized", "forbidden", "invalid credentials",
			"permission denied", "access denied", "invalid token",
			"authentication failed",
		}) {
			return auth_error
		}

		// Rate limiting errors
		if containsAny(errStr, []string{
			"rate limit", "quota exceeded", "too many requests",
			"throttled", "rate exceeded",
		}) {
			return rate_limit_error
		}

		// JSON/Parsing errors
		if containsAny(errStr, []string{
			"json", "parse", "unmarshal", "invalid json", "malformed",
		}) {
			return parse_error
		}

		// SSL/TLS errors
		if containsAny(errStr, []string{
			"ssl", "tls", "certificate", "x509", "handshake failed",
		}) {
			return ssl_error
		}

		// DNS errors
		if containsAny(errStr, []string{
			"dns", "no such host", "name resolution failed",
		}) {
			return dns_error
		}

		// For unknown errors, log more details and create a more descriptive code
		log.Warn().
			Str("error_message", err.Error()).
			Int("status_code", statusCode).
			Msg("Unclassified vendor error - consider updating classification patterns")

		// Return a more descriptive unknown error code
		return unclassified_error
	}

	// This should rarely happen now
	log.Warn().
		Int("status_code", statusCode).
		Msg("Error classification fallback to unknown_error")

	return unknown_error
}

// Helper function to check if string contains any of the substrings
func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(strings.ToLower(s), substr) {
			return true
		}
	}
	return false
}

// sanitizeVendorLabel sanitizes vendor name for Prometheus labels
func sanitizeVendorLabel(vendor string) string {
	if vendor == "" {
		return "unknown"
	}
	// Convert to lowercase and replace spaces with underscores
	vendor = strings.ToLower(vendor)
	vendor = strings.ReplaceAll(vendor, " ", "_")
	vendor = strings.ReplaceAll(vendor, "-", "_")
	return vendor
}

// sanitizeServiceTypeLabel sanitizes service type for Prometheus labels
func sanitizeServiceTypeLabel(serviceType string) string {
	if serviceType == "" {
		return shared.SERVICE_TYPE_UNKNOWN
	}
	// Convert to lowercase
	serviceType = strings.ToLower(serviceType)
	// Ensure it's one of the expected values
	switch serviceType {
	case shared.SERVICE_TYPE_ASR, shared.SERVICE_TYPE_TTS, shared.SERVICE_TYPE_TRANSLATION:
		return serviceType
	default:
		return shared.SERVICE_TYPE_UNKNOWN
	}
}

// sanitizeErrorCodeLabel sanitizes error code for Prometheus labels
func sanitizeErrorCodeLabel(errorCode string) string {
	if errorCode == "" {
		return unknown_error
	}
	// Replace spaces with underscores
	errorCode = strings.ReplaceAll(errorCode, " ", "_")
	errorCode = strings.ReplaceAll(errorCode, "-", "_")
	return errorCode
}

// IsVendorErrorMetricsEnabled returns whether vendor error metrics are enabled
func IsVendorErrorMetricsEnabled() bool {
	return vendorErrorMetricsEnabled
}
