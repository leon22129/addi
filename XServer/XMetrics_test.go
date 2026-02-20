package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	router "github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateMD5HashConsistency(t *testing.T) {
	ip := "192.168.1.100"
	hash1 := generateMD5Hash(ip)
	hash2 := generateMD5Hash(ip)

	assert.Equal(t, hash1, hash2, "MD5 hash should be consistent for same IP")
	assert.Len(t, hash1, 32, "Hash should be 32 hex characters")
}

func TestCreateAndReadServerHashFile(t *testing.T) {
	tmpDir := t.TempDir()
	exePath := filepath.Join(tmpDir, "dummy-exe")
	os.WriteFile(exePath, []byte{}, 0755)

	ip := "192.168.1.123"
	err := createServerHashFileWithPath(ip, func() (string, error) {
		return exePath, nil
	})
	require.NoError(t, err)

	file := filepath.Join(tmpDir, ".server_hash")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, ip, string(data))
}

func TestCreateServerHashFilePermissionDenied(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "dummy-exe")
	os.WriteFile(exePath, []byte{}, 0755)

	hashFile := filepath.Join(dir, ".server_hash")
	os.WriteFile(hashFile, []byte("placeholder"), 0400)

	err := createServerHashFileWithPath("127.0.0.1", func() (string, error) {
		return exePath, nil
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write")
}

func TestConcurrentVMHostnameAccess(t *testing.T) {
	vm_host = "concurrent-host"
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			_ = vm_host
			wg.Done()
		}()
	}
	wg.Wait()
	assert.Equal(t, "concurrent-host", vm_host)
}

func TestMetricsIncludeVMHostLabel(t *testing.T) {
	vm_host = "test-vm"

	// Initialize Tables to prevent nil pointer dereference
	Tables = &CONFIG.XTables{}
	Tables.Init()

	server := &TranslationServer{}
	server.NewMetricsCollector()

	server.metricsCollector.UpdateSIPTrunkStatus("sub1", "trunk1", "trunkName", "registered", 100)
	server.metricsCollector.RecordCallStart("sub1", "trunk1", "TestTrunk1", "1234567890", "inbound")
	server.metricsCollector.RecordCallEnd("sub1", "trunk1", "TestTrunk1", "1234567890", "inbound", "completed", false)

	metrics, err := prometheus.DefaultGatherer.Gather()
	assert.NoError(t, err)

	found := false
	for _, mf := range metrics {
		for _, m := range mf.Metric {
			for _, label := range m.Label {
				if *label.Name == "vm_host_name" && *label.Value == "test-vm" {
					found = true
					break
				}
			}
		}
	}
	assert.True(t, found, "Expected vm_host label with value 'test-vm' in metrics output")
}

// setupMetricsTest creates a fresh registry and server for testing
func setupMetricsTest(t *testing.T) (*TranslationServer, *prometheus.Registry) {
	setupTestClientsAndSubclients()
	registry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = registry
	server := &TranslationServer{}
	server.NewMetricsCollector()
	return server, registry
}

// TestServicePerformanceMetrics tests histogram registration, accuracy and bucket distribution
func TestServicePerformanceMetrics(t *testing.T) {
	t.Run("HistogramRegistration", func(t *testing.T) {
		server, _ := setupMetricsTest(t)

		// Record test metric
		testTimer := server.metricsCollector.StartServicePerformanceTimer(
			"tts", "TestVendor", "test_operation", "test-client",
			"test-subclient", "en-US", "test-model",
		)
		server.metricsCollector.RecordServicePerformance(testTimer)

		// Verify histogram registration
		metrics, _ := prometheus.DefaultGatherer.Gather()

		// Find and validate the histogram (buckets, labels)
		for _, mf := range metrics {
			if *mf.Name == "addi_service_performance" && *mf.Type == dto.MetricType_HISTOGRAM {
				// Verify buckets
				buckets := mf.Metric[0].Histogram.Bucket
				assert.Equal(t, 9, len(buckets), "Expected 9 buckets")
				assert.Equal(t, 10.0, *buckets[len(buckets)-1].UpperBound, "Last bucket should be 10.0")
				return
			}
		}
		t.Fatal("addi_service_performance histogram not found")
	})

	t.Run("ServiceTypeAccuracy", func(t *testing.T) {
		server, _ := setupMetricsTest(t)

		// Record metrics for different service types
		server.metricsCollector.RecordServicePerformance(
			server.metricsCollector.StartServicePerformanceTimer(
				"tts", "Google", "synthesize_test", "client1",
				"subclient1", "en-US", "voice-model",
			))
		server.metricsCollector.RecordServicePerformance(
			server.metricsCollector.StartServicePerformanceTimer(
				"translation", "DeepL", "translate_test", "client1",
				"subclient1", "EN-FR", "unknown",
			))

		// Verify both service types are found
		metrics, _ := prometheus.DefaultGatherer.Gather()
		assert.True(t, findMetricWithLabel(metrics, "addi_service_performance", "service_type", "tts"),
			"TTS metrics not found")
		assert.True(t, findMetricWithLabel(metrics, "addi_service_performance", "service_type", "translation"),
			"Translation metrics not found")
	})

	t.Run("BucketDistribution", func(t *testing.T) {
		registry := prometheus.NewRegistry()
		histogram := prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "test_performance_histogram",
				Help:    "Test histogram for bucket distribution",
				Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			},
			[]string{"service_type", "vendor", "operation", "client_id",
				"subclient_id", "language_code", "model", "vm_host_name"},
		)
		registry.MustRegister(histogram)

		// Record values in different buckets
		histogram.WithLabelValues("tts", "TestVendor", "test_bucket", "test-client",
			"test-subclient", "en-US", "test-model", "test-vm").Observe(0.03)
		histogram.WithLabelValues("tts", "TestVendor", "test_bucket", "test-client",
			"test-subclient", "en-US", "test-model", "test-vm").Observe(0.75)

		// Verify sample count
		metrics, _ := registry.Gather()
		for _, mf := range metrics {
			if *mf.Name == "test_performance_histogram" {
				assert.Equal(t, uint64(2), *mf.Metric[0].Histogram.SampleCount,
					"Expected 2 samples in histogram")
				return
			}
		}
		t.Fatal("Test histogram not found")
	})
	t.Run("EmptyServiceTypeRejected", func(t *testing.T) {
		server, _ := setupMetricsTest(t)

		// Test with empty service type - should be rejected
		timer := server.metricsCollector.StartServicePerformanceTimer(
			"", "TestVendor", "empty_test", "",
			"subclient1", "", "model1",
		)

		// Timer should be nil when empty service type is provided
		assert.Nil(t, timer, "Timer should be nil for empty service type")

		// Record should not panic with nil timer
		server.metricsCollector.RecordServicePerformance(timer)

		// Verify no metric was recorded for empty service type
		metrics, _ := prometheus.DefaultGatherer.Gather()

		found := false
		for _, mf := range metrics {
			if *mf.Name == "addi_service_performance" {
				for _, m := range mf.Metric {
					for _, l := range m.Label {
						if *l.Name == "service_type" && *l.Value == "" {
							found = true
							break
						}
					}
				}
			}
		}

		assert.False(t, found, "Metrics with empty service type should NOT be recorded")
	})

	t.Run("ValidServiceWithEmptyLabels", func(t *testing.T) {
		server, _ := setupMetricsTest(t)

		// Test with valid service type but empty other fields
		timer := server.metricsCollector.StartServicePerformanceTimer(
			"tts", "TestVendor", "empty_labels_test", "",
			"subclient1", "", "model1",
		)
		server.metricsCollector.RecordServicePerformance(timer)

		// Verify metric was recorded with valid service type and empty other labels
		metrics, _ := prometheus.DefaultGatherer.Gather()

		found := false
		for _, mf := range metrics {
			if *mf.Name == "addi_service_performance" {
				for _, m := range mf.Metric {
					validServiceType := false
					emptyClientName := false
					emptyLangCode := false

					for _, l := range m.Label {
						if *l.Name == "service_type" && *l.Value == "tts" {
							validServiceType = true
						}
						if *l.Name == "client_name" && *l.Value == "" {
							emptyClientName = true
						}
						if *l.Name == "language_code" && *l.Value == "" {
							emptyLangCode = true
						}
					}

					if validServiceType && emptyClientName && emptyLangCode {
						found = true
						break
					}
				}
			}
		}

		assert.True(t, found, "Metrics with valid service type but empty other labels should be recorded")
	})
}

// Helper function to find a metric with a specific label value
func findMetricWithLabel(metrics []*dto.MetricFamily, metricName, labelName, labelValue string) bool {
	for _, mf := range metrics {
		if *mf.Name == metricName {
			for _, m := range mf.Metric {
				for _, l := range m.Label {
					if *l.Name == labelName && *l.Value == labelValue {
						return true
					}
				}
			}
		}
	}
	return false
}

// !Noted
// TestMetricsConcurrencyAndHostname tests thread safety and VM hostname handling
func TestMetricsConcurrencyAndHostname(t *testing.T) {
	t.Run("ConcurrentUpdates", func(t *testing.T) {
		server, _ := setupMetricsTest(t)
		iterations := 100
		var wg sync.WaitGroup
		wg.Add(iterations)

		// Launch concurrent metric recorders
		for i := 0; i < iterations; i++ {
			go func(index int) {
				defer wg.Done()
				timer := server.metricsCollector.StartServicePerformanceTimer(
					"tts", "TestVendor", fmt.Sprintf("operation_%d", index),
					"test-client", "test-subclient", "en-US", "test-model",
				)
				server.metricsCollector.RecordServicePerformance(timer)
			}(i)
		}
		wg.Wait()

		// Verify all operations were recorded
		metrics, _ := prometheus.DefaultGatherer.Gather()
		totalCount := countHistogramSamples(metrics, "addi_service_performance")
		assert.Equal(t, iterations, totalCount, "Expected all concurrent updates to be recorded")
	})

	t.Run("HostnameReflection", func(t *testing.T) {
		// Test with original hostname
		originalHostname := "original-test-vm"
		vm_host = originalHostname
		server, _ := setupMetricsTest(t)

		// Record metrics with different hostnames
		server.metricsCollector.RecordServicePerformance(
			server.metricsCollector.StartServicePerformanceTimer(
				"tts", "TestVendor", "original_operation", "test-client",
				"test-subclient", "en-US", "test-model",
			))

		// Change hostname and record new metric
		vm_host = "updated-test-vm"
		server.metricsCollector.RecordServicePerformance(
			server.metricsCollector.StartServicePerformanceTimer(
				"tts", "TestVendor", "new_operation", "test-client",
				"test-subclient", "en-US", "test-model",
			))

		// Verify both hostnames are reflected in the metrics
		metrics, _ := prometheus.DefaultGatherer.Gather()
		assert.True(t, findMetricWithLabelPair(metrics, "addi_service_performance",
			"operation", "original_operation", "vm_host_name", originalHostname),
			"Original hostname not found")
		assert.True(t, findMetricWithLabelPair(metrics, "addi_service_performance",
			"operation", "new_operation", "vm_host_name", "updated-test-vm"),
			"Updated hostname not found")
	})
}

// Helper function to count histogram samples
func countHistogramSamples(metrics []*dto.MetricFamily, metricName string) int {
	var totalCount int
	for _, mf := range metrics {
		if *mf.Name == metricName {
			for _, m := range mf.Metric {
				if m.Histogram != nil {
					totalCount += int(*m.Histogram.SampleCount)
				}
			}
		}
	}
	return totalCount
}

// Helper function to find metrics with two specific label values
func findMetricWithLabelPair(metrics []*dto.MetricFamily, metricName,
	labelName1, labelValue1, labelName2, labelValue2 string) bool {
	for _, mf := range metrics {
		if *mf.Name == metricName {
			for _, m := range mf.Metric {
				foundLabel1 := false
				foundLabel2 := false
				for _, l := range m.Label {
					if *l.Name == labelName1 && *l.Value == labelValue1 {
						foundLabel1 = true
					}
					if *l.Name == labelName2 && *l.Value == labelValue2 {
						foundLabel2 = true
					}
				}
				if foundLabel1 && foundLabel2 {
					return true
				}
			}
		}
	}
	return false
}

// TestMetricsResilience tests that metrics work correctly in various conditions
func TestMetricsResilience(t *testing.T) {
	// Test resilience with nil registry
	t.Run("WithoutRegistry", func(t *testing.T) {
		// Create server with nil registry
		prometheus.DefaultRegisterer = nil
		server := &TranslationServer{}
		server.NewMetricsCollector()

		// Record metrics - should not panic
		timer := server.metricsCollector.StartServicePerformanceTimer(
			"tts", "TestVendor", "resilience_test", "test-client",
			"test-subclient", "en-US", "test-model",
		)
		server.metricsCollector.RecordServicePerformance(timer)

		// Test with failing registry
		failRegistry := prometheus.NewRegistry()
		prometheus.DefaultRegisterer = failRegistry
		failRegistry.MustRegister(prometheus.NewHistogramVec(
			prometheus.HistogramOpts{Name: "addi_service_performance"},
			[]string{"service_type"},
		))

		// Should continue to work despite conflicts
		server2 := &TranslationServer{}
		server2.NewMetricsCollector()
		timer2 := server2.metricsCollector.StartServicePerformanceTimer(
			"tts", "TestVendor", "resilience_test_2", "test-client",
			"test-subclient", "en-US", "test-model",
		)
		server2.metricsCollector.RecordServicePerformance(timer2)
	})

	// Test endpoint format
	t.Run("EndpointFormat", func(t *testing.T) {
		registry := prometheus.NewRegistry()

		// Create and populate histogram
		histogram := prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "test_endpoint_histogram",
				Help:    "Test histogram for endpoint format validation",
				Buckets: []float64{0.01, 0.1, 0.5, 1.0, 5.0},
			},
			[]string{"service", "operation"},
		)
		registry.MustRegister(histogram)

		// Add test data
		h := histogram.WithLabelValues("test-service", "test-operation")
		h.Observe(0.05)
		h.Observe(0.75)
		h.Observe(3.0)

		// Test HTTP endpoint
		server := httptest.NewServer(promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
		defer server.Close()

		// Get metrics
		resp, err := http.Get(server.URL)
		require.NoError(t, err)
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		content := string(body)

		// Verify format
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, content, "# HELP test_endpoint_histogram")
		assert.Contains(t, content, "# TYPE test_endpoint_histogram histogram")

		// Check key metrics
		assert.Contains(t, content, `test_endpoint_histogram_bucket{operation="test-operation",service="test-service",le="0.01"} 0`)
		assert.Contains(t, content, `test_endpoint_histogram_bucket{operation="test-operation",service="test-service",le="1"} 2`)
		assert.Contains(t, content, `test_endpoint_histogram_bucket{operation="test-operation",service="test-service",le="+Inf"} 3`)
		assert.Contains(t, content, `test_endpoint_histogram_sum{operation="test-operation",service="test-service"} 3.8`)
		assert.Contains(t, content, `test_endpoint_histogram_count{operation="test-operation",service="test-service"} 3`)

		// Verify headers
		assert.Equal(t, "text/plain; version=0.0.4; charset=utf-8; escaping=values",
			resp.Header.Get("Content-Type"))
	})
}

func TestMetricsEndpointErrorResponses(t *testing.T) {
	// Test 503 when metrics disabled
	t.Run("MetricsDisabled503", func(t *testing.T) {
		// Save original state
		originalMetricsEnabled := metricsEnabled
		defer func() { metricsEnabled = originalMetricsEnabled }()

		// Disable metrics
		metricsEnabled = false

		// Create the metrics handler
		handler := Metrics(promhttp.Handler())

		// Create test request
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		// Call the handler
		handler(w, req, router.Params{})

		// Verify response
		assert.Equal(t, http.StatusServiceUnavailable, w.Code, "Should return 503 when metrics disabled")
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"), "Should return JSON content type")

		// Parse and validate JSON response
		var response WebErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err, "Response should be valid JSON")

		// Validate exact format matches acceptance criteria
		assert.Equal(t, "Service Unavailable", response.Error, "Error field should match")
		assert.Equal(t, "Metrics endpoint is disabled", response.Message, "Message field should match")
		assert.Len(t, response.Details, 1, "Should have exactly 1 detail")
		assert.Equal(t, "metrics_enabled", response.Details[0].Field, "Detail field should match")
		assert.Equal(t, "Metrics collection is disabled by configuration", response.Details[0].Message, "Detail message should match")
	})

	// Test 500 on system failure
	t.Run("MetricsSystemFailure500", func(t *testing.T) {
		// Save original state
		originalMetricsEnabled := metricsEnabled
		defer func() { metricsEnabled = originalMetricsEnabled }()

		// Enable metrics
		metricsEnabled = true

		// Create a handler that will panic to simulate system failure
		panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("simulated metrics system failure")
		})

		// Create the metrics handler with the panic handler
		handler := Metrics(panicHandler)

		// Create test request
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		// Call the handler
		handler(w, req, router.Params{})

		// Verify response
		assert.Equal(t, http.StatusInternalServerError, w.Code, "Should return 500 on system failure")
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"), "Should return JSON content type")

		// Parse and validate JSON response
		var response WebErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err, "Response should be valid JSON")

		// Validate exact format matches acceptance criteria
		assert.Equal(t, "Internal Server Error", response.Error, "Error field should match")
		assert.Equal(t, "Metrics system failure", response.Message, "Message field should match")
		assert.Len(t, response.Details, 1, "Should have exactly 1 detail")
		assert.Equal(t, "metrics_system", response.Details[0].Field, "Detail field should match")
		assert.Equal(t, "Internal error occurred while retrieving metrics", response.Details[0].Message, "Detail message should match")
	})

	// Validate exact JSON format from acceptance criteria
	t.Run("ErrorResponseJSONStructure", func(t *testing.T) {
		// Test the exact format example from acceptance criteria
		expectedResponse := WebErrorResponse{
			Error:   "Metrics Collection Error",
			Message: "Failed to observe metric for service performance",
			Details: []WebErrorDetail{
				{
					Field:   "service_type",
					Message: "Invalid service type provided",
				},
			},
		}

		// Serialize to JSON
		jsonData, err := json.Marshal(expectedResponse)
		require.NoError(t, err, "Should serialize to JSON")

		// Verify JSON structure
		var parsed WebErrorResponse
		err = json.Unmarshal(jsonData, &parsed)
		require.NoError(t, err, "Should parse JSON correctly")

		// Validate structure matches exactly
		assert.Equal(t, expectedResponse.Error, parsed.Error, "Error field should match")
		assert.Equal(t, expectedResponse.Message, parsed.Message, "Message field should match")
		assert.Equal(t, expectedResponse.Details, parsed.Details, "Details should match")

		// Verify JSON contains expected fields
		jsonString := string(jsonData)
		assert.Contains(t, jsonString, `"error"`, "JSON should contain error field")
		assert.Contains(t, jsonString, `"message"`, "JSON should contain message field")
		assert.Contains(t, jsonString, `"details"`, "JSON should contain details field")
		assert.Contains(t, jsonString, `"field"`, "JSON should contain field in details")
	})

	// Test successful metrics endpoint (200)
	t.Run("MetricsEnabled200", func(t *testing.T) {
		// Save original state
		originalMetricsEnabled := metricsEnabled
		defer func() { metricsEnabled = originalMetricsEnabled }()

		// Enable metrics
		metricsEnabled = true

		// Create a simple registry for testing
		registry := prometheus.NewRegistry()
		testHandler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})

		// Create the metrics handler
		handler := Metrics(testHandler)

		// Create test request
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		// Call the handler
		handler(w, req, router.Params{})

		// Verify successful response
		assert.Equal(t, http.StatusOK, w.Code, "Should return 200 when metrics enabled")
		assert.Contains(t, w.Header().Get("Content-Type"), "text/plain", "Should return Prometheus format")
	})
}
func setupTestClientsAndSubclients() {
	if Tables == nil {
		Tables = &CONFIG.XTables{}
	}
	if Tables.SubClients == nil {
		Tables.SubClients = map[string]*CONFIG.SubClient{}
	}
	if Tables.Clients == nil {
		Tables.Clients = map[string]*CONFIG.Client{}
	}
	// Add all subclients/clients used in your tests
	Tables.SubClients["test-subclient"] = &CONFIG.SubClient{
		ID:            "test-subclient",
		SubClientName: "Test Subclient",
	}
	Tables.SubClients["subclient1"] = &CONFIG.SubClient{
		ID:            "subclient1",
		SubClientName: "Subclient 1",
	}
	Tables.Clients["test-client"] = &CONFIG.Client{
		ID:         "test-client",
		ClientName: "Test Client",
	}
	Tables.Clients["client1"] = &CONFIG.Client{
		ID:         "client1",
		ClientName: "Client 1",
	}
	// Add empty string entries for edge cases
	Tables.SubClients[""] = &CONFIG.SubClient{
		ID:            "",
		SubClientName: "",
	}
	Tables.Clients[""] = &CONFIG.Client{
		ID:         "",
		ClientName: "",
	}
}
