// XServer_Metrics_Clients.go
package XServer

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"Translator/XSERVICE/CONFIG"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// ClientMetricsConfig holds configuration for client metrics collection
type ClientMetricsConfig struct {
	Enabled          bool          `json:"enabled"`
	RefreshInterval  time.Duration `json:"refresh_interval"`
	IncludeDeleted   bool          `json:"include_deleted"`
	MetricsNamespace string        `json:"metrics_namespace"`
}

// ClientMetricsService manages client metrics collection
type ClientMetricsService struct {
	config *ClientMetricsConfig
	db     *gorm.DB

	// Prometheus metrics
	clientTotalGauge     *prometheus.GaugeVec
	subclientTotalGauge  *prometheus.GaugeVec
	clientCreatedCounter *prometheus.CounterVec

	// Internal state
	mu                   sync.RWMutex
	isRunning            bool
	stopChan             chan struct{}
	wg                   sync.WaitGroup
	clientCreationCounts map[string]float64
}

// MetricsData holds the collected metrics data
type MetricsData struct {
	ActiveClients   int64
	DeletedClients  int64
	TotalClients    int64
	SubclientCounts []SubclientMetric
	ClientCreations []ClientCreationMetric
}

// SubclientMetric represents subclient metrics data
type SubclientMetric struct {
	ClientID   string
	ClientName string
	LOB        string
	Status     string
	Count      int64
}

// ClientCreationMetric represents client creation data
type ClientCreationMetric struct {
	ClientName   string
	CreatedCount int64
}

// loadClientMetricsConfig loads configuration from environment variables
func loadClientMetricsConfig() *ClientMetricsConfig {
	config := &ClientMetricsConfig{
		Enabled:          true,
		RefreshInterval:  30 * time.Second,
		IncludeDeleted:   true,
		MetricsNamespace: "addi",
	}

	// CLIENT_METRICS_ENABLED
	if enabled := os.Getenv("CLIENT_METRICS_ENABLED"); enabled != "" {
		if parsed, err := strconv.ParseBool(enabled); err == nil {
			config.Enabled = parsed
		} else {
			log.Warn().Str("value", enabled).Msg("Invalid CLIENT_METRICS_ENABLED, using default: true")
		}
	}

	// CLIENT_METRICS_REFRESH_INTERVAL
	if intervalStr := os.Getenv("CLIENT_METRICS_REFRESH_INTERVAL"); intervalStr != "" {
		if interval, err := time.ParseDuration(intervalStr); err == nil {
			config.RefreshInterval = interval
		} else {
			log.Warn().Str("value", intervalStr).Msg("Invalid CLIENT_METRICS_REFRESH_INTERVAL, using default: 30s")
		}
	}

	// CLIENT_METRICS_INCLUDE_DELETED
	if includeDeleted := os.Getenv("CLIENT_METRICS_INCLUDE_DELETED"); includeDeleted != "" {
		if parsed, err := strconv.ParseBool(includeDeleted); err == nil {
			config.IncludeDeleted = parsed
		} else {
			log.Warn().Str("value", includeDeleted).Msg("Invalid CLIENT_METRICS_INCLUDE_DELETED, using default: true")
		}
	}

	// CLIENT_METRICS_NAMESPACE
	if namespace := os.Getenv("CLIENT_METRICS_NAMESPACE"); namespace != "" {
		config.MetricsNamespace = namespace
	}

	log.Info().
		Bool("enabled", config.Enabled).
		Dur("refreshInterval", config.RefreshInterval).
		Bool("includeDeleted", config.IncludeDeleted).
		Str("namespace", config.MetricsNamespace).
		Msg("Client metrics configuration loaded")

	return config
}

// NewClientMetricsService creates a new client metrics service
func NewClientMetricsService(db *gorm.DB) *ClientMetricsService {
	config := loadClientMetricsConfig()

	service := &ClientMetricsService{
		config:               config,
		db:                   db,
		stopChan:             make(chan struct{}),
		clientCreationCounts: make(map[string]float64),
	}

	if config.Enabled {
		service.initMetrics()
	}

	return service
}

// initMetrics initializes Prometheus metrics
func (s *ClientMetricsService) initMetrics() {
	s.clientTotalGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: s.config.MetricsNamespace,
			Name:      "client_total_count",
			Help:      "Total number of clients in the system",
		},
		[]string{"status"},
	)

	s.subclientTotalGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: s.config.MetricsNamespace,
			Name:      "subclient_total_count",
			Help:      "Total number of subclients per client and line of business",
		},
		[]string{"client_id", "client_name", "lob", "status"},
	)

	s.clientCreatedCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: s.config.MetricsNamespace,
			Name:      "client_created_total",
			Help:      "Total number of clients created",
		},
		[]string{"client_name"},
	)

	log.Info().Msg("Client metrics initialized successfully")
}

// Start begins the metrics collection process
func (s *ClientMetricsService) Start(ctx context.Context) error {
	if !s.config.Enabled {
		log.Info().Msg("Client metrics collection is disabled")
		return nil
	}

	if s.db == nil {
		return fmt.Errorf("database connection is required for client metrics")
	}

	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return fmt.Errorf("client metrics service is already running")
	}
	s.isRunning = true
	s.mu.Unlock()

	log.Info().
		Dur("interval", s.config.RefreshInterval).
		Msg("Starting client metrics collection service")

	// Initial metrics collection
	if err := s.collectMetrics(); err != nil {
		log.Error().Err(err).Msg("Initial metrics collection failed")
	}

	// Start background collection
	s.wg.Add(1)
	go s.metricsCollectionLoop(ctx)

	return nil
}

// Stop halts the metrics collection process
func (s *ClientMetricsService) Stop() error {
	if !s.config.Enabled {
		return nil
	}

	s.mu.Lock()
	if !s.isRunning {
		s.mu.Unlock()
		return nil
	}
	s.isRunning = false
	s.mu.Unlock()

	log.Info().Msg("Stopping client metrics collection service")

	close(s.stopChan)
	s.wg.Wait()

	log.Info().Msg("Client metrics collection service stopped")
	return nil
}

// IsRunning returns whether the service is running
func (s *ClientMetricsService) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

// GetConfig returns the current configuration
func (s *ClientMetricsService) GetConfig() *ClientMetricsConfig {
	return s.config
}

// metricsCollectionLoop runs the periodic metrics collection
func (s *ClientMetricsService) metricsCollectionLoop(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(s.config.RefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Context cancelled, stopping client metrics collection")
			return
		case <-s.stopChan:
			log.Info().Msg("Stop signal received, stopping client metrics collection")
			return
		case <-ticker.C:
			if err := s.collectMetrics(); err != nil {
				log.Error().Err(err).Msg("Metrics collection failed")
			}
		}
	}
}

// collectMetrics collects all client and subclient metrics
func (s *ClientMetricsService) collectMetrics() error {
	start := time.Now()

	log.Debug().
		Str("namespace", s.config.MetricsNamespace).
		Bool("includeDeleted", s.config.IncludeDeleted).
		Msg("Starting client metrics collection")

	data, err := s.fetchMetricsData()
	if err != nil {
		duration := time.Since(start)
		log.Error().
			Err(err).
			Dur("failedAfter", duration).
			Msg("Client metrics collection failed")
		return fmt.Errorf("failed to fetch metrics data: %w", err)
	}

	metricsUpdateStart := time.Now()
	s.updatePrometheusMetrics(data)
	metricsUpdateDuration := time.Since(metricsUpdateStart)

	totalDuration := time.Since(start)
	log.Info().
		Dur("totalDuration", totalDuration).
		Dur("metricsUpdateDuration", metricsUpdateDuration).
		Int64("activeClients", data.ActiveClients).
		Int64("deletedClients", data.DeletedClients).
		Int64("totalClients", data.TotalClients).
		Int("subclientCounts", len(data.SubclientCounts)).
		Int("clientCreations", len(data.ClientCreations)).
		Msg("Client metrics collection completed successfully")

	return nil
}

// fetchMetricsData retrieves metrics data from the database
func (s *ClientMetricsService) fetchMetricsData() (*MetricsData, error) {
	data := &MetricsData{}

	// Collect client counts
	if err := s.collectClientCounts(data); err != nil {
		return nil, fmt.Errorf("failed to collect client counts: %w", err)
	}

	// Collect subclient counts
	if err := s.collectSubclientCounts(data); err != nil {
		return nil, fmt.Errorf("failed to collect subclient counts: %w", err)
	}

	// Collect client creations
	if err := s.collectClientCreations(data); err != nil {
		return nil, fmt.Errorf("failed to collect client creations: %w", err)
	}

	return data, nil
}

// collectClientCounts collects total client counts by status
func (s *ClientMetricsService) collectClientCounts(data *MetricsData) error {
	start := time.Now()

	type clientCountQuery struct {
		Status string `gorm:"column:status"`
		Count  int64  `gorm:"column:count"`
	}

	var results []clientCountQuery

	query := s.db.Model(&CONFIG.Client{}).
		Select(`
			CASE 
				WHEN deleted_at = 0 THEN 'active'
				ELSE 'deleted' 
			END as status,
			COUNT(*) as count
		`).
		Group("status")

	if s.config.IncludeDeleted {
		query = query.Unscoped()
	} else {
		query = query.Where("deleted_at = 0")
	}

	if err := query.Find(&results).Error; err != nil {
		duration := time.Since(start)
		log.Error().
			Err(err).
			Dur("queryDuration", duration).
			Bool("includeDeleted", s.config.IncludeDeleted).
			Msg("Failed to query client counts")
		return fmt.Errorf("failed to query client counts: %w", err)
	}

	// Initialize counts
	data.ActiveClients = 0
	data.DeletedClients = 0

	for _, result := range results {
		switch result.Status {
		case "active":
			data.ActiveClients = result.Count
		case "deleted":
			data.DeletedClients = result.Count
		}
	}

	data.TotalClients = data.ActiveClients + data.DeletedClients

	duration := time.Since(start)
	log.Debug().
		Dur("queryDuration", duration).
		Int64("activeClients", data.ActiveClients).
		Int64("deletedClients", data.DeletedClients).
		Int64("totalClients", data.TotalClients).
		Int("resultCount", len(results)).
		Msg("Client counts collection completed")

	return nil
}

// collectSubclientCounts collects subclient counts by client, LOB, and status
func (s *ClientMetricsService) collectSubclientCounts(data *MetricsData) error {
	start := time.Now()

	type subclientCountQuery struct {
		ClientID   string `gorm:"column:client_id"`
		ClientName string `gorm:"column:client_name"`
		LOB        string `gorm:"column:lob"`
		Status     string `gorm:"column:status"`
		Count      int64  `gorm:"column:count"`
	}

	var results []subclientCountQuery

	query := s.db.Table("subclient sc").
		Select(`
			COALESCE(sc.master_key, '') as client_id,
			COALESCE(c.client_name, 'Unknown') as client_name,
			COALESCE(sc.lob, 'Unknown') as lob,
			CASE 
				WHEN sc.deleted_at = 0 THEN 'active'
				ELSE 'deleted' 
			END as status,
			COUNT(*) as count
		`).
		Joins("LEFT JOIN client c ON sc.master_key = c.id").
		Group("sc.master_key, c.client_name, sc.lob, status").
		Order("c.client_name, sc.lob, status")

	if !s.config.IncludeDeleted {
		query = query.Where("sc.deleted_at = 0")
	}

	queryStart := time.Now()
	if err := query.Find(&results).Error; err != nil {
		queryDuration := time.Since(queryStart)
		totalDuration := time.Since(start)
		log.Error().
			Err(err).
			Dur("queryDuration", queryDuration).
			Dur("totalDuration", totalDuration).
			Bool("includeDeleted", s.config.IncludeDeleted).
			Msg("Failed to query subclient counts")
		return fmt.Errorf("failed to query subclient counts: %w", err)
	}
	queryDuration := time.Since(queryStart)

	// Process results with validation
	processStart := time.Now()
	validResults := 0
	for _, result := range results {
		// Skip invalid results
		if result.ClientID == "" || result.Count <= 0 {
			log.Warn().
				Str("clientId", result.ClientID).
				Str("clientName", result.ClientName).
				Int64("count", result.Count).
				Msg("Skipping invalid subclient count result")
			continue
		}

		data.SubclientCounts = append(data.SubclientCounts, SubclientMetric{
			ClientID:   result.ClientID,
			ClientName: result.ClientName,
			LOB:        result.LOB,
			Status:     result.Status,
			Count:      result.Count,
		})
		validResults++
	}
	processDuration := time.Since(processStart)

	totalDuration := time.Since(start)
	log.Debug().
		Dur("totalDuration", totalDuration).
		Dur("queryDuration", queryDuration).
		Dur("processDuration", processDuration).
		Int("totalResults", len(results)).
		Int("validResults", validResults).
		Int("skippedResults", len(results)-validResults).
		Bool("includeDeleted", s.config.IncludeDeleted).
		Msg("Subclient counts collection completed")

	return nil
}

// collectClientCreations collects client creation data
func (s *ClientMetricsService) collectClientCreations(data *MetricsData) error {
	start := time.Now()

	type clientCreationQuery struct {
		ClientName string `gorm:"column:client_name"`
		Count      int64  `gorm:"column:count"`
	}

	var results []clientCreationQuery

	query := s.db.Model(&CONFIG.Client{}).
		Select("COALESCE(client_name, 'Unknown') as client_name, COUNT(*) as count").
		Group("client_name").
		Having("COUNT(*) > 0").
		Order("client_name")

	queryStart := time.Now()
	if err := query.Find(&results).Error; err != nil {
		queryDuration := time.Since(queryStart)
		totalDuration := time.Since(start)
		log.Error().
			Err(err).
			Dur("queryDuration", queryDuration).
			Dur("totalDuration", totalDuration).
			Msg("Failed to query client creations")
		return fmt.Errorf("failed to query client creations: %w", err)
	}
	queryDuration := time.Since(queryStart)

	// Process results with validation
	processStart := time.Now()
	validResults := 0
	totalCreations := int64(0)

	for _, result := range results {
		// Skip invalid results
		if result.ClientName == "" || result.ClientName == "Unknown" || result.Count <= 0 {
			log.Warn().
				Str("clientName", result.ClientName).
				Int64("count", result.Count).
				Msg("Skipping invalid client creation result")
			continue
		}

		data.ClientCreations = append(data.ClientCreations, ClientCreationMetric{
			ClientName:   result.ClientName,
			CreatedCount: result.Count,
		})
		validResults++
		totalCreations += result.Count
	}
	processDuration := time.Since(processStart)

	totalDuration := time.Since(start)
	log.Debug().
		Dur("totalDuration", totalDuration).
		Dur("queryDuration", queryDuration).
		Dur("processDuration", processDuration).
		Int("totalResults", len(results)).
		Int("validResults", validResults).
		Int("skippedResults", len(results)-validResults).
		Int64("totalCreations", totalCreations).
		Msg("Client creations collection completed")

	return nil
}

// updatePrometheusMetrics updates Prometheus metrics with collected data
func (s *ClientMetricsService) updatePrometheusMetrics(data *MetricsData) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Update client total count metrics
	s.clientTotalGauge.WithLabelValues("active").Set(float64(data.ActiveClients))
	if s.config.IncludeDeleted {
		s.clientTotalGauge.WithLabelValues("deleted").Set(float64(data.DeletedClients))
	}

	// Update subclient total count metrics
	for _, sc := range data.SubclientCounts {
		s.subclientTotalGauge.WithLabelValues(
			sc.ClientID,
			sc.ClientName,
			sc.LOB,
			sc.Status,
		).Set(float64(sc.Count))
	}

	// Update client creation counter metrics (only increment, never decrement)
	// Counters in Prometheus should only increase, so we track the last known
	// count for each client and only increment when the count has increased
	for _, cc := range data.ClientCreations {
		currentCount, exists := s.clientCreationCounts[cc.ClientName]
		if !exists {
			// First time seeing this client, set the counter to current count
			s.clientCreatedCounter.WithLabelValues(cc.ClientName).Add(float64(cc.CreatedCount))
			s.clientCreationCounts[cc.ClientName] = float64(cc.CreatedCount)
			log.Debug().
				Str("clientName", cc.ClientName).
				Int64("initialCount", cc.CreatedCount).
				Msg("Initialized client creation counter")
		} else if float64(cc.CreatedCount) > currentCount {
			// Client count increased, increment the counter by the difference
			increment := float64(cc.CreatedCount) - currentCount
			s.clientCreatedCounter.WithLabelValues(cc.ClientName).Add(increment)
			s.clientCreationCounts[cc.ClientName] = float64(cc.CreatedCount)
			log.Debug().
				Str("clientName", cc.ClientName).
				Float64("increment", increment).
				Float64("newTotal", float64(cc.CreatedCount)).
				Msg("Incremented client creation counter")
		}
		// If count decreased or stayed same, do nothing (counters never decrease)
	}
}

// GetMetricsData returns the current metrics data
func (s *ClientMetricsService) GetMetricsData() (*MetricsData, error) {
	if !s.config.Enabled {
		return nil, fmt.Errorf("client metrics service is disabled")
	}

	return s.fetchMetricsData()
}

// ForceRefresh forces an immediate refresh of metrics
func (s *ClientMetricsService) ForceRefresh() error {
	if !s.IsRunning() {
		return fmt.Errorf("client metrics service is not running")
	}
	return s.collectMetrics()
}

// ResetMetrics resets all metrics (useful for testing)
func (s *ClientMetricsService) ResetMetrics() {
	if !s.config.Enabled {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.clientTotalGauge.Reset()
	s.subclientTotalGauge.Reset()
	// Note: We don't reset counters as they should only increment

	log.Info().Msg("Client metrics reset")
}
