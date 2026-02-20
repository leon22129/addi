package XServer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Test helper functions
func setupTestServer(t *testing.T) (*TranslationServer, func()) {
	// Save original Prometheus registerer and gatherer
	originalRegisterer := prometheus.DefaultRegisterer
	originalGatherer := prometheus.DefaultGatherer

	// Create fresh registry for this test
	testRegistry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = testRegistry
	prometheus.DefaultGatherer = testRegistry

	db, _, err := setupMockDB()
	require.NoError(t, err)

	server := &TranslationServer{
		db: db,
	}

	cleanup := func() {
		// Clean up client metrics service
		if clientMetricsService != nil {
			clientMetricsService.Stop()
			clientMetricsService = nil
		}
		// Close database connection
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
		// Restore original Prometheus registerer and gatherer
		prometheus.DefaultRegisterer = originalRegisterer
		prometheus.DefaultGatherer = originalGatherer
	}

	return server, cleanup
}

func setupTestServerWithMock(t *testing.T) (*TranslationServer, sqlmock.Sqlmock, func()) {
	// Save original Prometheus registerer and gatherer
	originalRegisterer := prometheus.DefaultRegisterer
	originalGatherer := prometheus.DefaultGatherer

	// Create fresh registry for this test
	testRegistry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = testRegistry
	prometheus.DefaultGatherer = testRegistry

	db, mock, err := setupMockDB()
	require.NoError(t, err)

	server := &TranslationServer{
		db: db,
	}

	cleanup := func() {
		// Clean up client metrics service
		if clientMetricsService != nil {
			clientMetricsService.Stop()
			clientMetricsService = nil
		}
		// Close database connection
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
		// Restore original Prometheus registerer and gatherer
		prometheus.DefaultRegisterer = originalRegisterer
		prometheus.DefaultGatherer = originalGatherer
	}

	return server, mock, cleanup
}

func setupMockDB() (*gorm.DB, sqlmock.Sqlmock, error) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	dialector := mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, err
	}

	return db, mock, nil
}

func setupMockClientMetricsService(server *TranslationServer, running bool) {
	// Clean up any existing service first to prevent conflicts
	if clientMetricsService != nil {
		clientMetricsService.Stop()
		clientMetricsService = nil
	}

	// Create a real service instance for testing
	if server.db != nil {
		if gormDB, ok := server.db.(*gorm.DB); ok {
			clientMetricsService = NewClientMetricsService(gormDB)
			if running {
				clientMetricsService.Start(context.Background())
			}
		}
	}
}

func setupMockClientMetricsServiceWithDB(server *TranslationServer, mock sqlmock.Sqlmock, running bool) {
	// Clean up any existing service first to prevent conflicts
	if clientMetricsService != nil {
		clientMetricsService.Stop()
		clientMetricsService = nil
	}

	// Set up SQL expectations for client metrics queries
	if mock != nil {
		// Allow expectations in any order
		mock.MatchExpectationsInOrder(false)

		// Create multiple expectations for queries that might be called multiple times
		for i := 0; i < 5; i++ { // Allow up to 5 calls of each query
			// Client counts query
			clientRows := sqlmock.NewRows([]string{"status", "count"}).
				AddRow("active", 10).
				AddRow("deleted", 5)
			mock.ExpectQuery(`SELECT.*CASE.*WHEN deleted_at = 0 THEN 'active'.*ELSE 'deleted'.*END as status.*COUNT\(\*\) as count.*FROM.*client.*GROUP BY.*status`).
				WillReturnRows(clientRows)

			// Subclient counts query - complex query with JOINs
			subclientRows := sqlmock.NewRows([]string{"client_id", "client_name", "lob", "status", "count"}).
				AddRow("1", "Client A", "LOB1", "active", 3).
				AddRow("2", "Client B", "LOB2", "active", 5)
			mock.ExpectQuery(`SELECT COALESCE\(sc\.master_key.*\) as client_id.*COALESCE\(c\.client_name.*\) as client_name.*COALESCE\(sc\.lob.*\) as lob.*CASE WHEN sc\.deleted_at = 0 THEN 'active' ELSE 'deleted' END as status.*COUNT\(\*\) as count.*FROM subclient sc LEFT JOIN client c ON sc\.master_key = c\.id.*GROUP BY.*ORDER BY.*`).
				WillReturnRows(subclientRows)

			// Client creations query - the actual query based on logs
			creationRows := sqlmock.NewRows([]string{"client_name", "count"}).
				AddRow("Client A", 2).
				AddRow("Client B", 3)
			mock.ExpectQuery(`SELECT COALESCE\(client_name.*\) as client_name.*COUNT\(\*\) as count.*FROM.*client.*WHERE.*deleted_at.*GROUP BY.*client_name.*HAVING COUNT\(\*\) > 0.*ORDER BY client_name`).
				WillReturnRows(creationRows)

			// Date-based client creation query (alternative pattern)
			dateRows := sqlmock.NewRows([]string{"date", "count"}).
				AddRow("2024-01-01", 2).
				AddRow("2024-01-02", 3)
			mock.ExpectQuery(`SELECT DATE\(FROM_UNIXTIME\(created_at\)\) as date.*COUNT\(\*\) as count.*FROM.*client.*GROUP BY.*date.*ORDER BY date DESC.*LIMIT.*`).
				WillReturnRows(dateRows)
		}
	}

	// Create a real service instance for testing
	if server.db != nil {
		if gormDB, ok := server.db.(*gorm.DB); ok {
			clientMetricsService = NewClientMetricsService(gormDB)
			if running {
				clientMetricsService.Start(context.Background())
			}
		}
	}
}

// !Noted
// TestTranslationServer_Web_ClientMetrics_Status tests the status endpoint
func TestTranslationServer_Web_ClientMetrics_Status(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		serviceRunning     bool
		expectedStatus     int
	}{
		{
			name:               "Service initialized and running",
			serviceInitialized: true,
			serviceRunning:     true,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service initialized but not running",
			serviceInitialized: true,
			serviceRunning:     false,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			serviceRunning:     false,
			expectedStatus:     http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			server, cleanup := setupTestServer(t)
			defer cleanup()

			if tt.serviceInitialized {
				setupMockClientMetricsService(server, tt.serviceRunning)
			} else {
				clientMetricsService = nil
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/metrics/status", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Status(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				assert.Contains(t, response, "enabled")
				assert.Contains(t, response, "running")
				assert.Contains(t, response, "namespace")
				assert.Contains(t, response, "timestamp")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Refresh tests the refresh endpoint
func TestTranslationServer_Web_ClientMetrics_Refresh(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		serviceRunning     bool
		expectedStatus     int
		expectedMessage    string
	}{
		{
			name:               "Successful refresh",
			serviceInitialized: true,
			serviceRunning:     true,
			expectedStatus:     http.StatusOK,
			expectedMessage:    "Client metrics refreshed successfully",
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			serviceRunning:     false,
			expectedStatus:     http.StatusInternalServerError,
		},
		{
			name:               "Service not running",
			serviceInitialized: true,
			serviceRunning:     false,
			expectedStatus:     http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *TranslationServer
			var cleanup func()

			if tt.serviceRunning {
				// For running service tests, use the mock DB with expectations
				var mock sqlmock.Sqlmock
				server, mock, cleanup = setupTestServerWithMock(t)
				defer cleanup()

				if tt.serviceInitialized {
					setupMockClientMetricsServiceWithDB(server, mock, tt.serviceRunning)
				} else {
					clientMetricsService = nil
				}
			} else {
				// For non-running service tests, use regular setup
				server, cleanup = setupTestServer(t)
				defer cleanup()

				if tt.serviceInitialized {
					setupMockClientMetricsService(server, tt.serviceRunning)
				} else {
					clientMetricsService = nil
				}
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/v1/metrics/refresh", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Refresh(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Equal(t, "success", response["status"])
				assert.Equal(t, tt.expectedMessage, response["message"])
				assert.Contains(t, response, "refresh_duration")
				assert.Contains(t, response, "total_duration")
				assert.Contains(t, response, "timestamp")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Data tests the data endpoint
func TestTranslationServer_Web_ClientMetrics_Data(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		expectedStatus     int
	}{
		{
			name:               "Successful data retrieval",
			serviceInitialized: true,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			expectedStatus:     http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *TranslationServer
			var cleanup func()

			if tt.serviceInitialized {
				// For successful data retrieval, use the mock DB with expectations
				var mock sqlmock.Sqlmock
				server, mock, cleanup = setupTestServerWithMock(t)
				defer cleanup()

				setupMockClientMetricsServiceWithDB(server, mock, true)
			} else {
				// For non-initialized service tests, use regular setup
				server, cleanup = setupTestServer(t)
				defer cleanup()

				clientMetricsService = nil
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/metrics/data", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Data(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				assert.Equal(t, "success", response["status"])
				assert.Contains(t, response, "data")
				assert.Contains(t, response, "metadata")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Start tests the start endpoint
func TestTranslationServer_Web_ClientMetrics_Start(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		serviceRunning     bool
		expectedStatus     int
	}{
		{
			name:               "Successful start",
			serviceInitialized: true,
			serviceRunning:     false,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			expectedStatus:     http.StatusInternalServerError,
		},
		{
			name:               "Service already running",
			serviceInitialized: true,
			serviceRunning:     true,
			expectedStatus:     http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *TranslationServer
			var cleanup func()

			if tt.serviceInitialized && tt.name == "Successful start" {
				// For successful start test, use the mock DB with expectations
				var mock sqlmock.Sqlmock
				server, mock, cleanup = setupTestServerWithMock(t)
				defer cleanup()

				setupMockClientMetricsServiceWithDB(server, mock, tt.serviceRunning)
			} else if tt.serviceInitialized && tt.serviceRunning {
				// For "Service already running" test, also need DB expectations
				var mock sqlmock.Sqlmock
				server, mock, cleanup = setupTestServerWithMock(t)
				defer cleanup()

				setupMockClientMetricsServiceWithDB(server, mock, tt.serviceRunning)
			} else {
				// For other tests, use regular setup
				server, cleanup = setupTestServer(t)
				defer cleanup()

				if tt.serviceInitialized {
					setupMockClientMetricsService(server, tt.serviceRunning)
				} else {
					clientMetricsService = nil
				}
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/v1/metrics/start", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Start(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Equal(t, "success", response["status"])
				assert.Contains(t, response["message"], "started successfully")
				assert.Contains(t, response, "timestamp")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Stop tests the stop endpoint
func TestTranslationServer_Web_ClientMetrics_Stop(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		serviceRunning     bool
		expectedStatus     int
	}{
		{
			name:               "Successful stop",
			serviceInitialized: true,
			serviceRunning:     true,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			expectedStatus:     http.StatusInternalServerError,
		},
		{
			name:               "Service not running",
			serviceInitialized: true,
			serviceRunning:     false,
			expectedStatus:     http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *TranslationServer
			var cleanup func()

			if tt.serviceInitialized && tt.serviceRunning {
				// For running service tests, use the mock DB with expectations
				var mock sqlmock.Sqlmock
				server, mock, cleanup = setupTestServerWithMock(t)
				defer cleanup()

				setupMockClientMetricsServiceWithDB(server, mock, tt.serviceRunning)
			} else {
				// For other tests, use regular setup
				server, cleanup = setupTestServer(t)
				defer cleanup()

				if tt.serviceInitialized {
					setupMockClientMetricsService(server, tt.serviceRunning)
				} else {
					clientMetricsService = nil
				}
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/v1/metrics/stop", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Stop(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Equal(t, "success", response["status"])
				assert.Contains(t, response["message"], "stopped successfully")
				assert.Contains(t, response, "timestamp")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Config tests the config endpoint
func TestTranslationServer_Web_ClientMetrics_Config(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		expectedStatus     int
	}{
		{
			name:               "Successful config retrieval",
			serviceInitialized: true,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			expectedStatus:     http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			server, cleanup := setupTestServer(t)
			defer cleanup()

			if tt.serviceInitialized {
				if server.db != nil {
					if gormDB, ok := server.db.(*gorm.DB); ok {
						clientMetricsService = NewClientMetricsService(gormDB)
					}
				}
			} else {
				clientMetricsService = nil
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/metrics/config", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Config(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				assert.Equal(t, "success", response["status"])
				assert.Contains(t, response, "config")
				assert.Contains(t, response, "timestamp")

				config := response["config"].(map[string]interface{})
				assert.Contains(t, config, "CLIENT_METRICS_ENABLED")
				assert.Contains(t, config, "CLIENT_METRICS_REFRESH_INTERVAL")
				assert.Contains(t, config, "CLIENT_METRICS_INCLUDE_DELETED")
				assert.Contains(t, config, "CLIENT_METRICS_NAMESPACE")
			}
		})
	}
}

// TestTranslationServer_Web_ClientMetrics_Reset tests the reset endpoint
func TestTranslationServer_Web_ClientMetrics_Reset(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		expectedStatus     int
	}{
		{
			name:               "Successful reset",
			serviceInitialized: true,
			expectedStatus:     http.StatusOK,
		},
		{
			name:               "Service not initialized",
			serviceInitialized: false,
			expectedStatus:     http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			server, cleanup := setupTestServer(t)
			defer cleanup()

			if tt.serviceInitialized {
				if server.db != nil {
					if gormDB, ok := server.db.(*gorm.DB); ok {
						clientMetricsService = NewClientMetricsService(gormDB)
					}
				}
			} else {
				clientMetricsService = nil
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/v1/metrics/reset", nil)
			w := httptest.NewRecorder()

			// Execute
			server.Web_ClientMetrics_Reset(w, req, httprouter.Params{})

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Equal(t, "success", response["status"])
				assert.Equal(t, "Client metrics reset successfully", response["message"])
				assert.Contains(t, response, "timestamp")
			}
		})
	}
}

// TestTranslationServer_InitializeClientMetricsService tests service initialization
func TestTranslationServer_InitializeClientMetricsService(t *testing.T) {
	tests := []struct {
		name          string
		setupDB       bool
		expectService bool
	}{
		{
			name:          "Successful initialization with database",
			setupDB:       true,
			expectService: true,
		},
		{
			name:          "No database connection",
			setupDB:       false,
			expectService: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			server := &TranslationServer{}

			if tt.setupDB {
				db, _, err := setupMockDB()
				require.NoError(t, err)
				server.db = db
			}

			// Reset global service
			clientMetricsService = nil

			// Execute
			server.InitializeClientMetricsService()

			// Assert
			if tt.expectService {
				assert.NotNil(t, clientMetricsService)
			} else {
				assert.Nil(t, clientMetricsService)
			}
		})
	}
}

// TestTranslationServer_ShutdownClientMetricsService tests service shutdown
func TestTranslationServer_ShutdownClientMetricsService(t *testing.T) {
	tests := []struct {
		name               string
		serviceInitialized bool
		serviceRunning     bool
	}{
		{
			name:               "Successful shutdown of running service",
			serviceInitialized: true,
			serviceRunning:     true,
		},
		{
			name:               "Shutdown of stopped service",
			serviceInitialized: true,
			serviceRunning:     false,
		},
		{
			name:               "Shutdown with no service",
			serviceInitialized: false,
			serviceRunning:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			server, cleanup := setupTestServer(t)
			defer cleanup()

			if tt.serviceInitialized {
				setupMockClientMetricsService(server, tt.serviceRunning)
			} else {
				clientMetricsService = nil
			}

			// Execute
			server.ShutdownClientMetricsService()

			// Assert - service should be nil after shutdown
			assert.Nil(t, clientMetricsService)
		})
	}
}
