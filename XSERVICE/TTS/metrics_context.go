package TTS

// MetricsContext holds metrics-related data for TTS operations
type MetricsContext struct {
	metricsCollector interface{}
	clientID         string
}

// adding this global variable to hold the metrics context
// without needing to pass it around in function parameters
var (
	metricsCtx = &MetricsContext{}
)

// SetMetricsContext sets the metrics context for the current operation
// This function allows setting a metrics collector and client ID
// It should be called at the beginning of a TTS operation to ensure metrics are captured correctly
// parameters:
// collector: an interface that implements the metrics collection logic
// clientID: a string representing the client ID for the operation
func SetMetricsContext(collector interface{}, clientID string) {
	metricsCtx.metricsCollector = collector
	metricsCtx.clientID = clientID
}

// GetMetricsContext returns the current metrics context
// It retrieves the metrics collector and client ID set for the current operation
// This function should be called to access the metrics context during a TTS operation
// It returns an interface{} for the metrics collector and a string for the client ID
// If no context is set, it returns nil and an empty string
// parameters:
// returns:
// - metricsCollector: an interface that implements the metrics collection logic
// - clientID: a string representing the client ID for the operation
func GetMetricsContext() (interface{}, string) {
	return metricsCtx.metricsCollector, metricsCtx.clientID
}

// ClearMetricsContext clears the metrics context after operation
// This function should be called at the end of a TTS operation to reset the metrics context
// It ensures that the metrics collector and client ID are cleared, preventing any stale data from being used in subsequent operations
func ClearMetricsContext() {
	metricsCtx.metricsCollector = nil
	metricsCtx.clientID = ""
}
