package XServer

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// NetworkMetricsStatusResponse represents the network metrics status response
type NetworkMetricsStatusResponse struct {
	Enabled               bool   `json:"enabled"`
	CollectorRunning      bool   `json:"collector_running"`
	CollectionInterval    string `json:"collection_interval"`
	ExcludeLoopback       bool   `json:"exclude_loopback"`
	ExcludeVirtual        bool   `json:"exclude_virtual"`
	MinInterfaceSpeedMbps uint64 `json:"min_interface_speed_mbps"`
	VMHost                string `json:"vm_host,omitempty"`
}

// Rest_NetworkMetrics_Status returns the current status of network metrics collection
func (s *TranslationServer) Rest_NetworkMetrics_Status(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	status := s.GetNetworkMetricsStatus()

	response := NetworkMetricsStatusResponse{
		Enabled:               status["enabled"].(bool),
		CollectorRunning:      status["collector_running"].(bool),
		CollectionInterval:    status["collection_interval"].(string),
		ExcludeLoopback:       status["exclude_loopback"].(bool),
		ExcludeVirtual:        status["exclude_virtual"].(bool),
		MinInterfaceSpeedMbps: status["min_interface_speed_mbps"].(uint64),
	}

	if vmHost, exists := status["vm_host_name"]; exists {
		response.VMHost = vmHost.(string)
	}

	s.WebResponseOK(w, response)
}

// Rest_NetworkMetrics_Restart restarts the network metrics collection
func (s *TranslationServer) Rest_NetworkMetrics_Restart(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	config := GetNetworkMetricsConfig()

	if !config.Enabled {
		s.WebResponseMalformedRequest(w, "Network metrics are disabled via environment variable")
		return
	}

	// Stop existing collector if running
	if s.networkMetricsCollector != nil {
		s.networkMetricsCollector.Stop()
	}

	// Start new collector
	s.networkMetricsCollector = NewNetworkMetricsCollector(s.vmHost, config)
	s.networkMetricsCollector.Start()

	log.Info().Msg("Network metrics collection restarted")

	response := map[string]string{
		"message": "Network metrics collection restarted successfully",
		"status":  "running",
	}

	s.WebResponseOK(w, response)
}

// GetNetworkMetricsStatus returns current network metrics status
func (s *TranslationServer) GetNetworkMetricsStatus() map[string]interface{} {
	status := make(map[string]interface{})

	config := GetNetworkMetricsConfig()
	status["enabled"] = config.Enabled
	status["collection_interval"] = config.CollectionInterval.String()
	status["exclude_loopback"] = config.ExcludeLoopback
	status["exclude_virtual"] = config.ExcludeVirtual
	status["min_interface_speed_mbps"] = config.MinInterfaceSpeed

	if s.networkMetricsCollector != nil && config.Enabled {
		status["collector_running"] = true
		status["vm_host_name"] = s.vmHost
	} else {
		status["collector_running"] = false
	}

	return status
}
