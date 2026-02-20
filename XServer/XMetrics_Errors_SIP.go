package XServer

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"gorm.io/gorm"

	"github.com/rs/zerolog/log"
)

// ****CODE CHANGE ****
// Global variable for VM hostname - this should be initialized at startup
// var vm_host string = "unknown-host"

var (
	// New counter metric for SIP response codes
	sipResponseCodeTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "sip_response_code_total",
		Help: "Total number of SIP response codes received",
	}, []string{"subclient_name", "trunk_id", "vm_host_name", "sip_code", "method"})

	// Mutex for thread-safe SIP metrics operations
	sipMetricsMutex sync.RWMutex

	// Flag to track if SIP metrics are enabled
	sipMetricsEnabled = true
)

// InitializeSIPMetrics initializes SIP metrics configuration
func InitializeSIPMetrics() {
	// Check environment variable
	sipMetricsEnv := os.Getenv("SIP_METRICS_ENABLED")
	if sipMetricsEnv != "" {
		enabled, err := strconv.ParseBool(sipMetricsEnv)
		if err != nil {
			log.Warn().Str("value", sipMetricsEnv).Msg("Invalid SIP_METRICS_ENABLED value, defaulting to true")
			sipMetricsEnabled = true
		} else {
			sipMetricsEnabled = enabled
		}
	}

	// Check general metrics enabled flag
	metricsEnabledEnv := os.Getenv("METRICS_ENABLED")
	if metricsEnabledEnv != "" {
		enabled, err := strconv.ParseBool(metricsEnabledEnv)
		if err != nil {
			log.Warn().Str("value", metricsEnabledEnv).Msg("Invalid METRICS_ENABLED value")
		} else if !enabled {
			// If general metrics are disabled, disable SIP metrics too
			sipMetricsEnabled = false
		}
	}

	log.Info().Bool("enabled", sipMetricsEnabled).Msg("SIP metrics initialization complete")
}

// RecordSIPResponseCode records a SIP response code metric
func (mc *MetricsCollector) RecordSIPResponseCode(subClientID, trunkID, sipCode, method string) {
	if !sipMetricsEnabled {
		return
	}

	sipMetricsMutex.Lock()
	defer sipMetricsMutex.Unlock()

	// Get vm_host from global variable
	vmHost := vm_host
	if vmHost == "" {
		vmHost = "unknown-host"
	}

	// Get subclient name from ID using in-memory map lookup
	subClientName := getSubClientNameFromID(subClientID)

	// Sanitize labels to ensure valid Prometheus format
	subClientName = sanitizeLabel(subClientName)
	trunkID = sanitizeLabel(trunkID)
	sipCode = sanitizeLabel(sipCode)
	method = sanitizeLabel(method)

	// Increment the counter
	sipResponseCodeTotal.WithLabelValues(subClientName, trunkID, vmHost, sipCode, method).Inc()

	log.Debug().
		Str("subclient", subClientName).
		Str("trunk_id", trunkID).
		Str("vm_host_name", vmHost).
		Str("sip_code", sipCode).
		Str("method", method).
		Msg("SIP response code metric recorded")
}

// sanitizeLabel sanitizes a label value for Prometheus
func sanitizeLabel(label string) string {
	if label == "" {
		return "unknown"
	}
	// Prometheus labels should not contain special characters
	// This is a simple implementation - extend as needed
	// TO-DO
	sanitized := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(label, "_")
	return sanitized
}

// HandleSIPResponse processes and records metrics for SIP responses in dialog sessions
func (s *TranslationServer) HandleSIPResponse(res *sip.Response, callID string) {
	if res == nil || s.metricsCollector == nil {
		return
	}

	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in HandleSIPResponse")
		}
	}()

	// Extract SIP code
	sipCode := strconv.Itoa(int(res.StatusCode))

	// Extract method from CSeq header
	method := "UNKNOWN"
	if cseq := res.GetHeader("CSeq"); cseq != nil {
		// CSeq format is "sequence_number METHOD"
		parts := strings.Fields(cseq.Value())
		if len(parts) >= 2 {
			method = parts[1]
		}
	}

	// Get dialog information
	dialog, exists := s.Calls[callID]
	if !exists {
		log.Debug().Str("callid", callID).Msg("Dialog not found for SIP response metric")
		return
	}

	// Get subclient name
	subClientName := "unknown"
	if dialog.SubClientID != "" {
		if subClient := Tables.SubClients[dialog.SubClientID]; subClient != nil {
			subClientName = subClient.SubClientName
			if subClientName == "" {
				subClientName = dialog.SubClientID
			}
		} else {
			// If subclient not found in table, query database
			if s.Config.UseDB && s.db != nil {
				subClientName = s.getSubClientNameFromDB(dialog.SubClientID)
			}
		}
	}

	// Get trunk ID
	trunkID := "unknown"
	if dialog.OrigSIPTrunk != "" {
		if trunk := Tables.SIPTrunks[dialog.OrigSIPTrunk]; trunk != nil {
			if trunk.TrunkName != "" {
				trunkID = trunk.TrunkName
			} else {
				trunkID = dialog.OrigSIPTrunk
			}
		} else {
			trunkID = dialog.OrigSIPTrunk
		}
	}

	// Record the SIP response metric ***********
	s.metricsCollector.RecordSIPResponseCode(subClientName, trunkID, sipCode, method)

	log.Debug().
		Str("callid", callID).
		Str("subclient", subClientName).
		Str("trunk_id", trunkID).
		Str("sip_code", sipCode).
		Str("method", method).
		Msg("Dialog SIP response code recorded")
}

// Helper function to get subclient name from database
func (s *TranslationServer) getSubClientNameFromDB(subClientID string) string {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Str("subclient_id", subClientID).Msg("Panic in getSubClientNameFromDB")
		}
	}()

	if s.db == nil {
		return subClientID
	}

	var subClientName string
	query := "SELECT sub_client_name FROM subclient WHERE id = ?"

	err := s.db.(*gorm.DB).Raw(query, subClientID).Row().Scan(&subClientName)
	if err != nil {
		log.Warn().Err(err).Str("subclient_id", subClientID).Msg("Failed to get subclient name from DB")
		return subClientID
	}

	if subClientName == "" {
		return subClientID
	}

	return subClientName
}

// WrapDialogClient wraps a DialogClient to intercept responses
func (s *TranslationServer) WrapDialogClient(client *sipgo.DialogClient) *sipgo.DialogClient {
	// This would require modifying the dialog client creation
	// For now, we'll handle responses in the existing code paths
	return client
}
