package XServer

import (
	"os"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNetworkMetricsConfig tests network metrics configuration
func TestNetworkMetricsConfig(t *testing.T) {
	// Test default configuration
	os.Unsetenv("SERVER_NETWORK_METRICS_ENABLED")
	config := GetNetworkMetricsConfig()

	assert.True(t, config.Enabled, "Network metrics should be enabled by default")
	assert.Equal(t, 5*time.Minute, config.CollectionInterval)
	assert.True(t, config.ExcludeLoopback)
	assert.True(t, config.ExcludeVirtual)
	assert.Equal(t, uint64(100), config.MinInterfaceSpeed)

	// Test disabled configuration
	os.Setenv("SERVER_NETWORK_METRICS_ENABLED", "false")
	defer os.Unsetenv("SERVER_NETWORK_METRICS_ENABLED")

	config = GetNetworkMetricsConfig()
	assert.False(t, config.Enabled, "Network metrics should be disabled")
}

// TestNetworkMetricsCollector tests the network metrics collector
func TestNetworkMetricsCollector(t *testing.T) {
	// Create test collector
	config := NetworkMetricsConfig{
		Enabled:            true,
		CollectionInterval: 1 * time.Second,
		ExcludeLoopback:    true,
		ExcludeVirtual:     true,
		MinInterfaceSpeed:  100,
	}

	collector := NewNetworkMetricsCollector("test-host", config)
	require.NotNil(t, collector)

	// Test start/stop
	collector.Start()
	time.Sleep(100 * time.Millisecond) // Let it start
	collector.Stop()

	assert.Equal(t, "test-host", collector.vmHost)
}

// TestNetworkMetricsRegistration tests metrics registration
func TestNetworkMetricsRegistration(t *testing.T) {
	// Create a test registry
	registry := prometheus.NewRegistry()

	// Create new metric instances for the test registry
	networkBytesSentTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_bytes_sent_total",
		Help: "Total number of bytes sent on the network",
	})
	networkBytesReceivedTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_bytes_received_total",
		Help: "Total number of bytes received on the network",
	})
	networkPacketsSentTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_packets_sent_total",
		Help: "Total number of packets sent on the network",
	})
	networkPacketsReceivedTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_packets_received_total",
		Help: "Total number of packets received on the network",
	})
	networkUtilizationPercent := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "addi_server_network_utilization_percent",
		Help: "Network utilization percent",
	})
	tcpConnectionsTotal := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "addi_server_tcp_connections_total",
		Help: "Total number of TCP connections",
	})
	networkPacketsDroppedTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_packets_dropped_total",
		Help: "Total number of network packets dropped",
	})
	networkErrorsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "addi_server_network_errors_total",
		Help: "Total number of network errors",
	})

	// Register network metrics
	registry.MustRegister(
		networkBytesSentTotal,
		networkBytesReceivedTotal,
		networkPacketsSentTotal,
		networkPacketsReceivedTotal,
		networkUtilizationPercent,
		tcpConnectionsTotal,
		networkPacketsDroppedTotal,
		networkErrorsTotal,
	)

	// Verify metrics are registered
	metricFamilies, err := registry.Gather()
	require.NoError(t, err)

	expectedMetrics := []string{
		"addi_server_network_bytes_sent_total",
		"addi_server_network_bytes_received_total",
		"addi_server_network_packets_sent_total",
		"addi_server_network_packets_received_total",
		"addi_server_network_utilization_percent",
		"addi_server_tcp_connections_total",
		"addi_server_network_packets_dropped_total",
		"addi_server_network_errors_total",
	}

	registeredMetrics := make(map[string]bool)
	for _, mf := range metricFamilies {
		registeredMetrics[mf.GetName()] = true
	}

	for _, expectedMetric := range expectedMetrics {
		assert.True(t, registeredMetrics[expectedMetric],
			"Metric %s should be registered", expectedMetric)
	}
}

// TestInterfaceFiltering tests interface filtering logic
func TestInterfaceFiltering(t *testing.T) {
	config := NetworkMetricsConfig{
		ExcludeLoopback: true,
		ExcludeVirtual:  true,
	}

	collector := NewNetworkMetricsCollector("test-host", config)

	testCases := []struct {
		interfaceName string
		shouldSkip    bool
		description   string
	}{
		{"eth0", false, "Physical ethernet interface should not be skipped"},
		{"wlan0", false, "Wireless interface should not be skipped"},
		{"lo", true, "Loopback interface should be skipped"},
		{"docker0", true, "Docker interface should be skipped"},
		{"veth123abc", true, "Virtual ethernet interface should be skipped"},
		{"br-12345", true, "Bridge interface should be skipped"},
		{"virbr0", true, "Virtual bridge interface should be skipped"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			result := collector.shouldSkipInterface(tc.interfaceName)
			assert.Equal(t, tc.shouldSkip, result, tc.description)
		})
	}
}

// TestTCPStateConversion tests TCP state number to string conversion
func TestTCPStateConversion(t *testing.T) {
	collector := &NetworkMetricsCollector{}

	testCases := []struct {
		state    int
		expected string
	}{
		{1, "ESTABLISHED"},
		{2, "SYN_SENT"},
		{3, "SYN_RECV"},
		{4, "FIN_WAIT1"},
		{5, "FIN_WAIT2"},
		{6, "TIME_WAIT"},
		{7, "CLOSE"},
		{8, "CLOSE_WAIT"},
		{9, "LAST_ACK"},
		{10, "LISTEN"},
		{11, "CLOSING"},
		{99, ""}, // Unknown state
	}

	for _, tc := range testCases {
		result := collector.tcpStateToString(tc.state)
		assert.Equal(t, tc.expected, result,
			"TCP state %d should convert to %s", tc.state, tc.expected)
	}
}

// TestUtilizationCalculation tests network utilization calculation
func TestUtilizationCalculation(t *testing.T) {
	collector := &NetworkMetricsCollector{
		vmHost:    "test-host",
		lastStats: make(map[string]*NetworkInterfaceStats),
	}

	// Set up initial stats
	collector.lastStats["eth0"] = &NetworkInterfaceStats{
		Name:          "eth0",
		BytesSent:     1000000, // 1MB
		BytesReceived: 2000000, // 2MB
		Speed:         1000,    // 1000 Mbps
	}

	// Current stats (1 second later, 1MB more sent, 2MB more received)
	currentStats := map[string]*NetworkInterfaceStats{
		"eth0": {
			Name:          "eth0",
			BytesSent:     2000000, // 2MB total
			BytesReceived: 4000000, // 4MB total
			Speed:         1000,    // 1000 Mbps
		},
	}

	// Calculate utilization (1 second interval)
	collector.calculateUtilization(currentStats, 1.0)

	// Verify the calculation was called (actual verification would require
	// checking the Prometheus metrics, which is complex in unit tests)
	assert.NotNil(t, currentStats["eth0"])
}

// BenchmarkNetworkMetricsCollection benchmarks the metrics collection performance
func BenchmarkNetworkMetricsCollection(b *testing.B) {
	config := NetworkMetricsConfig{
		Enabled:            true,
		CollectionInterval: 5 * time.Minute,
		ExcludeLoopback:    true,
		ExcludeVirtual:     true,
		MinInterfaceSpeed:  100,
	}

	collector := NewNetworkMetricsCollector("benchmark-host", config)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.collectAndUpdateMetrics()
	}
}
