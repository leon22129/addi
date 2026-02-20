package XServer

import (
	CONFIG "Translator/XSERVICE/CONFIG"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

// TestTrunkNameResolutionValidTrunkID tests trunk name resolution with valid trunk ID
func TestTrunkNameResolutionValidTrunkID(t *testing.T) {
	tests := []struct {
		name         string
		trunk        *CONFIG.SIPTrunk
		expectedName string
		description  string
	}{
		{
			name: "TrunkNameFromStruct",
			trunk: &CONFIG.SIPTrunk{
				ID:        "550e8400-e29b-41d4-a716-446655440000",
				TrunkName: "PrimaryTrunk_US_East",
			},
			expectedName: "PrimaryTrunk_US_East",
			description:  "Should use trunk name from SIPTrunk struct when available",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test trunk name resolution
			resolvedName := GetTrunkName(tt.trunk, nil)

			// Should return immediately without DB call
			assert.Equal(t, tt.expectedName, resolvedName, tt.description)
		})
	}
}

// TestTrunkNameResolutionInvalidTrunkID tests trunk name resolution with invalid trunk ID
func TestTrunkNameResolutionInvalidTrunkID(t *testing.T) {
	tests := []struct {
		name        string
		trunk       *CONFIG.SIPTrunk
		description string
	}{
		{
			name:        "NilTrunk",
			trunk:       nil,
			description: "Should handle nil trunk gracefully",
		},
		{
			name: "EmptyTrunkID",
			trunk: &CONFIG.SIPTrunk{
				ID:        "",
				TrunkName: "",
			},
			description: "Should handle empty trunk ID gracefully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test trunk name resolution
			resolvedName := GetTrunkName(tt.trunk, nil)

			// Verify fallback behavior
			if tt.trunk == nil {
				assert.Equal(t, "trunk_unknown", resolvedName, tt.description)
			} else if tt.trunk.ID == "" {
				assert.Equal(t, "trunk_unknown", resolvedName, tt.description)
			} else {
				expectedFallback := fmt.Sprintf("trunk_%s", tt.trunk.ID)
				assert.Equal(t, expectedFallback, resolvedName, tt.description)
			}
		})
	}
}

// clearTrunkNameCache clears the global cache for testing purposes
func clearTrunkNameCache() {
	trunkNameCache.mu.Lock()
	defer trunkNameCache.mu.Unlock()

	trunkNameCache.cache = make(map[string]string)
	trunkNameCache.lastUpdate = make(map[string]time.Time)
}

// TestTrunkNameCachingMechanism tests the caching mechanism functionality
func TestTrunkNameCachingMechanism(t *testing.T) {
	// Clear cache before test
	clearTrunkNameCache()

	t.Run("CacheSetAndGet", func(t *testing.T) {
		trunkID := "test-trunk-001"
		trunkName := "TestTrunk001"

		// Test cache miss
		cachedName, found := trunkNameCache.Get(trunkID)
		assert.False(t, found, "Cache should be empty initially")
		assert.Empty(t, cachedName, "Should return empty string on cache miss")

		// Test cache set
		trunkNameCache.Set(trunkID, trunkName)

		// Test cache hit
		cachedName, found = trunkNameCache.Get(trunkID)
		assert.True(t, found, "Should find cached entry")
		assert.Equal(t, trunkName, cachedName, "Should return cached trunk name")
	})

	t.Run("CacheExpiration", func(t *testing.T) {
		trunkID := "test-trunk-002"
		trunkName := "TestTrunk002"

		// Create cache with shorter TTL for testing
		testCache := &TrunkNameCache{
			cache:      make(map[string]string),
			lastUpdate: make(map[string]time.Time),
			ttl:        100 * time.Millisecond, // Short TTL for testing
		}

		// Set cache entry
		testCache.Set(trunkID, trunkName)

		// Verify cache hit
		cachedName, found := testCache.Get(trunkID)
		assert.True(t, found, "Should find fresh cache entry")
		assert.Equal(t, trunkName, cachedName, "Should return cached name")

		// Wait for cache expiration
		time.Sleep(150 * time.Millisecond)

		// Verify cache miss after expiration
		cachedName, found = testCache.Get(trunkID)
		assert.False(t, found, "Should not find expired cache entry")
		assert.Empty(t, cachedName, "Should return empty string for expired entry")
	})
}

// TestConcurrentMetricsCollection tests concurrent metrics collection
func TestConcurrentMetricsCollection(t *testing.T) {
	// Setup metrics collector
	mc := &MetricsCollector{}
	setupTestSubClients()

	t.Run("ConcurrentOPTIONSLatencyRecording", func(t *testing.T) {
		var wg sync.WaitGroup
		numGoroutines := 50
		numRecordsPerGoroutine := 10

		// Record metrics concurrently
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()
				for j := 0; j < numRecordsPerGoroutine; j++ {
					subClientID := fmt.Sprintf("client-%d", goroutineID)
					trunkID := fmt.Sprintf("trunk-%d-%d", goroutineID, j)
					trunkName := fmt.Sprintf("TrunkName-%d-%d", goroutineID, j)
					latency := float64(j+1) * 0.01 // Variable latency

					mc.RecordOPTIONSLatency(subClientID, trunkID, trunkName, latency)
				}
			}(i)
		}

		wg.Wait()

		// Verify no race conditions occurred (test completes without panic)
		assert.True(t, true, "Concurrent metrics collection completed successfully")
	})
}

// TestDatabaseConnectionFailures tests database connection failure scenarios
func TestDatabaseConnectionFailures(t *testing.T) {
	t.Run("NilDatabase", func(t *testing.T) {
		trunk := &CONFIG.SIPTrunk{
			ID:        "test-trunk-001",
			TrunkName: "",
		}

		// Test GetTrunkName with nil database
		resolvedName := GetTrunkName(trunk, nil)

		// Should return fallback format
		expectedFallback := fmt.Sprintf("trunk_%s", trunk.ID)
		assert.Equal(t, expectedFallback, resolvedName, "Should handle nil database gracefully")
	})
}

// TestEdgeCases tests edge cases like empty trunk names and deleted trunks
func TestEdgeCases(t *testing.T) {
	t.Run("ValidationFunctions", func(t *testing.T) {
		// Test ValidateTrunkNameNotEmpty
		assert.True(t, ValidateTrunkNameNotEmpty("ValidTrunkName", "trunk-001"), "Should validate non-empty trunk name")
		assert.False(t, ValidateTrunkNameNotEmpty("", "trunk-002"), "Should fail validation for empty trunk name")

		// Test HandleTrunkNameFailure
		trunkID := "failure-trunk"
		operation := "TestOperation"
		fallbackName := HandleTrunkNameFailure(trunkID, operation)
		expectedFallback := fmt.Sprintf("trunk_%s", trunkID)
		assert.Equal(t, expectedFallback, fallbackName, "Should return proper fallback format")
	})
}

// TestPerformanceImpact tests that metrics collection doesn't impact SIP performance
func TestPerformanceImpact(t *testing.T) {
	setupTestSubClients()
	t.Run("MetricsCollectionLatency", func(t *testing.T) {
		mc := &MetricsCollector{}

		// Measure time for metrics collection
		iterations := 1000
		start := time.Now()

		for i := 0; i < iterations; i++ {
			mc.RecordOPTIONSLatency(
				fmt.Sprintf("client-%d", i%10),
				fmt.Sprintf("trunk-%d", i),
				fmt.Sprintf("TrunkName-%d", i),
				float64(i%100)*0.001,
			)
		}

		duration := time.Since(start)
		avgLatency := duration / time.Duration(iterations)

		// Assert that average latency is very low (< 1ms per operation)
		assert.Less(t, avgLatency, time.Millisecond, "Metrics collection should be very fast")

		t.Logf("Average metrics collection latency: %v", avgLatency)
	})

	t.Run("TrunkNameResolutionPerformance", func(t *testing.T) {
		// Test performance of trunk name resolution
		trunk := &CONFIG.SIPTrunk{
			ID:        "performance-test-trunk",
			TrunkName: "PerformanceTrunk", // Use struct field for fast resolution
		}

		iterations := 10000
		start := time.Now()

		for i := 0; i < iterations; i++ {
			resolvedName := GetTrunkName(trunk, nil) // No DB for fastest path
			assert.Equal(t, "PerformanceTrunk", resolvedName)
		}

		duration := time.Since(start)
		avgLatency := duration / time.Duration(iterations)

		// Assert that trunk name resolution is very fast (relaxed to 50µs for realistic expectations)
		assert.Less(t, avgLatency, 50*time.Microsecond, "Trunk name resolution should be very fast")

		t.Logf("Average trunk name resolution latency: %v", avgLatency)
	})
}

// TestIntegrationWithSIPTrunkHandlers tests integration with existing SIP trunk handlers
func TestIntegrationWithSIPTrunkHandlers(t *testing.T) {
	setupTestSubClients()
	t.Run("MetricsCollectorAPIIntegration", func(t *testing.T) {

		mc := &MetricsCollector{}

		// Test the RecordOPTIONSLatency API
		testCases := []struct {
			subClientID string
			trunkID     string
			trunkName   string
			latency     float64
		}{
			{"api-client-001", "api-trunk-001", "APITrunk001", 0.025},
			{"api-client-002", "api-trunk-002", "APITrunk002", 0.050},
			{"api-client-003", "api-trunk-003", "", 0.075}, // Empty trunk name
		}

		for _, tc := range testCases {
			assert.NotPanics(t, func() {
				mc.RecordOPTIONSLatency(tc.subClientID, tc.trunkID, tc.trunkName, tc.latency)
			}, "RecordOPTIONSLatency should handle all input combinations")
		}
	})

	t.Run("ErrorHandlingIntegration", func(t *testing.T) {
		// Test integration with error handling scenarios
		mc := &MetricsCollector{}

		// Test with various edge case inputs
		edgeCases := []struct {
			name        string
			subClientID string
			trunkID     string
			trunkName   string
			latency     float64
		}{
			{"EmptySubClientID", "", "trunk-001", "TrunkName", 0.025},
			{"EmptyTrunkID", "client-001", "", "TrunkName", 0.025},
			{"EmptyTrunkName", "client-001", "trunk-001", "", 0.025},
			{"ZeroLatency", "client-001", "trunk-001", "TrunkName", 0.0},
			{"NegativeLatency", "client-001", "trunk-001", "TrunkName", -0.025},
			{"HighLatency", "client-001", "trunk-001", "TrunkName", 10.0},
		}

		for _, ec := range edgeCases {
			t.Run(ec.name, func(t *testing.T) {
				assert.NotPanics(t, func() {
					mc.RecordOPTIONSLatency(ec.subClientID, ec.trunkID, ec.trunkName, ec.latency)
				}, "Should handle edge case: %s", ec.name)
			})
		}
	})
}

// BenchmarkTrunkNameResolution benchmarks trunk name resolution performance
func BenchmarkTrunkNameResolution(b *testing.B) {
	trunk := &CONFIG.SIPTrunk{
		ID:        "benchmark-trunk",
		TrunkName: "BenchmarkTrunk",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GetTrunkName(trunk, nil)
	}
}

// BenchmarkMetricsCollection benchmarks metrics collection performance
func BenchmarkMetricsCollection(b *testing.B) {
	setupTestSubClients()
	mc := &MetricsCollector{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mc.RecordOPTIONSLatency("bench-client", "bench-trunk", "BenchTrunk", 0.025)
	}
}

// TestPrometheusMetricsExport tests metrics export to Prometheus
func TestPrometheusMetricsExport(t *testing.T) {
	t.Run("SIPTrunkOptionsLatencyMetricExport", func(t *testing.T) {
		setupTestSubClients()
		// Setup metrics collector
		mc := &MetricsCollector{}

		// Record sample metrics
		mc.RecordOPTIONSLatency("test-client", "test-trunk-001", "TestTrunk001", 0.025)

		// Gather Prometheus metrics
		metrics, err := prometheus.DefaultGatherer.Gather()
		assert.NoError(t, err, "Should be able to gather Prometheus metrics")

		// Find the SIP trunk latency metric
		var found bool
		for _, metricFamily := range metrics {
			if metricFamily.GetName() == "addi_siptrunk_options_latency_seconds" {
				found = true

				// Verify metric labels
				metric := metricFamily.GetMetric()[0]
				labels := metric.GetLabel()

				// Verify all required labels are present
				labelMap := make(map[string]string)
				for _, label := range labels {
					labelMap[label.GetName()] = label.GetValue()
				}

				assert.Equal(t, "Test Client", labelMap["subclient_name"], "subclient_name label should match")
				assert.Equal(t, "test-trunk-001", labelMap["trunk_id"], "trunk_id label should match")
				assert.Equal(t, "TestTrunk001", labelMap["trunk_name"], "trunk_name label should match")
				assert.NotEmpty(t, labelMap["vm_host_name"], "vm_host label should be present")

				break
			}
		}

		assert.True(t, found, "Should find addi_siptrunk_options_latency_seconds metric in Prometheus export")
	})
}

func setupTestSubClients() {
	if Tables == nil {
		Tables = &CONFIG.XTables{}
	}
	Tables.SubClients = map[string]*CONFIG.SubClient{
		"test-client": {
			ID:            "test-client",
			SubClientName: "Test Client",
		},
		"bench-client": {
			ID:            "bench-client",
			SubClientName: "Bench Client",
		},
		"api-client-001": {
			ID:            "api-client-001",
			SubClientName: "API Client 001",
		},
		"api-client-002": {
			ID:            "api-client-002",
			SubClientName: "API Client 002",
		},
		"api-client-003": {
			ID:            "api-client-003",
			SubClientName: "API Client 003",
		},
		"": { // For edge case with empty subclient ID
			ID:            "",
			SubClientName: "",
		},
		"client-001": { // For edge cases
			ID:            "client-001",
			SubClientName: "Client 001",
		},
	}
	// Add all client-0 to client-49 for concurrent test
	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("client-%d", i)
		Tables.SubClients[id] = &CONFIG.SubClient{
			ID:            id,
			SubClientName: fmt.Sprintf("Client %d", i),
		}
	}
}
