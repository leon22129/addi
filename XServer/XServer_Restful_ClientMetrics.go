// XServer_Restful_ClientMetrics.go
package XServer

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// ClientMetricsService instance
var (
	clientMetricsService *ClientMetricsService
)

// Web_ClientMetrics_Status returns the status of the client metrics service
func (s *TranslationServer) Web_ClientMetrics_Status(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	start := time.Now()

	if clientMetricsService == nil {
		log.Error().
			Str("endpoint", "client_metrics_status").
			Dur("duration", time.Since(start)).
			Msg("Client metrics service not initialized")
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	config := clientMetricsService.GetConfig()
	status := map[string]interface{}{
		"enabled":   config.Enabled,
		"running":   clientMetricsService.IsRunning(),
		"namespace": config.MetricsNamespace,
		"timestamp": time.Now().UTC(),
	}

	log.Debug().
		Str("endpoint", "client_metrics_status").
		Dur("duration", time.Since(start)).
		Bool("enabled", config.Enabled).
		Bool("running", clientMetricsService.IsRunning()).
		Msg("Client metrics status retrieved successfully")

	s.WebResponseOK(w, status)
}

// Web_ClientMetrics_Refresh forces a refresh of client metrics
func (s *TranslationServer) Web_ClientMetrics_Refresh(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	start := time.Now()

	if clientMetricsService == nil {
		log.Error().
			Str("endpoint", "client_metrics_refresh").
			Dur("duration", time.Since(start)).
			Msg("Client metrics service not initialized")
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	if !clientMetricsService.IsRunning() {
		log.Warn().
			Str("endpoint", "client_metrics_refresh").
			Dur("duration", time.Since(start)).
			Msg("Refresh request rejected - service not running")
		s.WebResponseServerError(w, "Client metrics service is not running")
		return
	}

	refreshStart := time.Now()
	if err := clientMetricsService.ForceRefresh(); err != nil {
		refreshDuration := time.Since(refreshStart)
		totalDuration := time.Since(start)
		log.Error().
			Err(err).
			Str("endpoint", "client_metrics_refresh").
			Dur("refreshDuration", refreshDuration).
			Dur("totalDuration", totalDuration).
			Msg("Failed to refresh client metrics")
		s.WebResponseServerError(w, "Failed to refresh metrics: "+err.Error())
		return
	}
	refreshDuration := time.Since(refreshStart)

	totalDuration := time.Since(start)
	log.Info().
		Str("endpoint", "client_metrics_refresh").
		Dur("refreshDuration", refreshDuration).
		Dur("totalDuration", totalDuration).
		Str("trigger", "manual_api_request").
		Msg("Client metrics refreshed successfully via API")

	s.WebResponseOK(w, map[string]interface{}{
		"status":           "success",
		"message":          "Client metrics refreshed successfully",
		"refresh_duration": refreshDuration.String(),
		"total_duration":   totalDuration.String(),
		"timestamp":        time.Now().UTC(),
	})
}

// Web_ClientMetrics_Data returns the current metrics data
func (s *TranslationServer) Web_ClientMetrics_Data(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	start := time.Now()

	if clientMetricsService == nil {
		log.Error().
			Str("endpoint", "client_metrics_data").
			Dur("duration", time.Since(start)).
			Msg("Client metrics service not initialized")
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	dataFetchStart := time.Now()
	data, err := clientMetricsService.GetMetricsData()
	if err != nil {
		dataFetchDuration := time.Since(dataFetchStart)
		totalDuration := time.Since(start)
		log.Error().
			Err(err).
			Str("endpoint", "client_metrics_data").
			Dur("dataFetchDuration", dataFetchDuration).
			Dur("totalDuration", totalDuration).
			Msg("Failed to get metrics data")
		s.WebResponseServerError(w, "Failed to get metrics data: "+err.Error())
		return
	}
	dataFetchDuration := time.Since(dataFetchStart)

	response := map[string]interface{}{
		"data": data,
		"metadata": map[string]interface{}{
			"timestamp":           time.Now().UTC(),
			"data_fetch_duration": dataFetchDuration.String(),
		},
		"status": "success",
	}

	totalDuration := time.Since(start)
	log.Debug().
		Str("endpoint", "client_metrics_data").
		Dur("dataFetchDuration", dataFetchDuration).
		Dur("totalDuration", totalDuration).
		Int64("activeClients", data.ActiveClients).
		Int64("deletedClients", data.DeletedClients).
		Int("subclientCounts", len(data.SubclientCounts)).
		Int("clientCreations", len(data.ClientCreations)).
		Msg("Client metrics data retrieved successfully")

	s.WebResponseOK(w, response)
}

// Web_ClientMetrics_Start starts the client metrics service
func (s *TranslationServer) Web_ClientMetrics_Start(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	if clientMetricsService == nil {
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	if clientMetricsService.IsRunning() {
		s.WebResponseConflictError(w, "Client metrics service is already running")
		return
	}

	config := clientMetricsService.GetConfig()
	if !config.Enabled {
		s.WebResponseServerError(w, "Client metrics service is disabled in configuration")
		return
	}

	ctx := r.Context()
	if err := clientMetricsService.Start(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to start client metrics service")
		s.WebResponseServerError(w, "Failed to start metrics service: "+err.Error())
		return
	}

	s.WebResponseOK(w, map[string]interface{}{
		"status":    "success",
		"message":   "Client metrics service started successfully",
		"timestamp": time.Now().UTC(),
	})
}

// Web_ClientMetrics_Stop stops the client metrics service
func (s *TranslationServer) Web_ClientMetrics_Stop(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	if clientMetricsService == nil {
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	if !clientMetricsService.IsRunning() {
		s.WebResponseConflictError(w, "Client metrics service is not running")
		return
	}

	if err := clientMetricsService.Stop(); err != nil {
		log.Error().Err(err).Msg("Failed to stop client metrics service")
		s.WebResponseServerError(w, "Failed to stop metrics service: "+err.Error())
		return
	}

	s.WebResponseOK(w, map[string]interface{}{
		"status":    "success",
		"message":   "Client metrics service stopped successfully",
		"timestamp": time.Now().UTC(),
	})
}

// Web_ClientMetrics_Config returns the current configuration
func (s *TranslationServer) Web_ClientMetrics_Config(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	if clientMetricsService == nil {
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	config := clientMetricsService.GetConfig()

	response := map[string]interface{}{
		"config": map[string]interface{}{
			"CLIENT_METRICS_ENABLED":          config.Enabled,
			"CLIENT_METRICS_REFRESH_INTERVAL": config.RefreshInterval.String(),
			"CLIENT_METRICS_INCLUDE_DELETED":  config.IncludeDeleted,
			"CLIENT_METRICS_NAMESPACE":        config.MetricsNamespace,
		},
		"status":    "success",
		"timestamp": time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Web_ClientMetrics_Reset resets all metrics (useful for testing)
func (s *TranslationServer) Web_ClientMetrics_Reset(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	if clientMetricsService == nil {
		s.WebResponseServerError(w, "Client metrics service not initialized")
		return
	}

	config := clientMetricsService.GetConfig()
	if !config.Enabled {
		s.WebResponseServerError(w, "Client metrics service is disabled")
		return
	}

	clientMetricsService.ResetMetrics()

	s.WebResponseOK(w, map[string]interface{}{
		"status":    "success",
		"message":   "Client metrics reset successfully",
		"timestamp": time.Now().UTC(),
	})
}

// InitializeClientMetricsService initializes the client metrics service with the database
func (s *TranslationServer) InitializeClientMetricsService() {
	if s.db == nil {
		log.Error().Msg("Database connection not available for client metrics service")
		return
	}

	// Get the underlying GORM DB instance
	gormDB, ok := s.db.(*gorm.DB)
	if !ok {
		log.Error().Msg("Failed to get GORM database instance for client metrics")
		return
	}

	// Create service instance
	clientMetricsService = NewClientMetricsService(gormDB)

	// Start the service if enabled
	config := clientMetricsService.GetConfig()
	if config.Enabled {
		ctx := context.Background()
		if err := clientMetricsService.Start(ctx); err != nil {
			log.Error().Err(err).Msg("Failed to start client metrics service")
			return
		}
		log.Info().Msg("Client metrics service started automatically")
		log.Info().Msg("Client metrics service initialized successfully")
	} else {
		log.Info().Msg("Client metrics service initialized but not started (disabled in config)")
		return
	}
}

// ShutdownClientMetricsService gracefully shuts down the client metrics service
func (s *TranslationServer) ShutdownClientMetricsService() {
	if clientMetricsService == nil {
		return
	}

	if clientMetricsService.IsRunning() {
		log.Info().Msg("Shutting down client metrics service")
		if err := clientMetricsService.Stop(); err != nil {
			log.Error().Err(err).Msg("Error stopping client metrics service")
			return
		}
	}

	clientMetricsService = nil
	log.Info().Msg("Client metrics service shutdown completed")
}
