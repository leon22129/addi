package XServer

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

const (
	// Network interface constants
	DefaultInterfaceSpeedMbps    = 1000
	MaxUtilizationPercent        = 100
	NetworkMetricsTimeoutSeconds = 5

	// File paths
	ProcNetDevPath  = "/proc/net/dev"
	ProcNetTCPPath  = "/proc/net/tcp"
	ProcNetTCP6Path = "/proc/net/tcp6"
	SysClassNetPath = "/sys/class/net"
)

var (
	// Network Performance Metrics
	// 1. Network I/O Bytes Sent Counters
	networkBytesSentTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_bytes_sent_total",
			Help: "Total bytes sent over network interfaces",
		},
		[]string{"vm_host_name", "interface"},
	)

	// 2. Network  I/O Bytes Received Counters
	networkBytesReceivedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_bytes_received_total",
			Help: "Total bytes received over network interfaces",
		},
		[]string{"vm_host_name", "interface"},
	)

	// 3. Network Packets Sent Counters
	networkPacketsSentTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_packets_sent_total",
			Help: "Total packets sent over network interfaces",
		},
		[]string{"vm_host_name", "interface"},
	)

	// 4. Network Packets Received Counters
	networkPacketsReceivedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_packets_received_total",
			Help: "Total packets received over network interfaces",
		},
		[]string{"vm_host_name", "interface"},
	)

	// 5. Network Utilization Gauges
	networkUtilizationPercent = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "addi_server_network_utilization_percent",
			Help: "Current network interface utilization percentage",
		},
		[]string{"vm_host_name", "interface", "direction"},
	)

	// 6. TCP Connection State Gauges
	tcpConnectionsTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "addi_server_tcp_connections_total",
			Help: "Current TCP connections by state",
		},
		[]string{"vm_host_name", "state"},
	)

	// 7. Network Packets Dropped Counters
	networkPacketsDroppedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_packets_dropped_total",
			Help: "Total network packets dropped",
		},
		[]string{"vm_host_name", "interface", "direction"},
	)

	// 8. Network Error Counters
	networkErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_server_network_errors_total",
			Help: "Total network errors by type",
		},
		[]string{"vm_host_name", "interface", "error_type"},
	)
)

// NetworkMetricsConfig holds configuration for network metrics collection
type NetworkMetricsConfig struct {
	Enabled            bool
	CollectionInterval time.Duration
	ExcludeLoopback    bool
	ExcludeVirtual     bool
	MinInterfaceSpeed  uint64 // Minimum interface speed to monitor (Mbps)
}

// NetworkInterfaceStats represents network interface statistics
type NetworkInterfaceStats struct {
	Name            string
	BytesSent       uint64
	BytesReceived   uint64
	PacketsSent     uint64
	PacketsReceived uint64
	ErrorsSent      uint64
	ErrorsReceived  uint64
	DropsSent       uint64
	DropsReceived   uint64
	Speed           uint64 // Interface speed in Mbps
	IsUp            bool
}

// NetworkMetricsCollector handles network metrics collection
type NetworkMetricsCollector struct {
	config         NetworkMetricsConfig
	vmHost         string
	mutex          sync.RWMutex
	lastStats      map[string]*NetworkInterfaceStats
	lastCollection time.Time
	stopChan       chan struct{}
	wg             sync.WaitGroup
}

// NewNetworkMetricsCollector creates a new network metrics collector
func NewNetworkMetricsCollector(vmHost string, config NetworkMetricsConfig) *NetworkMetricsCollector {
	return &NetworkMetricsCollector{
		config:    config,
		vmHost:    vmHost,
		lastStats: make(map[string]*NetworkInterfaceStats),
		stopChan:  make(chan struct{}),
	}
}

// Start begins the network metrics collection goroutine
func (nmc *NetworkMetricsCollector) Start() {
	if !nmc.config.Enabled {
		log.Info().Msg("Network metrics collection disabled")
		return
	}

	log.Info().
		Dur("interval", nmc.config.CollectionInterval).
		Msg("Starting network metrics collection")

	nmc.wg.Add(1)
	go nmc.collectMetrics()
}

// Stop gracefully stops the network metrics collection
func (nmc *NetworkMetricsCollector) Stop() {
	if !nmc.config.Enabled {
		return
	}

	log.Info().Msg("Stopping network metrics collection")
	close(nmc.stopChan)
	nmc.wg.Wait()
	log.Info().Msg("Network metrics collection stopped")
}

// collectMetrics runs the periodic collection of network metrics
func (nmc *NetworkMetricsCollector) collectMetrics() {
	defer nmc.wg.Done()

	ticker := time.NewTicker(nmc.config.CollectionInterval)
	defer ticker.Stop()

	// Initial collection
	nmc.collectAndUpdateMetrics()

	for {
		select {
		case <-nmc.stopChan:
			return
		case <-ticker.C:
			nmc.collectAndUpdateMetrics()
		}
	}
}

// collectAndUpdateMetrics performs the actual metrics collection and updates
func (nmc *NetworkMetricsCollector) collectAndUpdateMetrics() {
	defer func() {
		if r := recover(); r != nil {
			log.Error().
				Interface("panic", r).
				Msg("Panic in network metrics collection")
		}
	}()

	start := time.Now()

	// Collect network interface statistics
	if err := nmc.updateNetworkStats(); err != nil {
		log.Warn().Err(err).Msg("Failed to update network interface statistics")
	}

	// Collect TCP connection states
	if err := nmc.updateTCPConnectionStats(); err != nil {
		log.Warn().Err(err).Msg("Failed to update TCP connection statistics")
	}

	duration := time.Since(start)
	log.Debug().
		Dur("duration", duration).
		Msg("Network metrics collection completed")
}

// updateNetworkStats collects and updates network interface statistics
func (nmc *NetworkMetricsCollector) updateNetworkStats() error {
	nmc.mutex.Lock()
	defer nmc.mutex.Unlock()

	interfaces, err := nmc.getNetworkInterfaces()
	if err != nil {
		return fmt.Errorf("failed to get network interfaces: %w", err)
	}

	currentStats := make(map[string]*NetworkInterfaceStats)

	for _, iface := range interfaces {
		if nmc.shouldSkipInterface(iface.Name) {
			continue
		}

		stats, err := nmc.getInterfaceStats(iface.Name)
		if err != nil {
			log.Warn().
				Str("interface", iface.Name).
				Err(err).
				Msg("Failed to get interface statistics")
			continue
		}

		currentStats[iface.Name] = stats
		nmc.updateInterfaceMetrics(stats)
	}

	// Calculate utilization if we have previous stats
	if len(nmc.lastStats) > 0 && !nmc.lastCollection.IsZero() {
		timeDelta := time.Since(nmc.lastCollection).Seconds()
		nmc.calculateUtilization(currentStats, timeDelta)
	}

	nmc.lastStats = currentStats
	nmc.lastCollection = time.Now()

	return nil
}

// getNetworkInterfaces returns list of network interfaces
func (nmc *NetworkMetricsCollector) getNetworkInterfaces() ([]net.Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var activeInterfaces []net.Interface
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp != 0 {
			activeInterfaces = append(activeInterfaces, iface)
		}
	}

	return activeInterfaces, nil
}

// shouldSkipInterface determines if an interface should be skipped
func (nmc *NetworkMetricsCollector) shouldSkipInterface(name string) bool {
	if nmc.config.ExcludeLoopback && strings.HasPrefix(name, "lo") {
		return true
	}

	if nmc.config.ExcludeVirtual {
		// Skip common virtual interface patterns
		virtualPrefixes := []string{"docker", "veth", "br-", "virbr"}
		for _, prefix := range virtualPrefixes {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
	}

	return false
}

// getInterfaceStats reads interface statistics from ProcNetDevPath
func (nmc *NetworkMetricsCollector) getInterfaceStats(interfaceName string) (*NetworkInterfaceStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), NetworkMetricsTimeoutSeconds*2*time.Second)
	defer cancel()

	type result struct {
		stats *NetworkInterfaceStats
		err   error
	}

	resultChan := make(chan result, 1)

	go func() {
		file, err := os.Open(ProcNetDevPath)
		if err != nil {
			resultChan <- result{nil, fmt.Errorf("failed to open %s: %w", ProcNetDevPath, err)}
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)

		// Skip header lines
		scanner.Scan()
		scanner.Scan()

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.Contains(line, interfaceName+":") {
				continue
			}

			fields := strings.Fields(line)
			if len(fields) < 17 {
				continue
			}

			stats := &NetworkInterfaceStats{
				Name: strings.TrimSuffix(fields[0], ":"),
			}

			// Parse statistics (fields 1-16 contain the data)
			if stats.BytesReceived, err = strconv.ParseUint(fields[1], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse bytes received: %w", err)}
				return
			}
			if stats.PacketsReceived, err = strconv.ParseUint(fields[2], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse packets received: %w", err)}
				return
			}
			if stats.ErrorsReceived, err = strconv.ParseUint(fields[3], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse errors received: %w", err)}
				return
			}
			if stats.DropsReceived, err = strconv.ParseUint(fields[4], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse drops received: %w", err)}
				return
			}
			if stats.BytesSent, err = strconv.ParseUint(fields[9], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse bytes sent: %w", err)}
				return
			}
			if stats.PacketsSent, err = strconv.ParseUint(fields[10], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse packets sent: %w", err)}
				return
			}
			if stats.ErrorsSent, err = strconv.ParseUint(fields[11], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse errors sent: %w", err)}
				return
			}
			if stats.DropsSent, err = strconv.ParseUint(fields[12], 10, 64); err != nil {
				resultChan <- result{nil, fmt.Errorf("failed to parse drops sent: %w", err)}
				return
			}

			// Get interface speed (this is a simplified approach)
			stats.Speed = nmc.getInterfaceSpeed(interfaceName)
			stats.IsUp = true

			resultChan <- result{stats, nil}
			return
		}

		resultChan <- result{nil, fmt.Errorf("interface %s not found in %s", ProcNetDevPath, interfaceName)}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("timeout reading interface stats for %s", interfaceName)
	case res := <-resultChan:
		return res.stats, res.err
	}
}

// getInterfaceSpeed attempts to get interface speed from SysClassNetPath
func (nmc *NetworkMetricsCollector) getInterfaceSpeed(interfaceName string) uint64 {
	speedFile := fmt.Sprintf("%s/%s/speed", SysClassNetPath, interfaceName)
	data, err := os.ReadFile(speedFile)
	if err != nil {
		// Default to 1000 Mbps if we can't read speed
		return DefaultInterfaceSpeedMbps
	}

	speedStr := strings.TrimSpace(string(data))
	speed, err := strconv.ParseUint(speedStr, 10, 64)
	if err != nil {
		return DefaultInterfaceSpeedMbps
	}

	return speed
}

// updateInterfaceMetrics updates Prometheus metrics for an interface
func (nmc *NetworkMetricsCollector) updateInterfaceMetrics(stats *NetworkInterfaceStats) {
	labels := prometheus.Labels{
		"vm_host_name":   nmc.vmHost,
		"interface": stats.Name,
	}

	// Check if we have previous stats to calculate deltas
	if lastStats, exists := nmc.lastStats[stats.Name]; exists {
		// Calculate deltas for counter metrics
		bytesSentDelta := stats.BytesSent - lastStats.BytesSent
		bytesReceivedDelta := stats.BytesReceived - lastStats.BytesReceived
		packetsSentDelta := stats.PacketsSent - lastStats.PacketsSent
		packetsReceivedDelta := stats.PacketsReceived - lastStats.PacketsReceived

		// Add deltas to counters
		networkBytesSentTotal.With(labels).Add(float64(bytesSentDelta))
		networkBytesReceivedTotal.With(labels).Add(float64(bytesReceivedDelta))
		networkPacketsSentTotal.With(labels).Add(float64(packetsSentDelta))
		networkPacketsReceivedTotal.With(labels).Add(float64(packetsReceivedDelta))

		// Error and drop deltas
		errorsSentDelta := stats.ErrorsSent - lastStats.ErrorsSent
		errorsReceivedDelta := stats.ErrorsReceived - lastStats.ErrorsReceived
		dropsSentDelta := stats.DropsSent - lastStats.DropsSent
		dropsReceivedDelta := stats.DropsReceived - lastStats.DropsReceived

		// Update error counters
		errorLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": stats.Name,
		}
		errorLabels["error_type"] = "tx_errors"
		networkErrorsTotal.With(errorLabels).Add(float64(errorsSentDelta))

		errorLabels["error_type"] = "rx_errors"
		networkErrorsTotal.With(errorLabels).Add(float64(errorsReceivedDelta))

		// Update drop counters
		dropLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": stats.Name,
		}
		dropLabels["direction"] = "sent"
		networkPacketsDroppedTotal.With(dropLabels).Add(float64(dropsSentDelta))

		dropLabels["direction"] = "received"
		networkPacketsDroppedTotal.With(dropLabels).Add(float64(dropsReceivedDelta))
	} else {
		// First time collection - use absolute values as baseline
		networkBytesSentTotal.With(labels).Add(float64(stats.BytesSent))
		networkBytesReceivedTotal.With(labels).Add(float64(stats.BytesReceived))
		networkPacketsSentTotal.With(labels).Add(float64(stats.PacketsSent))
		networkPacketsReceivedTotal.With(labels).Add(float64(stats.PacketsReceived))

		// Initial error and drop values
		errorLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": stats.Name,
		}
		errorLabels["error_type"] = "tx_errors"
		networkErrorsTotal.With(errorLabels).Add(float64(stats.ErrorsSent))

		errorLabels["error_type"] = "rx_errors"
		networkErrorsTotal.With(errorLabels).Add(float64(stats.ErrorsReceived))

		dropLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": stats.Name,
		}
		dropLabels["direction"] = "sent"
		networkPacketsDroppedTotal.With(dropLabels).Add(float64(stats.DropsSent))

		dropLabels["direction"] = "received"
		networkPacketsDroppedTotal.With(dropLabels).Add(float64(stats.DropsReceived))
	}
}

// calculateUtilization calculates and updates network utilization metrics
func (nmc *NetworkMetricsCollector) calculateUtilization(currentStats map[string]*NetworkInterfaceStats, timeDelta float64) {
	for name, current := range currentStats {
		last, exists := nmc.lastStats[name]
		if !exists || timeDelta <= 0 {
			continue
		}

		// Calculate bytes per second
		bytesSentPerSec := float64(current.BytesSent-last.BytesSent) / timeDelta
		bytesReceivedPerSec := float64(current.BytesReceived-last.BytesReceived) / timeDelta

		// Convert to bits per second
		bitsSentPerSec := bytesSentPerSec * 8
		bitsReceivedPerSec := bytesReceivedPerSec * 8

		// Calculate utilization percentage
		interfaceSpeedBps := float64(current.Speed * 1000000) // Convert Mbps to bps

		var sentUtilization, receivedUtilization float64
		if interfaceSpeedBps > 0 {
			sentUtilization = (bitsSentPerSec / interfaceSpeedBps) * MaxUtilizationPercent
			receivedUtilization = (bitsReceivedPerSec / interfaceSpeedBps) * MaxUtilizationPercent
		}

		// Ensure utilization doesn't exceed MaxUtilizationPercent - 100%
		if sentUtilization > MaxUtilizationPercent {
			sentUtilization = MaxUtilizationPercent
		}
		if receivedUtilization > MaxUtilizationPercent {
			receivedUtilization = MaxUtilizationPercent
		}

		// Update utilization metrics
		sentLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": name,
			"direction": "sent",
		}
		receivedLabels := prometheus.Labels{
			"vm_host_name":   nmc.vmHost,
			"interface": name,
			"direction": "received",
		}

		networkUtilizationPercent.With(sentLabels).Set(sentUtilization)
		networkUtilizationPercent.With(receivedLabels).Set(receivedUtilization)
	}
}

// updateTCPConnectionStats collects and updates TCP connection state metrics
func (nmc *NetworkMetricsCollector) updateTCPConnectionStats() error {
	connectionStates := map[string]int{
		"ESTABLISHED": 0,
		"SYN_SENT":    0,
		"SYN_RECV":    0,
		"FIN_WAIT1":   0,
		"FIN_WAIT2":   0,
		"TIME_WAIT":   0,
		"CLOSE":       0,
		"CLOSE_WAIT":  0,
		"LAST_ACK":    0,
		"LISTEN":      0,
		"CLOSING":     0,
	}

	ctx, cancel := context.WithTimeout(context.Background(), NetworkMetricsTimeoutSeconds*2*time.Second)
	defer cancel()

	type result struct {
		states map[string]int
		err    error
	}

	readTCP := func(path string) (map[string]int, error) {
		states := make(map[string]int)
		for k := range connectionStates {
			states[k] = 0
		}

		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("failed to open %s: %w", path, err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		scanner.Scan() // Skip header

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			stateHex := fields[3]
			state, err := strconv.ParseInt(stateHex, 16, 32)
			if err != nil {
				continue
			}
			stateName := nmc.tcpStateToString(int(state))
			if stateName != "" {
				states[stateName]++
			}
		}
		return states, nil
	}

	resultChan := make(chan result, 2)

	go func() {
		states, err := readTCP(ProcNetTCPPath)
		resultChan <- result{states, err}
	}()

	var tcpStates map[string]int
	select {
	case <-ctx.Done():
		return fmt.Errorf("timeout reading %s", ProcNetTCPPath)
	case res := <-resultChan:
		if res.err != nil {
			return res.err
		}
		tcpStates = res.states
	}

	go func() {
		states, err := readTCP(ProcNetTCP6Path)
		resultChan <- result{states, err}
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("timeout reading %s", ProcNetTCP6Path)
	case res := <-resultChan:
		if res.err == nil && res.states != nil {
			for state, count := range res.states {
				tcpStates[state] += count
			}
		}
	}

	// Update metrics
	for state, count := range tcpStates {
		labels := prometheus.Labels{
			"vm_host_name": nmc.vmHost,
			"state":   state,
		}
		tcpConnectionsTotal.With(labels).Set(float64(count))
	}

	return nil
}

// tcpStateToString converts TCP state number to string
func (nmc *NetworkMetricsCollector) tcpStateToString(state int) string {
	switch state {
	case 1:
		return "ESTABLISHED"
	case 2:
		return "SYN_SENT"
	case 3:
		return "SYN_RECV"
	case 4:
		return "FIN_WAIT1"
	case 5:
		return "FIN_WAIT2"
	case 6:
		return "TIME_WAIT"
	case 7:
		return "CLOSE"
	case 8:
		return "CLOSE_WAIT"
	case 9:
		return "LAST_ACK"
	case 10:
		return "LISTEN"
	case 11:
		return "CLOSING"
	default:
		return ""
	}
}

// InitializeNetworkMetrics registers network metrics with Prometheus
func InitializeNetworkMetrics(s *TranslationServer) {
	// Get VM hostname
	s.vmHost = getVMHost()

	// Initialize and start network metrics collector
	networkConfig := GetNetworkMetricsConfig()
	if networkConfig.Enabled {
		s.networkMetricsCollector = NewNetworkMetricsCollector(s.vmHost, networkConfig)
		s.networkMetricsCollector.Start()
		log.Info().Msg("Network metrics collection started")
	} else {
		log.Info().Msg("Network metrics collection disabled")
	}
}

// GetNetworkMetricsConfig returns configuration for network metrics
func GetNetworkMetricsConfig() NetworkMetricsConfig {
	enabled := getEnvBool("SERVER_NETWORK_METRICS_ENABLED", true)

	return NetworkMetricsConfig{
		Enabled:            enabled,
		CollectionInterval: NetworkMetricsTimeoutSeconds * time.Minute,
		ExcludeLoopback:    true,
		ExcludeVirtual:     true,
		MinInterfaceSpeed:  100, // 100 Mbps minimum
	}
}

// getVMHost returns the VM hostname for metrics labeling
func getVMHost() string {
	if hostname := os.Getenv("VM_HOST"); hostname != "" {
		return hostname
	}

	if hostname := os.Getenv("HOSTNAME"); hostname != "" {
		return hostname
	}

	hostname, err := os.Hostname()
	if err != nil {
		log.Warn().Err(err).Msg("Failed to get hostname, using default")
		return "unknown"
	}

	return hostname
}
