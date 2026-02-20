package XServer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

var (
	// Mutex for thread-safe operations
	metricsMutex sync.RWMutex

	// Environment variables for metric control
	metricsEnabled                       = getEnvBool("METRICS_ENABLED", true)
	servicePerformanceMetricsEnabled     = getEnvBool("SERVICE_PERFORMANCE_METRICS_ENABLED", true)
	asrPerformanceMetricsEnabled         = getEnvBool("ASR_PERFORMANCE_METRICS_ENABLED", true)
	ttsPerformanceMetricsEnabled         = getEnvBool("TTS_PERFORMANCE_METRICS_ENABLED", true)
	translationPerformanceMetricsEnabled = getEnvBool("TRANSLATION_PERFORMANCE_METRICS_ENABLED", true)
	apiPerformanceMetricsEnabled         = getEnvBool("API_PERFORMANCE_METRICS_ENABLED", true)
	serverLoadMetricsEnabled             = getEnvBool("SERVER_LOAD_METRICS_ENABLED", true)
	serverBasicMetricsEnabled            = getEnvBool("SERVER_BASIC_METRICS", true)
	messageProcessingLogMetricsEnabled   = getEnvBool("MESSAGE_PROCESSING_LOG_METRICS", true)
	refreshMetricsEnabled                = getEnvBool("REFRESH_METRICS_ENABLED", true)

	// NEW: Service Performance Histogram
	servicePerformanceHistogram = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "addi_service_performance",
		Help:    "Service performance metrics for TTS, Translation, and API operations",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"service_type", "vendor", "operation", "client_name", "subclient_name", "language_code", "vm_host_name", "model"})

	// Core Metrics with multiple labels including vm_host

	// 1. SIP Trunk Information (Gauge - current state)
	sipTrunkInfo = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_siptrunk_info",
		Help: "Information about SIP trunks including registration status",
	}, []string{"subclient_name", "trunk_id", "trunk_name", "status", "sbc_group_id", "vm_host_name"})

	// 2. Call Metrics (Counter - cumulative)
	callsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "addi_calls_total",
		Help: "Total number of calls processed",
	}, []string{"subclient_name", "trunk_id", "trunk_name", "phone_number_hash", "direction", "status", "dlp_violation", "vm_host_name"})

	// 3. Service Request Metrics (Counter - for ASR, TTS, Translation)
	serviceRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "addi_service_requests_total",
		Help: "Total service requests by type, vendor, and dialect",
	}, []string{"subclient_name", "service_type", "vendor", "dialect", "gender", "status", "vm_host_name"})

	// 4. Processing Duration (Histogram - for latency tracking)
	processingDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "addi_processing_duration_seconds",
		Help:    "Processing duration in seconds",
		Buckets: prometheus.DefBuckets, // 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10
	}, []string{"subclient_name", "service_type", "vendor", "vm_host_name"})

	// 5. Active Metrics (Gauge - current values)
	activeGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_active_gauge",
		Help: "Currently active items (calls, connections, registrations)",
	}, []string{"metric_type", "subclient_name", "trunk_id", "trunk_name", "vm_host_name"})

	// 6. Data Volume Metrics (Counter)
	dataProcessedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "addi_data_processed_total",
		Help: "Total amount of data processed",
	}, []string{"subclient_name", "data_type", "vm_host_name"})

	// 7. ASR Confidence Scores (Histogram)
	asrConfidenceScore = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "addi_asr_confidence_score",
		Help:    "ASR confidence score distribution",
		Buckets: []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 0.95, 0.99, 1.0},
	}, []string{"subclient_name", "vendor", "dialect", "vm_host_name"})

	// 8. OPTIONS Ping Latency (Histogram)
	optionsPingLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "addi_siptrunk_options_latency_seconds",
		Help:    "OPTIONS ping latency in seconds",
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
	}, []string{"subclient_name", "trunk_id", "trunk_name", "vm_host_name"})

	// 9. Server Performance Metrics (Gauge - current values)
	// 9.1. CPU Metrics - Tracks processor utilization across the system
	serverCPUUsagePercent = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_cpu_usage_percent",
		Help: "Current CPU usage percentage",
	}, []string{"vm_host_name"})

	// 9.2. Memory Metrics - Monitors RAM usage statistics
	serverMemoryUsedBytes = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_memory_used_bytes",
		Help: "Current memory used in bytes",
	}, []string{"vm_host_name"})

	serverMemoryTotalBytes = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_memory_total_bytes",
		Help: "Total memory available in bytes",
	}, []string{"vm_host_name"})

	serverMemoryUsagePercent = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_memory_usage_percent",
		Help: "Current memory usage percentage",
	}, []string{"vm_host_name"})

	// 9.3. Disk Metrics - Tracks storage utilization across mount points
	serverDiskUsedBytes = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_disk_used_bytes",
		Help: "Current disk space used in bytes",
	}, []string{"vm_host_name", "mount_point", "filesystem"})

	serverDiskTotalBytes = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_disk_total_bytes",
		Help: "Total disk space available in bytes",
	}, []string{"vm_host_name", "mount_point", "filesystem"})

	serverDiskUsagePercent = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_disk_usage_percent",
		Help: "Current disk usage percentage",
	}, []string{"vm_host_name", "mount_point", "filesystem"})

	// 10. Server Load Metrics
	// 10.1. System Load Averages (1m, 5m, 15m)
	serverLoadAverage = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_load_average",
		Help: "System load average",
	}, []string{"vm_host_name", "interval"})

	// 10.2. CPU Wait Times
	cpuWaitTime = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_cpu_wait_percent",
		Help: "CPU wait time percentage",
	}, []string{"vm_host_name", "wait_type"})

	// 10.3. Context Switches
	contextSwitchesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "addi_server_context_switches_total",
		Help: "Total number of context switches",
	}, []string{"vm_host_name"})

	// 10.4. Process Counts by State
	processCount = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_processes_total",
		Help: "Total number of processes by state",
	}, []string{"vm_host_name", "state"})

	// 10.5. Thread Count
	threadCount = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_threads_total",
		Help: "Total number of system threads",
	}, []string{"vm_host_name"})

	// 10.6. System Uptime and Boot Time
	systemUptime = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_uptime_seconds",
		Help: "System uptime in seconds",
	}, []string{"vm_host_name"})

	// System boot time in Unix timestamp
	systemBootTime = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "addi_server_boot_time_seconds",
		Help: "System boot time in Unix timestamp",
	}, []string{"vm_host_name"})

	// Track active SIP trunks
	activeSIPTrunks = make(map[string]*SIPTrunkMetrics)

	// Track active calls per trunk
	activeCalls = make(map[string]int)
)

func init() {
	if metricsEnabled && servicePerformanceMetricsEnabled {
		log.Info().
			Str("metric", "addi_service_performance").
			Strs("labels", []string{"service_type", "vendor", "operation", "client_name", "subclient_name", "language_code", "vm_host_name", "model"}).
			Msg("Initialized Prometheus histogram metric")
	}

	if metricsEnabled && serverLoadMetricsEnabled {
		log.Info().
			Str("feature", "server_load_metrics").
			Bool("enabled", serverLoadMetricsEnabled).
			Msg("Server load metrics configuration loaded")
	}

	if metricsEnabled && serverBasicMetricsEnabled {
		log.Info().
			Strs("metrics", []string{
				"addi_server_cpu_usage_percent",
				"addi_server_memory_used_bytes",
				"addi_server_memory_total_bytes",
				"addi_server_memory_usage_percent",
				"addi_server_disk_used_bytes",
				"addi_server_disk_total_bytes",
				"addi_server_disk_usage_percent",
			}).
			Msg("Initialized server performance metrics")
	}
}

// ServicePerformanceTimer is used to measure service performance duration
type ServicePerformanceTimer struct {
	startTime    time.Time
	serviceType  string
	vendor       string
	operation    string
	clientID     string
	subClientID  string
	languageCode string
	model        string
}

// SIPTrunkMetrics holds metrics for a specific SIP trunk
type SIPTrunkMetrics struct {
	SubClientID    string
	TrunkID        string
	TrunkName      string
	SBCGroupID     string
	Status         string
	LastRegistered time.Time
	LastOptions    time.Time
}

// MemoryMetrics holds memory usage statistics
type MemoryMetrics struct {
	TotalBytes   uint64
	UsedBytes    uint64
	UsagePercent float64
}

// DiskMetrics holds disk space statistics for a specific mount point
type DiskMetrics struct {
	MountPoint   string
	Filesystem   string
	TotalBytes   uint64
	UsedBytes    uint64
	UsagePercent float64
}

// MetricsCollector provides methods to update metrics
type MetricsCollector struct {
	server *TranslationServer
}

// NewMetricsCollector creates a new metrics collector
func (s *TranslationServer) NewMetricsCollector() {
	// Initialize content volume metrics on startup
	initContentVolumeMetrics()

	s.metricsCollector = &MetricsCollector{server: s}

	// Start system load metrics collector
	s.metricsCollector.StartSystemLoadMetricsCollector()

	// Start server metrics collection if enabled
	if serverBasicMetricsEnabled {
		s.metricsCollector.startServerMetricsCollection(context.Background())
		log.Info().Msg("Server basic metrics collection initialized")
	}
}

// StartServicePerformanceTimer starts a new performance timer
func (mc *MetricsCollector) StartServicePerformanceTimer(serviceType, vendor, operation, clientID, subClientID, languageCode, model string) interface{} {
	// Check if metrics are enabled
	if !metricsEnabled || !servicePerformanceMetricsEnabled {
		return nil
	}

	// Validate service type
	if err := validateServiceType(serviceType); err != nil {
		log.Warn().
			Str("service_type", serviceType).
			Err(err).
			Msg("Invalid service type provided to StartServicePerformanceTimer")
		return nil
	}

	// Check individual service type toggles
	switch serviceType {
	case "tts":
		if !ttsPerformanceMetricsEnabled {
			return nil
		}
	case "translation":
		if !translationPerformanceMetricsEnabled {
			return nil
		}
	case "api_call":
		if !apiPerformanceMetricsEnabled {
			return nil
		}
	default:
		if serviceType == "" {
			log.Warn().Msg("Empty service type provided to StartServicePerformanceTimer")
			return nil
		}
	}

	// Validate required fields
	if vendor == "" {
		log.Warn().Str("service_type", serviceType).Msg("Empty vendor provided to StartServicePerformanceTimer")
		return nil
	}

	if operation == "" {
		log.Warn().Str("service_type", serviceType).Msg("Empty operation provided to StartServicePerformanceTimer")
		return nil
	}

	return &ServicePerformanceTimer{
		startTime:    time.Now(),
		serviceType:  serviceType,
		vendor:       vendor,
		operation:    operation,
		clientID:     clientID,
		subClientID:  subClientID,
		languageCode: languageCode,
		model:        model,
	}
}

// RecordServicePerformance records the service performance metric
func (mc *MetricsCollector) RecordServicePerformance(timer interface{}) {
	if timer == nil {
		return
	}

	// Type assertion
	t, ok := timer.(*ServicePerformanceTimer)
	if !ok {
		log.Warn().Msg("Invalid timer type passed to RecordServicePerformance")
		return
	}

	// Check if metrics are enabled
	if !metricsEnabled || !servicePerformanceMetricsEnabled {
		log.Debug().Msg("Service performance metrics disabled by environment variables")
		return
	}

	// Validate service type
	if err := validateServiceType(t.serviceType); err != nil {
		log.Warn().
			Str("service_type", t.serviceType).
			Err(err).
			Msg("Invalid service type for metrics collection")
		return
	}

	// Check individual service type toggles
	switch t.serviceType {
	case "asr":
		if !asrPerformanceMetricsEnabled {
			return
		}
	case "tts":
		if !ttsPerformanceMetricsEnabled {
			return
		}
	case "translation":
		if !translationPerformanceMetricsEnabled {
			return
		}
	case "api_call":
		if !apiPerformanceMetricsEnabled {
			return
		}
	default:
		if t.serviceType == "" {
			log.Warn().Msg("Empty service type provided to RecordServicePerformance")
			return
		}
	}

	duration := time.Since(t.startTime).Seconds()

	log.Debug().
		Str("metric", "addi_service_performance").
		Str("service_type", t.serviceType).
		Str("vendor", t.vendor).
		Str("operation", t.operation).
		Float64("duration", duration).
		Msg("Recording service performance metric")

	// Record metric with error handling
	defer func() {
		if r := recover(); r != nil {
			log.Warn().
				Interface("panic", r).
				Str("service_type", t.serviceType).
				Msg("Failed to record service performance metric")
		}
	}()

	servicePerformanceHistogram.WithLabelValues(
		t.serviceType,
		t.vendor,
		t.operation,
		getClientNameFromID(t.clientID),
		getSubClientNameFromID(t.subClientID),
		t.languageCode,
		vm_host,
		t.model,
	).Observe(duration)
}

// validateServiceType validates if the service type is supported
func validateServiceType(serviceType string) error {
	validServiceTypes := []string{"asr", "tts", "translation", "api_call"}

	if serviceType == "" {
		return fmt.Errorf("service type cannot be empty")
	}

	for _, valid := range validServiceTypes {
		if serviceType == valid {
			return nil
		}
	}

	return fmt.Errorf("invalid service type: %s, must be one of: %v", serviceType, validServiceTypes)
}

// UpdateSIPTrunkStatus updates SIP trunk registration status
func (mc *MetricsCollector) UpdateSIPTrunkStatus(subClientID, trunkID, trunkName, status string, sbcGroupID int) {
	metricsMutex.Lock()
	defer metricsMutex.Unlock()

	key := fmt.Sprintf("%s_%s", subClientID, trunkID)

	// Update or create trunk metrics
	if trunk, exists := activeSIPTrunks[key]; exists {
		// Reset old status
		sipTrunkInfo.WithLabelValues(getSubClientNameFromID(trunk.SubClientID), trunk.TrunkID, trunk.TrunkName, trunk.Status, trunk.SBCGroupID, vm_host).Set(0)
	}

	// Set new status
	activeSIPTrunks[key] = &SIPTrunkMetrics{
		SubClientID: subClientID,
		TrunkID:     trunkID,
		TrunkName:   trunkName,
		SBCGroupID:  fmt.Sprintf("%d", sbcGroupID),
		Status:      status,
	}

	// Set metric value (1 for registered, 0 for unregistered)
	value := 0.0
	if status == "registered" {
		value = 1.0
		activeSIPTrunks[key].LastRegistered = time.Now()
	}

	sipTrunkInfo.WithLabelValues(getSubClientNameFromID(subClientID), trunkID, trunkName, status, fmt.Sprintf("%d", sbcGroupID), vm_host).Set(value)

	// Update active registrations gauge
	mc.updateActiveRegistrations(subClientID, trunkID)
}

// RecordOPTIONSLatency records the latency of OPTIONS ping
func (mc *MetricsCollector) RecordOPTIONSLatency(subClientID, trunkID, trunkName string, latency float64) {
	optionsPingLatency.WithLabelValues(getSubClientNameFromID(subClientID), trunkID, trunkName, vm_host).Observe(latency)

	metricsMutex.Lock()
	key := fmt.Sprintf("%s_%s", subClientID, trunkID)
	if trunk, exists := activeSIPTrunks[key]; exists {
		trunk.LastOptions = time.Now()
	}
	metricsMutex.Unlock()
}

// RecordCallStart records the start of a call
func (mc *MetricsCollector) RecordCallStart(subClientID, trunkID, trunkName, phoneNumber, direction string) {
	metricsMutex.Lock()
	defer metricsMutex.Unlock()

	key := fmt.Sprintf("%s_%s", subClientID, trunkID)
	activeCalls[key]++

	// Update active calls gauge
	activeGauge.WithLabelValues("calls", getSubClientNameFromID(subClientID), trunkID, trunkName, vm_host).Inc()
}

// RecordCallEnd records the end of a call with its status
func (mc *MetricsCollector) RecordCallEnd(subClientID, trunkID, trunkName, phoneNumber, direction, status string, dlpViolation bool) {
	metricsMutex.Lock()
	defer metricsMutex.Unlock()

	key := fmt.Sprintf("%s_%s", subClientID, trunkID)
	if count, exists := activeCalls[key]; exists && count > 0 {
		activeCalls[key]--
		activeGauge.WithLabelValues("calls", getSubClientNameFromID(subClientID), trunkID, trunkName, vm_host).Dec()
	}

	// Hash phone number for privacy and cardinality control
	phoneHash := hashPhoneNumber(phoneNumber)
	dlpStr := "false"
	if dlpViolation {
		dlpStr = "true"
	}

	// Increment call counter
	callsTotal.WithLabelValues(getSubClientNameFromID(subClientID), trunkID, trunkName, phoneHash, direction, status, dlpStr, vm_host).Inc()
}

// RecordASRRequest records an ASR request
func (mc *MetricsCollector) RecordASRRequest(subClientID, vendor, dialect string, success bool, confidence float64) {
	status := "success"
	if !success {
		status = "failed"
	}

	serviceRequestsTotal.WithLabelValues(getSubClientNameFromID(subClientID), "asr", vendor, dialect, "", status, vm_host).Inc()

	if success && confidence > 0 {
		asrConfidenceScore.WithLabelValues(getSubClientNameFromID(subClientID), vendor, dialect, vm_host).Observe(confidence)
	}
}

// RecordTTSRequest records a TTS request
func (mc *MetricsCollector) RecordTTSRequest(subClientID, vendor, dialect, gender string, success bool, duration float64) {
	status := "success"
	if !success {
		status = "failed"
	}

	serviceRequestsTotal.WithLabelValues(getSubClientNameFromID(subClientID), "tts", vendor, dialect, gender, status, vm_host).Inc()

	if success && duration > 0 {
		processingDuration.WithLabelValues(getSubClientNameFromID(subClientID), "tts", vendor, vm_host).Observe(duration)
	}
}

// RecordTranslationRequest records a translation request
func (mc *MetricsCollector) RecordTranslationRequest(subClientID, vendor string, sourceDialect, targetDialect string, success bool, charCount int) {
	status := "success"
	if !success {
		status = "failed"
	}

	// Combine source and target dialects for the dialect label
	dialectPair := fmt.Sprintf("%s->%s", sourceDialect, targetDialect)
	serviceRequestsTotal.WithLabelValues(getSubClientNameFromID(subClientID), "translation", vendor, dialectPair, "", status, vm_host).Inc()

	if success && charCount > 0 {
		dataProcessedTotal.WithLabelValues(getSubClientNameFromID(subClientID), "characters_translated", vm_host).Add(float64(charCount))
	}
}

// UpdateActiveConnections updates the number of active SIP connections
func (mc *MetricsCollector) UpdateActiveConnections(subClientID string, count int) {
	activeGauge.WithLabelValues("connections", getSubClientNameFromID(subClientID), "", "", vm_host).Set(float64(count))
}

// Helper functions

// getEnvBool gets a boolean environment variable with default value
func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		log.Warn().Str("key", key).Str("value", value).Msg("Invalid boolean environment variable, using default")
		return defaultValue
	}

	return boolValue
}

// hashPhoneNumber creates a consistent hash of a phone number for privacy
func hashPhoneNumber(phoneNumber string) string {
	// Remove any non-digit characters
	cleaned := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phoneNumber)

	// Hash the cleaned number
	h := sha256.New()
	h.Write([]byte(cleaned))
	hash := hex.EncodeToString(h.Sum(nil))

	// Return first 8 characters of hash for brevity
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

// updateActiveRegistrations counts and updates active registrations for a subclient
// Helper function to get trunk name from trunk ID for metrics
// Uses existing cache and fallback logic
func getTrunkNameFromID(trunkID string) string {
	// Try to get from cache first
	if cachedName, found := trunkNameCache.Get(trunkID); found {
		return cachedName
	}

	// Fallback to formatted trunk ID
	return fmt.Sprintf("trunk_%s", trunkID)
}

// Helper function to get client name from client ID for metrics
// Uses existing in-memory client map with fallback to ID
func getClientNameFromID(clientID string) string {
	if client, ok := Tables.Clients[clientID]; ok && client != nil && client.ClientName != "" {
		return client.ClientName
	}
	return clientID // fallback
}

// Helper function to get subclient name from subclient ID for metrics
// Uses existing in-memory subclient map with fallback to ID
func getSubClientNameFromID(subClientID string) string {
	if subclient, ok := Tables.SubClients[subClientID]; ok && subclient != nil && subclient.SubClientName != "" {
		return subclient.SubClientName
	}
	return subClientID // fallback
}

func (mc *MetricsCollector) updateActiveRegistrations(subClientID, trunk_id string) {
	count := 0
	// Try to get trunk name from activeSIPTrunks first (same as calls)
	var trunkName string
	key := fmt.Sprintf("%s_%s", subClientID, trunk_id)
	if trunk, exists := activeSIPTrunks[key]; exists && trunk.TrunkName != "" {
		trunkName = trunk.TrunkName
	} else {
		trunkName = getTrunkNameFromID(trunk_id)
	}

	for _, trunk := range activeSIPTrunks {
		if trunk.SubClientID == subClientID && trunk.Status == "registered" {
			count++
		}
	}
	activeGauge.WithLabelValues("registrations", getSubClientNameFromID(subClientID), trunk_id, trunkName, vm_host).Set(float64(count))
}

// GetPhoneNumbersPerSubclient returns count of phone numbers per subclient and trunk
func (mc *MetricsCollector) GetPhoneNumbersPerSubclient() map[string]map[string]int {
	result := make(map[string]map[string]int)

	// Iterate through Tables.ClientTelMapping
	for subClientID, mapping := range Tables.ClientTelMapping {
		if mapping == nil || mapping.TelNumbers == nil {
			continue
		}

		if _, exists := result[subClientID]; !exists {
			result[subClientID] = make(map[string]int)
		}

		// Count phone numbers
		for phoneNumber, directory := range mapping.TelNumbers {
			if directory != nil {
				// Get trunk from directory or default
				trunkID := "default"
				if directory.OutboundTrunk != "" {
					trunkID = directory.OutboundTrunk
				}
				result[subClientID][trunkID]++
			}
			_ = phoneNumber // avoid unused variable
		}
	}

	return result
}

// InitializePhoneNumberMetrics initializes phone number counts at startup
func (mc *MetricsCollector) InitializePhoneNumberMetrics() {
	counts := mc.GetPhoneNumbersPerSubclient()

	for subClientID, trunkCounts := range counts {
		total := 0
		for trunkID, count := range trunkCounts {
			// Set the gauge for this subclient/trunk combination
			trunkName := getTrunkNameFromID(trunkID)
			activeGauge.WithLabelValues("phone_numbers", getSubClientNameFromID(subClientID), trunkID, trunkName, vm_host).Set(float64(count))
			total += count
		}
		// Also set total for subclient
		activeGauge.WithLabelValues("phone_numbers_total", getSubClientNameFromID(subClientID), "", "", vm_host).Set(float64(total))
	}
}

// RecordAudioProcessed records audio duration processed
func (mc *MetricsCollector) RecordAudioProcessed(subClientID string, durationSeconds float64) {
	dataProcessedTotal.WithLabelValues(getSubClientNameFromID(subClientID), "audio_seconds", vm_host).Add(durationSeconds)
}

// RecordRequestDuration records the duration of an HTTP request
func (mc *MetricsCollector) RecordRequestDuration(subClientID, endpoint string, duration float64) {
	processingDuration.WithLabelValues(getSubClientNameFromID(subClientID), "request", endpoint, vm_host).Observe(duration)
}

// RecordCharactersTranslated records characters translated count
func (mc *MetricsCollector) RecordCharactersTranslated(subClientID string, charCount float64) {
	dataProcessedTotal.WithLabelValues(getSubClientNameFromID(subClientID), "characters_translated", vm_host).Add(charCount)
}

// Shutdown gracefully shuts down the metrics collector
func (mc *MetricsCollector) Shutdown() {
	log.Info().Msg("Shutting down Prometheus metrics collector")

	// Stop system load metrics collector ticker if running
	if mc.server.systemLoadMetricsCollectorTicker != nil {
		mc.server.systemLoadMetricsCollectorTicker.Stop()
		mc.server.systemLoadMetricsCollectorTicker = nil
		log.Info().Msg("System load metrics collector stopped")
	}

	// Stop server metrics collection if enabled
	if serverBasicMetricsEnabled {
		mc.stopServerMetricsCollection()

	}

	mc.Reset()
	log.Info().Msg("Prometheus metrics collector shutdown completed")

	// Cleanup content volume metrics
	CleanupContentVolumeMetrics()
}

// Reset resets all metrics (useful for testing or restart scenarios)
func (mc *MetricsCollector) Reset() {
	activeSIPTrunks = make(map[string]*SIPTrunkMetrics)
	activeCalls = make(map[string]int)
	vendorErrorMetricsEnabled = false
}

// StartSystemLoadMetricsCollector starts the system load metrics collection
func (mc *MetricsCollector) StartSystemLoadMetricsCollector() {
	// Check if metrics are enabled
	if !metricsEnabled || !serverLoadMetricsEnabled {
		log.Info().Msg("System load metrics collection disabled")
		return
	}

	// Create a ticker for 5-minute intervals
	ticker := time.NewTicker(5 * time.Minute)
	mc.server.systemLoadMetricsCollectorTicker = ticker

	// Update metrics once immediately
	mc.updateSystemLoadMetrics()

	// Start background collection goroutine
	go func() {
		for range ticker.C {
			mc.updateSystemLoadMetrics()
		}
	}()

	log.Info().Msg("System load metrics collector started")
}

// updateSystemLoadMetrics collects system load metrics and updates Prometheus metrics
func (mc *MetricsCollector) updateSystemLoadMetrics() {
	metricsMutex.Lock()
	defer metricsMutex.Unlock()

	// Use a recovery mechanism to ensure that failures in individual metrics
	// don't prevent others from being updated
	defer func() {
		if r := recover(); r != nil {
			log.Error().
				Interface("panic", r).
				Msg("Recovered from panic in system metrics collection")
		}
	}()

	// Track overall collection success/failure
	failureCount := 0
	totalMetrics := 5 // Load avg, CPU wait, Context switches, Process counts, Uptime

	// Collect and update load averages
	if load1, load5, load15, err := collectLoadAverages(); err == nil {
		serverLoadAverage.WithLabelValues(vm_host, "1m").Set(load1)
		serverLoadAverage.WithLabelValues(vm_host, "5m").Set(load5)
		serverLoadAverage.WithLabelValues(vm_host, "15m").Set(load15)

		log.Debug().
			Float64("load1", load1).
			Float64("load5", load5).
			Float64("load15", load15).
			Msg("Updated system load average metrics")
	} else {
		// Even if there was an error, we still use the returned values
		// which could be fallback values
		serverLoadAverage.WithLabelValues(vm_host, "1m").Set(load1)
		serverLoadAverage.WithLabelValues(vm_host, "5m").Set(load5)
		serverLoadAverage.WithLabelValues(vm_host, "15m").Set(load15)

		// Error is already logged in the collectLoadAverages function
		failureCount++
	}

	// Collect and update CPU wait times
	if iowait, steal, idle, err := collectCPUWaitTimes(); err == nil {
		cpuWaitTime.WithLabelValues(vm_host, "iowait").Set(iowait)
		cpuWaitTime.WithLabelValues(vm_host, "steal").Set(steal)
		cpuWaitTime.WithLabelValues(vm_host, "idle").Set(idle)

		log.Debug().
			Float64("iowait", iowait).
			Float64("steal", steal).
			Float64("idle", idle).
			Msg("Updated CPU wait percent metrics")
	} else {
		// Even on error, use the returned values (which might be fallbacks)
		cpuWaitTime.WithLabelValues(vm_host, "iowait").Set(iowait)
		cpuWaitTime.WithLabelValues(vm_host, "steal").Set(steal)
		cpuWaitTime.WithLabelValues(vm_host, "idle").Set(idle)
		// Error is already logged in the collection function
		failureCount++
	}

	// Collect and update context switches
	if contextSwitches, err := collectContextSwitches(); err == nil {
		// Only add the delta for context switches
		contextSwitchesTotal.WithLabelValues(vm_host).Add(float64(contextSwitches))

		log.Debug().
			Uint64("context_switches", contextSwitches).
			Msg("Updated server context switches metrics")
	} else {
		// For counters, don't update with fallbacks to avoid double counting
		// Error is already logged in the collection function
		failureCount++
	}

	// Collect and update process and thread counts
	if processCounts, err := collectProcessCounts(); err == nil {
		processCount.WithLabelValues(vm_host, "running").Set(float64(processCounts.Running))
		processCount.WithLabelValues(vm_host, "sleeping").Set(float64(processCounts.Sleeping))
		processCount.WithLabelValues(vm_host, "zombie").Set(float64(processCounts.Zombie))
		processCount.WithLabelValues(vm_host, "stopped").Set(float64(processCounts.Stopped))
		threadCount.WithLabelValues(vm_host).Set(float64(processCounts.Threads))

		log.Debug().
			Int("processes_total", processCounts.Total).
			Int("threads_total", processCounts.Threads).
			Msg("Updated server processes and threads metrics")
	} else if processCounts != nil {
		// Even on error, use the returned values if they're available
		processCount.WithLabelValues(vm_host, "running").Set(float64(processCounts.Running))
		processCount.WithLabelValues(vm_host, "sleeping").Set(float64(processCounts.Sleeping))
		processCount.WithLabelValues(vm_host, "zombie").Set(float64(processCounts.Zombie))
		processCount.WithLabelValues(vm_host, "stopped").Set(float64(processCounts.Stopped))
		threadCount.WithLabelValues(vm_host).Set(float64(processCounts.Threads))
		// Error is already logged in the collection function
		failureCount++
	}

	// Collect and update system uptime and boot time
	if uptime, bootTime, err := collectSystemUptime(); err == nil {
		systemUptime.WithLabelValues(vm_host).Set(uptime)
		systemBootTime.WithLabelValues(vm_host).Set(float64(bootTime))

		log.Debug().
			Float64("uptime_seconds", uptime).
			Int64("boot_time", bootTime).
			Msg("Updated server uptime metrics")
	} else {
		// Even on error, use the returned values (which might be fallbacks)
		systemUptime.WithLabelValues(vm_host).Set(uptime)
		systemBootTime.WithLabelValues(vm_host).Set(float64(bootTime))
		// Error is already logged in the collection function
		failureCount++
	}

	// Log a critical error if all metrics collection failed
	if failureCount == totalMetrics {
		log.Error().
			Int("failed_metrics", failureCount).
			Msg("System load metrics collection system failed completely - metrics endpoint will show default values")
	} else if failureCount > 0 {
		log.Warn().
			Int("failed_metrics", failureCount).
			Int("total_metrics", totalMetrics).
			Msg("Some system load metrics collection failed - partial metrics will be available")
	}
}
