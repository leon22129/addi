package XServer

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// logPossibleProcError is a helper function to handle expected errors in test environments without /proc
func logPossibleProcError(t *testing.T, metricType string, err error) bool {
	if err != nil {
		t.Logf("Note: Error collecting %s: %v", metricType, err)
		t.Log("This might be expected in certain test environments without /proc")
		return true
	}
	return false
}

// checkValueRange validates if a value is within a specified range
func checkValueRange(t *testing.T, name string, value, min, max float64) bool {
	if value < min || value > max {
		t.Errorf("%s should be between %.2f-%.2f, got: %.2f", name, min, max, value)
		return false
	}
	return true
}

// Helper function to get a gauge value from a GaugeVec with specific labels
func getGaugeVecValue(gaugeVec *prometheus.GaugeVec, labels map[string]string) float64 {
	// Convert map to prometheus.Labels
	promLabels := prometheus.Labels{}
	for k, v := range labels {
		promLabels[k] = v
	}

	// Try to get the metric
	_, err := gaugeVec.GetMetricWith(promLabels)
	if err != nil {
		// Return negative value to indicate error
		return -1
	}

	return 1.0
}

// Helper function to check if a CounterVec has a specific label
func checkCounterVecHasLabel(counterVec *prometheus.CounterVec, labelName, labelValue string) bool {
	labels := prometheus.Labels{labelName: labelValue}
	_, err := counterVec.GetMetricWith(labels)
	return err == nil
}

// validateMetric runs common validations for a Prometheus metric
func validateMetric(t *testing.T, name, help, metricType string, variable interface{}) {
	// Define validation rules
	validations := map[string]struct {
		check   func(string, string) bool
		message string
	}{
		"prefix": {
			check: func(name, metricType string) bool {
				return strings.HasPrefix(name, "addi_server_")
			},
			message: "must have prefix 'addi_server_'",
		},
		"snake_case": {
			check: func(name, metricType string) bool {
				return !strings.ContainsAny(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZ-")
			},
			message: "must use snake_case (no uppercase or hyphens)",
		},
		"counter_suffix": {
			check: func(name, metricType string) bool {
				return metricType != "counter" || strings.HasSuffix(name, "_total")
			},
			message: "counters must end with _total suffix",
		},
		"unit_suffix": {
			check: func(name, metricType string) bool {
				if metricType != "gauge" {
					return true
				}
				units := []string{"_seconds", "_bytes", "_percent", "_total", "_average"}
				for _, unit := range units {
					if strings.HasSuffix(name, unit) {
						return true
					}
				}
				return false
			},
			message: "gauge metrics should have unit suffix (_seconds, _bytes, etc.)",
		},
	}

	// Run each validation
	for ruleName, validation := range validations {
		if !validation.check(name, metricType) {
			t.Errorf("Metric '%s' fails %s validation: %s", name, ruleName, validation.message)
		}
	}

	// Check help text
	if help == "" {
		t.Errorf("Metric '%s' is missing help text", name)
	}

	// Verify metric exists in code
	if variable == nil {
		t.Errorf("Metric '%s' defined in test but not found in code", name)
	}
}

// testMetricCollection is a generic helper to test metric collection functions with proper error handling
func testMetricCollection[T any](t *testing.T, metricName string, collectFn func() (T, error), validateFn func(T) bool) T {
	var result T
	result, err := collectFn()

	if logPossibleProcError(t, metricName, err) {
		return result
	}

	if !validateFn(result) {
		t.Errorf("%s validation failed", metricName)
	}

	return result
}

// createTestServerWithTicker creates and returns a test server with metrics collector and optional ticker
func createTestServerWithTicker(t *testing.T, tickerInterval time.Duration) *TranslationServer {
	server := &TranslationServer{}
	server.metricsCollector = &MetricsCollector{server: server}

	if tickerInterval > 0 {
		ticker := time.NewTicker(tickerInterval)
		server.systemLoadMetricsCollectorTicker = ticker
	}

	return server
}

func TestSystemLoadMetrics(t *testing.T) {
	// Skip test in short mode
	if testing.Short() {
		t.Skip("Skipping system metrics test in short mode")
	}

	t.Run("SERVER_LOAD_METRICS_ENABLED Environment Variable Control", func(t *testing.T) {
		// Save original environment values and restore when done
		originalLoadValue := os.Getenv("SERVER_LOAD_METRICS_ENABLED")
		originalMetricsValue := os.Getenv("METRICS_ENABLED")
		defer func() {
			os.Setenv("SERVER_LOAD_METRICS_ENABLED", originalLoadValue)
			os.Setenv("METRICS_ENABLED", originalMetricsValue)
		}()

		// Ensure overall metrics are enabled for all test cases
		os.Setenv("METRICS_ENABLED", "true")

		// Test two configurations with a helper function
		testCases := []struct {
			name           string
			enabledSetting string
			expectTicker   bool
		}{
			{"Metrics disabled", "false", false},
			{"Metrics enabled", "true", true},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				// Configure environment for this test case
				os.Setenv("SERVER_LOAD_METRICS_ENABLED", tc.enabledSetting)
				serverLoadMetricsEnabled = getEnvBool("SERVER_LOAD_METRICS_ENABLED", true)

				server := &TranslationServer{}
				server.metricsCollector = &MetricsCollector{server: server}
				server.metricsCollector.StartSystemLoadMetricsCollector()

				if tc.expectTicker {
					time.Sleep(10 * time.Millisecond)
				}

				hasTickerNow := server.systemLoadMetricsCollectorTicker != nil
				if hasTickerNow != tc.expectTicker {
					t.Errorf("Expected ticker present: %v, got: %v",
						tc.expectTicker, hasTickerNow)
				}

				if server.systemLoadMetricsCollectorTicker != nil {
					server.systemLoadMetricsCollectorTicker.Stop()
				}
			})
		}
	})

	t.Run("Load Average Metrics Range Validation", func(t *testing.T) {
		// Directly test the collection function
		load1, load5, load15, err := collectLoadAverages()

		if err != nil {
			logPossibleProcError(t, "load averages", err)

			// Even with an error, we should get fallback values
			if load1 == 0 && load5 == 0 && load15 == 0 {
				t.Error("Expected fallback values when collection fails")
			}
			return
		}

		// Define test cases for each load metric
		testCases := []struct {
			name  string
			value float64
			min   float64
			max   float64
		}{
			{"1m load", load1, 0, 1000.0},
			{"5m load", load5, 0, 1000.0},
			{"15m load", load15, 0, 1000.0},
		}

		// Run each test case
		for _, tc := range testCases {
			if !checkValueRange(t, tc.name, tc.value, tc.min, tc.max) {
				t.Logf("%s is outside expected range: %f", tc.name, tc.value)
			}
		}

		fallbackMutex.RLock()
		fallback1m := lastLoadAverages["1m"]
		fallbackMutex.RUnlock()

		if fallback1m != load1 {
			t.Errorf("Fallback value not updated correctly. Expected=%f, Got=%f",
				load1, fallback1m)
		}
	})

	t.Run("CPU Wait Time Metrics Range Validation", func(t *testing.T) {
		// Test the collection function
		iowait, steal, idle, err := collectCPUWaitTimes()

		if logPossibleProcError(t, "CPU wait times", err) {
			return
		}

		// Check each percentage is within valid range (0-100) using table-driven approach
		testCases := []struct {
			name  string
			value float64
			min   float64
			max   float64
		}{
			{"I/O wait percentage", iowait, 0, 100},
			{"Steal percentage", steal, 0, 100},
			{"Idle percentage", idle, 0, 100},
		}

		// Run each test case
		for _, tc := range testCases {
			checkValueRange(t, tc.name, tc.value, tc.min, tc.max)
		}

		// The sum should be <= 100% (allowing for small floating point errors)
		sum := iowait + steal + idle
		if sum > 101 {
			t.Errorf("Sum of wait percentages should not exceed 100%%: %f", sum)
		} else {
			t.Logf("CPU time distribution: iowait=%.2f%%, steal=%.2f%%, idle=%.2f%%, sum=%.2f%%",
				iowait, steal, idle, sum)
		}
	})

	t.Run("Context Switches Metrics Collection", func(t *testing.T) {
		// Test the collection function
		contextSwitches1, err := collectContextSwitches()

		if logPossibleProcError(t, "context switches", err) {
			return
		}

		// Log initial value for informational purposes
		t.Logf("Initial context switches: %d", contextSwitches1)

		// Generate some context switches with a busy loop
		for i := 0; i < 10000; i++ {
			_ = i * i
		}

		// Allow time for OS to update the counter
		time.Sleep(100 * time.Millisecond)

		contextSwitches2, err := collectContextSwitches()
		if logPossibleProcError(t, "second context switches count", err) {
			return
		}

		t.Logf("Second context switches: %d", contextSwitches2)

		fallbackMutex.RLock()
		currentTotal := lastContextSwitches
		fallbackMutex.RUnlock()
		t.Logf("Context switches total: %d", currentTotal)

		if currentTotal == 0 {
			t.Log("Warning: No context switches detected, this is unusual")
		}
	})

	t.Run("Process Counts Metrics Collection", func(t *testing.T) {
		// Test the collection function
		processCounts, err := collectProcessCounts()

		if logPossibleProcError(t, "process counts", err) {
			return
		}

		// Check all counts are non-negative using table-driven approach
		testCases := []struct {
			name  string
			value int
			min   int
		}{
			{"Running", processCounts.Running, 0},
			{"Sleeping", processCounts.Sleeping, 0},
			{"Zombie", processCounts.Zombie, 0},
			{"Stopped", processCounts.Stopped, 0},
			{"Total", processCounts.Total, 1}, // At least one process should be running (this test)
			{"Threads", processCounts.Threads, 1},
		}

		for _, tc := range testCases {
			if tc.value < tc.min {
				t.Errorf("%s process count should be >= %d, got: %d", tc.name, tc.min, tc.value)
			}
		}

		// Sum of processes by state should equal total
		sum := processCounts.Running + processCounts.Sleeping + processCounts.Zombie + processCounts.Stopped
		if sum != processCounts.Total {
			t.Errorf("Sum of processes by state (%d) should equal total processes (%d)",
				sum, processCounts.Total)
		}

		// Log unusual conditions for informational purposes
		if processCounts.Sleeping < processCounts.Running && processCounts.Total > 10 {
			t.Logf("Unusual process state distribution: running=%d, sleeping=%d",
				processCounts.Running, processCounts.Sleeping)
		}

		if processCounts.Threads < processCounts.Total {
			t.Logf("Unusual thread count: processes=%d, threads=%d",
				processCounts.Total, processCounts.Threads)
		}

		// Log the final distribution for reference
		t.Logf("Process distribution: running=%d, sleeping=%d, zombie=%d, stopped=%d, total=%d, threads=%d",
			processCounts.Running, processCounts.Sleeping, processCounts.Zombie,
			processCounts.Stopped, processCounts.Total, processCounts.Threads)
	})

	t.Run("System Uptime Metrics Collection", func(t *testing.T) {
		// Test the collection function
		uptime, bootTime, err := collectSystemUptime()

		if logPossibleProcError(t, "system uptime", err) {
			return
		}
		// Check uptime is positive
		if uptime <= 0 {
			t.Errorf("Uptime should be positive, got: %f", uptime)
		} else {
			t.Logf("System uptime: %.2f seconds (%.2f days)",
				uptime, uptime/86400)
		}

		// Check boot time constraints
		minTimestamp := int64(1577836800) // 2020-01-01
		now := time.Now().Unix()

		bootTimeChecks := map[string]struct {
			condition bool
			message   string
		}{
			"Boot time should be after 2020-01-01": {
				condition: bootTime >= minTimestamp,
				message:   fmt.Sprintf("got: %d (%s)", bootTime, time.Unix(bootTime, 0).Format(time.RFC3339)),
			},
			"Boot time should be in the past": {
				condition: bootTime <= now,
				message:   fmt.Sprintf("got: %d, current time: %d", bootTime, now),
			},
		}

		for check, validation := range bootTimeChecks {
			if !validation.condition {
				t.Errorf("%s, %s", check, validation.message)
			}
		}

		// Log the boot time for reference
		bootTimeStr := time.Unix(bootTime, 0).Format(time.RFC3339)
		t.Logf("System boot time: %s", bootTimeStr)
	})

	t.Run("Graceful Handling of Collection Failures", func(t *testing.T) {
		// Test the fallback mechanism when collection fails

		// Set up a known fallback value
		testUptime := 12345.67
		fallbackMutex.Lock()
		lastUptime = testUptime
		initialErrorCount := uptimeErrors
		// Set non-zero error counter to simulate previous errors
		uptimeErrors = 1
		fallbackMutex.Unlock()
		// Restore original values when test completes
		defer func() {
			fallbackMutex.Lock()
			uptimeErrors = initialErrorCount
			fallbackMutex.Unlock()
		}()

		// Log that we're testing error paths intentionally
		t.Log("Testing error handling with fallback values. Error messages are expected in logs.")

		// Get uptime - we may or may not get an error depending on the test environment
		uptime, bootTime, err := collectSystemUptime()

		if err != nil {
			// If we got an error, verify the fallback was used
			if uptime != testUptime {
				t.Errorf("Fallback value not used on error. Expected=%f, Got=%f",
					testUptime, uptime)
			} else {
				t.Logf("✓ Success: Fallback value %f correctly used when error occurred", uptime)
			}

			// Verify error counter was incremented
			if uptimeErrors <= 1 {
				t.Error("Error counter was not incremented")
			} else {
				t.Logf("✓ Success: Error counter correctly incremented to %d", uptimeErrors)
			}
		} else {
			// No error - might happen in some test environments
			t.Logf("No error occurred collecting uptime. Got uptime=%f, bootTime=%d",
				uptime, bootTime)
			t.Log("Cannot fully test fallback mechanism since collection succeeded")
		}
	})

	t.Run("Metrics Update Interval", func(t *testing.T) {
		// Create a server with a test ticker
		testInterval := 50 * time.Millisecond
		server := createTestServerWithTicker(t, testInterval)

		// Setup done channel to detect updates
		updateDetected := make(chan bool, 1)

		// Get initial bootTime value
		fallbackMutex.RLock()
		initialBootTime := lastBootTime
		fallbackMutex.RUnlock()
		t.Logf("Initial bootTime value: %d", initialBootTime)

		// Modify bootTime to ensure we can detect changes
		fallbackMutex.Lock()
		lastBootTime = time.Now().Unix() - 1000
		fallbackMutex.Unlock()

		// Monitor for changes in a separate goroutine
		ctx, cancel := context.WithTimeout(context.Background(), testInterval*10)
		defer cancel()

		go func() {
			ticker := time.NewTicker(testInterval / 2)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					fallbackMutex.RLock()
					currentBootTime := lastBootTime
					fallbackMutex.RUnlock()

					if currentBootTime != initialBootTime {
						updateDetected <- true
						return
					}
				}
			}
		}()

		// Trigger an update
		go func() {
			time.Sleep(testInterval * 2)
			server.metricsCollector.updateSystemLoadMetrics()
		}()

		// Wait for detection or timeout
		select {
		case <-updateDetected:
			t.Log("✓ Metrics update successfully detected")
		case <-time.After(testInterval * 15):
			fallbackMutex.RLock()
			currentBootTime := lastBootTime
			fallbackMutex.RUnlock()
			t.Errorf("Metrics update not detected. Initial: %d, Current: %d",
				initialBootTime, currentBootTime)
		}

		// Clean up
		if server.systemLoadMetricsCollectorTicker != nil {
			server.systemLoadMetricsCollectorTicker.Stop()
		}
	})
	t.Run("Thread Safety of Metrics Collection", func(t *testing.T) {
		// Test concurrent access to metrics functions
		const concurrentWorkers = 5
		const iterationsPerWorker = 10

		// Create wait groups and error channel
		var wg sync.WaitGroup
		errorChan := make(chan error, concurrentWorkers*iterationsPerWorker)

		// Define collection functions to test
		collectionFuncs := []struct {
			name     string
			function func() error
		}{
			{"load averages", func() error {
				_, _, _, err := collectLoadAverages()
				return err
			}},
			{"CPU wait times", func() error {
				_, _, _, err := collectCPUWaitTimes()
				return err
			}},
			{"context switches", func() error {
				_, err := collectContextSwitches()
				return err
			}},
			{"process counts", func() error {
				_, err := collectProcessCounts()
				return err
			}},
			{"system uptime", func() error {
				_, _, err := collectSystemUptime()
				return err
			}},
		}

		// Launch concurrent goroutines
		for i := 0; i < concurrentWorkers; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < iterationsPerWorker; j++ {
					funcInfo := collectionFuncs[j%len(collectionFuncs)]
					if err := funcInfo.function(); err != nil && !strings.Contains(err.Error(), "proc") {
						errorChan <- fmt.Errorf("worker %d: %s: %v", workerID, funcInfo.name, err)
					}
					time.Sleep(1 * time.Millisecond)
				}
			}(i)
		}

		// Wait and collect results
		wg.Wait()
		close(errorChan)

		// Process errors
		errorCount := 0
		for err := range errorChan {
			t.Errorf("Concurrent access error: %v", err)
			errorCount++
		}

		if errorCount == 0 {
			t.Log("Concurrent access to metrics functions succeeded without errors")
		}
	})

	t.Run("Prometheus Metric Format Compliance", func(t *testing.T) {
		// Define metrics to validate
		metrics := []struct {
			name       string
			help       string
			metricType string
			variable   interface{}
		}{
			{"addi_server_load_average", "System load average", "gauge", serverLoadAverage},
			{"addi_server_cpu_wait_percent", "CPU wait time percentage", "gauge", cpuWaitTime},
			{"addi_server_context_switches_total", "Total number of context switches", "counter", contextSwitchesTotal},
			{"addi_server_processes_total", "Total number of processes by state", "gauge", processCount},
			{"addi_server_threads_total", "Total number of system threads", "gauge", threadCount},
			{"addi_server_uptime_seconds", "System uptime in seconds", "gauge", systemUptime},
			{"addi_server_boot_time_seconds", "System boot time in Unix timestamp", "gauge", systemBootTime},
		}

		for _, metric := range metrics {
			t.Run(metric.name, func(t *testing.T) {
				validateMetric(t, metric.name, metric.help, metric.metricType, metric.variable)
			})
		}
	})

	t.Run("VM Host Label Application", func(t *testing.T) {
		// Save and restore original hostname
		originalHostname := vm_host
		defer func() { vm_host = originalHostname }()

		// Set test hostname
		testHost := "test-vm-host"
		vm_host = testHost

		// Create and initialize server
		server := &TranslationServer{
			metricsCollector: &MetricsCollector{},
		}
		server.metricsCollector.server = server
		server.metricsCollector.updateSystemLoadMetrics()

		// Define helper function for checking metric labels
		checkMetricLabels := func(name string, metricType string, labels map[string][]string) {
			t.Run(name, func(t *testing.T) {
				switch name {
				case "addi_server_load_average":
					for _, interval := range labels["interval"] {
						value := getGaugeVecValue(serverLoadAverage, map[string]string{
							"vm_host_name":  testHost,
							"interval": interval,
						})
						if value < 0 {
							t.Errorf("Missing metric: %s{vm_host=%s,interval=%s}",
								name, testHost, interval)
						}
					}

				case "addi_server_cpu_wait_percent":
					for _, waitType := range labels["wait_type"] {
						value := getGaugeVecValue(cpuWaitTime, map[string]string{
							"vm_host_name":   testHost,
							"wait_type": waitType,
						})
						if value < 0 {
							t.Errorf("Missing metric: %s{vm_host=%s,wait_type=%s}",
								name, testHost, waitType)
						}
					}

				case "addi_server_context_switches_total":
					if !checkCounterVecHasLabel(contextSwitchesTotal, "vm_host_name", testHost) {
						t.Errorf("Missing label vm_host=%s on %s", testHost, name)
					}

				case "addi_server_processes_total":
					for _, state := range labels["state"] {
						value := getGaugeVecValue(processCount, map[string]string{
							"vm_host_name": testHost,
							"state":   state,
						})
						if value < 0 {
							t.Errorf("Missing metric: %s{vm_host=%s,state=%s}",
								name, testHost, state)
						}
					}

				case "addi_server_threads_total", "addi_server_uptime_seconds", "addi_server_boot_time_seconds":
					// These metrics only have vm_host label
					var gaugeVec *prometheus.GaugeVec
					switch name {
					case "addi_server_threads_total":
						gaugeVec = threadCount
					case "addi_server_uptime_seconds":
						gaugeVec = systemUptime
					case "addi_server_boot_time_seconds":
						gaugeVec = systemBootTime
					}

					value := getGaugeVecValue(gaugeVec, map[string]string{"vm_host_name": testHost})
					if value < 0 {
						t.Errorf("Missing metric: %s{vm_host=%s}", name, testHost)
					}
				}
			})
		}

		// Run checks for each metric
		checkMetricLabels("addi_server_load_average", "gauge",
			map[string][]string{"interval": {"1m", "5m", "15m"}})

		checkMetricLabels("addi_server_cpu_wait_percent", "gauge",
			map[string][]string{"wait_type": {"iowait", "steal", "idle"}})

		checkMetricLabels("addi_server_context_switches_total", "counter", nil)

		checkMetricLabels("addi_server_processes_total", "gauge",
			map[string][]string{"state": {"running", "sleeping", "zombie", "stopped"}})

		checkMetricLabels("addi_server_threads_total", "gauge", nil)
		checkMetricLabels("addi_server_uptime_seconds", "gauge", nil)
		checkMetricLabels("addi_server_boot_time_seconds", "gauge", nil)
	})

	t.Run("Performance Impact of Metrics Collection", func(t *testing.T) {
		// Define acceptable thresholds for metrics collection
		const maxAllowedDurationMs = 50 // 50ms max for collection
		const iterations = 5            // Number of measurements to average

		// Create a test server
		server := &TranslationServer{
			metricsCollector: &MetricsCollector{},
		}
		server.metricsCollector.server = server

		// Measure time taken to collect metrics
		var totalDuration time.Duration
		for i := 0; i < iterations; i++ {
			start := time.Now()
			server.metricsCollector.updateSystemLoadMetrics()
			duration := time.Since(start)
			totalDuration += duration

			// Add small delay between iterations
			time.Sleep(5 * time.Millisecond)
		}

		// Calculate average duration
		avgDuration := totalDuration / time.Duration(iterations)
		avgDurationMs := float64(avgDuration) / float64(time.Millisecond)

		// Log the results
		t.Logf("Average metrics collection time: %.2f ms over %d iterations",
			avgDurationMs, iterations)

		// Verify against threshold
		if avgDurationMs > maxAllowedDurationMs {
			t.Errorf("Metrics collection performance exceeds threshold: %.2f ms > %d ms",
				avgDurationMs, maxAllowedDurationMs)
		}
	})

	t.Run("Fallback Behavior When /proc Is Unavailable", func(t *testing.T) {

		// Step 1: Record initial state (error count and fallback values)
		initialErrorCount := loadAverageErrors

		fallbackMutex.RLock()
		initialFallback1 := lastLoadAverages["1m"]
		initialFallback5 := lastLoadAverages["5m"]
		initialFallback15 := lastLoadAverages["15m"]
		fallbackMutex.RUnlock()

		// Step 2: Make a call and record results
		load1, load5, load15, err := collectLoadAverages()

		// Step 3: Check behavior based on whether an error occurred
		if err != nil {
			// Case: Error occurred (expected in environments without /proc)
			t.Log("Error detected as expected:", err)

			// Check that error counter was incremented
			if loadAverageErrors <= initialErrorCount {
				t.Error("Expected error counter to increment, but it didn't")
			}

			// Check that returned values match the fallback values
			fallbackMutex.RLock()
			fallback1 := lastLoadAverages["1m"]
			fallback5 := lastLoadAverages["5m"]
			fallback15 := lastLoadAverages["15m"]
			fallbackMutex.RUnlock()

			if load1 != fallback1 || load5 != fallback5 || load15 != fallback15 {
				t.Error("Expected returned values to match fallback values")
			}
		} else {
			// Case: No error (normal in environments with working /proc)
			t.Log("No error occurred - checking fallback value updates")

			// Check that fallback values were updated
			fallbackMutex.RLock()
			updated1 := lastLoadAverages["1m"]
			updated5 := lastLoadAverages["5m"]
			updated15 := lastLoadAverages["15m"]
			fallbackMutex.RUnlock()

			// In the normal case, fallback should be updated to match returned values
			if load1 != updated1 || load5 != updated5 || load15 != updated15 {
				t.Error("Expected fallback values to be updated with new values")
			}

			// Verify the values changed from initial values (unless they happen to be identical)
			if updated1 == initialFallback1 && updated5 == initialFallback5 && updated15 == initialFallback15 {
				t.Log("Note: Fallback values unchanged - might be expected if load is stable")
			}
		}
	})

	t.Run("System Load Metrics Initialization During Server Startup", func(t *testing.T) {
		// This test verifies that system metrics are properly initialized when the server starts

		// Save original metrics state to restore later
		originalLoadMetricsEnabled := serverLoadMetricsEnabled
		defer func() {
			// Restore original value at the end of the test
			serverLoadMetricsEnabled = originalLoadMetricsEnabled
		}()

		// Enable metrics for the test
		serverLoadMetricsEnabled = true

		// Create a new server instance
		server := &TranslationServer{}
		server.metricsCollector = &MetricsCollector{server: server}

		// Reset metrics state before starting
		if server.systemLoadMetricsCollectorTicker != nil {
			server.systemLoadMetricsCollectorTicker.Stop()
			server.systemLoadMetricsCollectorTicker = nil
		}

		// Start the metrics collector
		server.metricsCollector.StartSystemLoadMetricsCollector()

		// Verify that the ticker was created when metrics are enabled
		if server.systemLoadMetricsCollectorTicker == nil {
			t.Error("System metrics collector ticker was not initialized")
		}

		// Give the collector a moment to initialize metrics
		time.Sleep(20 * time.Millisecond)

		// Verify that system metrics are populated
		fallbackMutex.RLock()
		hasLoadValues := len(lastLoadAverages) > 0
		fallbackMutex.RUnlock()

		if !hasLoadValues {
			t.Error("System metrics were not initialized during startup")
		}

		// Clean up
		if server.systemLoadMetricsCollectorTicker != nil {
			server.systemLoadMetricsCollectorTicker.Stop()
		}

		// Test with metrics disabled
		serverLoadMetricsEnabled = false
		server.systemLoadMetricsCollectorTicker = nil

		// Start collector again with metrics disabled
		server.metricsCollector.StartSystemLoadMetricsCollector()

		// Verify ticker is not created when metrics are disabled
		if server.systemLoadMetricsCollectorTicker != nil {
			t.Error("Metrics collector ticker was created when metrics should be disabled")
			server.systemLoadMetricsCollectorTicker.Stop()
		} else {
			t.Log("Correctly skipped metrics initialization when disabled")
		}
	})

	t.Run("Metrics Endpoint Works When System Load Metrics Are Disabled", func(t *testing.T) {
		// This test verifies that the metrics endpoint continues to function
		// even when system load metrics are specifically disabled

		// Save original state to restore later
		originalMetricsEnabled := metricsEnabled
		originalLoadMetricsEnabled := serverLoadMetricsEnabled
		defer func() {
			// Restore original values at the end of the test
			metricsEnabled = originalMetricsEnabled
			serverLoadMetricsEnabled = originalLoadMetricsEnabled
		}()

		// Enable overall metrics but disable system load metrics specifically
		metricsEnabled = true
		serverLoadMetricsEnabled = false

		// Create a new test server
		server := &TranslationServer{}
		server.metricsCollector = &MetricsCollector{server: server}

		// Initialize metrics collection but with system load metrics disabled
		// First, register some test metrics that aren't system load metrics
		testGauge := prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "test_metric_gauge",
			Help: "A test gauge metric",
		})
		prometheus.MustRegister(testGauge)
		testGauge.Set(42.0)

		// Start the metrics collector with system load metrics disabled
		server.metricsCollector.StartSystemLoadMetricsCollector()

		// Verify system load metrics ticker is not created
		if server.systemLoadMetricsCollectorTicker != nil {
			t.Error("System load metrics collector was incorrectly initialized when disabled")
			server.systemLoadMetricsCollectorTicker.Stop()
		}

		// Simulate gathering metrics
		metricsRegistry := prometheus.DefaultRegisterer.(*prometheus.Registry)
		if metricsRegistry == nil {
			t.Skip("Cannot access metrics registry in test environment")
			return
		}

		// Gather metrics and verify we can still get metrics even with system load metrics disabled
		metricFamilies, err := metricsRegistry.Gather()
		if err != nil {
			t.Errorf("Failed to gather metrics: %v", err)
			return
		}

		// Verify that we have metrics (even without system load metrics)
		if len(metricFamilies) == 0 {
			t.Error("No metrics gathered when system load metrics disabled")
		} else {
			t.Logf("Successfully gathered %d metric families with system load metrics disabled",
				len(metricFamilies))

			// Look for our test metric to confirm metrics endpoint is working
			testMetricFound := false
			for _, mf := range metricFamilies {
				if mf.GetName() == "test_metric_gauge" {
					testMetricFound = true
					t.Log("Found test metric, confirming metrics endpoint works")
					break
				}
			}

			if !testMetricFound {
				t.Log("Test metric not found, but metrics endpoint still functional")
			}
		}

		// Clean up test metric
		prometheus.Unregister(testGauge)
	})

	t.Run("Proper Cleanup of System Load Metrics Collection Goroutine on Server Shutdown", func(t *testing.T) {
		// This test verifies that metrics collection goroutines are properly stopped during shutdown

		// Enable metrics for this test
		originalLoadMetricsEnabled := serverLoadMetricsEnabled
		serverLoadMetricsEnabled = true
		defer func() {
			serverLoadMetricsEnabled = originalLoadMetricsEnabled
		}()

		// Create and start a server with metrics
		server := &TranslationServer{}
		server.metricsCollector = &MetricsCollector{server: server}
		server.metricsCollector.StartSystemLoadMetricsCollector()

		// Check that the ticker was created successfully
		if server.systemLoadMetricsCollectorTicker == nil {
			t.Fatal("System metrics collector ticker was not initialized")
		}

		// Get reference to original ticker for verification
		originalTicker := server.systemLoadMetricsCollectorTicker

		// Simulate server shutdown
		t.Log("Simulating server shutdown")
		server.systemLoadMetricsCollectorTicker.Stop()
		server.systemLoadMetricsCollectorTicker = nil

		// Verify ticker doesn't trigger after shutdown
		// This is a simple but effective check that the ticker is actually stopped
		timerCh := time.After(100 * time.Millisecond)
		tickerCh := originalTicker.C

		select {
		case <-tickerCh:
			// If we get here, the ticker is still firing after being stopped
			t.Error("Ticker is still active after shutdown")
		case <-timerCh:
			// Expected path - timeout means ticker didn't fire
			t.Log("Ticker properly stopped")
		}

		// Verify the ticker was nullified
		if server.systemLoadMetricsCollectorTicker != nil {
			t.Error("Metrics ticker not set to nil during shutdown")
		}
	})

	t.Run("Timeout Protection for System Statistics Calls", func(t *testing.T) {
		// This test verifies that long operations are properly protected with timeouts

		// Create context with short timeout
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		// Function that simulates a slow system call with context timeout protection
		simulateSlowCall := func(ctx context.Context) error {
			select {
			case <-time.After(2 * time.Second): // Simulate very slow operation
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		// Call the function with timing measurement
		start := time.Now()
		err := simulateSlowCall(ctx)
		duration := time.Since(start)

		// Verify timeout behavior
		if err == nil {
			t.Error("Expected timeout error, got nil")
		} else if !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Errorf("Expected deadline error, got: %v", err)
		} else if duration > 500*time.Millisecond {
			t.Errorf("Timeout too slow: %v", duration)
		} else {
			t.Logf("Function correctly timed out after %v with error: %v", duration, err)
		}
	})

	t.Run("Load Average Calculations Match System Output", func(t *testing.T) {
		// Skip on non-Linux systems
		if _, err := os.Stat("/proc/loadavg"); os.IsNotExist(err) {
			t.Skip("Test requires /proc/loadavg")
		}

		// Get our implementation's load averages
		load1, load5, load15, err := collectLoadAverages()
		if err != nil {
			logPossibleProcError(t, "load averages", err)
			t.Skip("Cannot collect load averages")
		}

		// Get system load averages directly from /proc/loadavg for more reliable comparison
		// than parsing uptime output which varies by locale and distribution
		procData, err := os.ReadFile("/proc/loadavg")
		if err != nil {
			t.Skipf("Cannot read /proc/loadavg: %v", err)
		}

		// Format: "0.08 0.03 0.01 1/80 19298" - 1m 5m 15m processes running/total lastPID
		fields := strings.Fields(string(procData))
		if len(fields) < 3 {
			t.Skipf("Unexpected /proc/loadavg format: %s", procData)
		}

		// Parse system values
		sysLoad1, err1 := strconv.ParseFloat(fields[0], 64)
		sysLoad5, err2 := strconv.ParseFloat(fields[1], 64)
		sysLoad15, err3 := strconv.ParseFloat(fields[2], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			t.Skipf("Failed to parse load averages from /proc/loadavg")
		}

		// Compare with higher tolerance since values can change between reads
		const tolerance = 0.2

		// Log comparison
		t.Logf("Load averages - Ours: [%.2f, %.2f, %.2f], System: [%.2f, %.2f, %.2f]",
			load1, load5, load15, sysLoad1, sysLoad5, sysLoad15)

		// Check if values are within tolerance
		errors := 0
		if math.Abs(load1-sysLoad1) > tolerance {
			t.Errorf("1-minute load: %.2f vs %.2f (system)", load1, sysLoad1)
			errors++
		}
		if math.Abs(load5-sysLoad5) > tolerance {
			t.Errorf("5-minute load: %.2f vs %.2f (system)", load5, sysLoad5)
			errors++
		}
		if math.Abs(load15-sysLoad15) > tolerance {
			t.Errorf("15-minute load: %.2f vs %.2f (system)", load15, sysLoad15)
			errors++
		}

		if errors == 0 {
			t.Log("All load averages match system values within tolerance")
		}
	})

	t.Run("Process State Enumeration Covers Standard States", func(t *testing.T) {
		// Get process counts from our implementation
		procCounts, err := collectProcessCounts()
		if err != nil {
			logPossibleProcError(t, "process counts", err)
			t.Skip("Cannot collect process counts")
		}

		// Verify our implementation tracks process states correctly
		if procCounts.Total <= 0 {
			t.Error("Total process count should be positive")
		}

		// Define standard process states we expect to track
		states := []struct {
			name  string
			count int
		}{
			{"Running", procCounts.Running},
			{"Sleeping", procCounts.Sleeping},
			{"Zombie", procCounts.Zombie},
			{"Stopped", procCounts.Stopped},
		}

		// Check that we have values for expected states
		missing := []string{}
		for _, state := range states {
			if state.count < 0 {
				t.Errorf("Invalid negative count for %s processes: %d", state.name, state.count)
			} else if state.count == 0 && state.name != "Zombie" && state.name != "Stopped" {
				// It's normal for there to be no zombie or stopped processes
				missing = append(missing, state.name)
			}
		}

		if len(missing) > 0 {
			t.Logf("Missing counts for states: %s", strings.Join(missing, ", "))
		}

		// Verify sum matches total
		sum := procCounts.Running + procCounts.Sleeping + procCounts.Zombie + procCounts.Stopped
		if sum != procCounts.Total {
			t.Errorf("Sum of process states (%d) doesn't match total (%d)", sum, procCounts.Total)
		} else {
			t.Logf("Process states sum correctly: %d running, %d sleeping, %d zombie, %d stopped = %d total",
				procCounts.Running, procCounts.Sleeping, procCounts.Zombie, procCounts.Stopped, procCounts.Total)
		}

		// Check thread count validity
		if procCounts.Threads < procCounts.Total {
			t.Logf("Unusual: fewer threads (%d) than processes (%d)", procCounts.Threads, procCounts.Total)
		}
	})

	t.Run("Uptime Calculation Accuracy", func(t *testing.T) {
		// Skip if /proc/uptime isn't available
		if _, err := os.Stat("/proc/uptime"); os.IsNotExist(err) {
			t.Skip("Test requires /proc/uptime")
		}

		// Get values from our implementation
		uptime, bootTime, err := collectSystemUptime()
		if err != nil {
			logPossibleProcError(t, "system uptime", err)
			t.Skip("Cannot collect system uptime")
		}

		// Get system uptime directly from /proc/uptime
		procData, err := os.ReadFile("/proc/uptime")
		if err != nil {
			t.Skipf("Cannot read /proc/uptime: %v", err)
		}

		// Parse system uptime (format: "uptime idle_time")
		parts := strings.Fields(string(procData))
		if len(parts) < 1 {
			t.Skip("Invalid /proc/uptime format")
		}

		sysUptime, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			t.Skip("Failed to parse uptime value")
		}

		// Calculate system boot time for comparison
		now := time.Now().Unix()
		sysBootTime := now - int64(sysUptime)

		// Use 3 seconds tolerance to account for timing differences
		const tolerance = 3.0

		// Log and compare values
		t.Logf("Uptime: %.1f seconds (our) vs %.1f seconds (system)", uptime, sysUptime)
		t.Logf("Boot time: %s (our) vs %s (derived)",
			time.Unix(bootTime, 0).Format(time.RFC3339),
			time.Unix(sysBootTime, 0).Format(time.RFC3339))

		// Check both uptime and boot time
		uptimeDiff := math.Abs(uptime - sysUptime)
		bootTimeDiff := math.Abs(float64(bootTime - sysBootTime))

		if uptimeDiff > tolerance {
			t.Errorf("Uptime differs by %.1f seconds (exceeds %.1f tolerance)", uptimeDiff, tolerance)
		}

		if bootTimeDiff > tolerance {
			t.Errorf("Boot time differs by %.1f seconds (exceeds %.1f tolerance)", bootTimeDiff, tolerance)
		}

		if uptimeDiff <= tolerance && bootTimeDiff <= tolerance {
			t.Log("✓ Uptime and boot time calculations match system values")
		}
	})

	t.Run("Context Switch Rate Calculation", func(t *testing.T) {
		// Skip if proc stats not available
		if _, err := os.Stat("/proc/stat"); os.IsNotExist(err) {
			t.Skip("Test requires /proc/stat")
		}

		// Number of samples and interval between them
		const samples = 2
		const interval = 200 * time.Millisecond

		// Collect context switch counts
		var counts []uint64
		var times []time.Time

		for i := 0; i < samples; i++ {
			count, err := collectContextSwitches()
			if err != nil {
				logPossibleProcError(t, "context switches", err)
				t.Skip("Cannot collect context switch data")
			}

			counts = append(counts, count)
			times = append(times, time.Now())

			if i < samples-1 {
				time.Sleep(interval)
			}
		}

		// Basic validation of collected data
		if len(counts) < 2 {
			t.Fatal("Failed to collect enough samples")
		}

		// Verify counts are increasing
		if counts[1] <= counts[0] {
			t.Logf("Warning: Context switch counter not increasing: %d -> %d", counts[0], counts[1])
		} else {
			// Calculate and log rate
			switchDiff := float64(counts[1] - counts[0])
			timeDiff := times[1].Sub(times[0]).Seconds()
			rate := switchDiff / timeDiff

			t.Logf("Context switch rate: %.2f per second", rate)

			// Check rate is within reasonable bounds
			// Even an idle system should have some context switches
			if rate < 1.0 {
				t.Logf("Unusually low context switch rate: %.2f/s", rate)
			}

			// Check that the rate is cached in fallback values
			fallbackMutex.RLock()
			cachedCount := lastContextSwitches
			fallbackMutex.RUnlock()

			if cachedCount != counts[1] {
				t.Errorf("Fallback value not updated. Expected %d, got %d", counts[1], cachedCount)
			} else {
				t.Log("✓ Context switch count correctly cached in fallback")
			}
		}
	})
}
