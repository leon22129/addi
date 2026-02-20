package XServer

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
)

// CPU metrics tracking for delta calculations
var (
	cpuPrevTotal uint64
	cpuPrevIdle  uint64
	cpuFirstRun  = true
	cpuMutex     sync.Mutex
)

// Variables for server metrics collection lifecycle management
var (
	serverMetricsCollectionCancel context.CancelFunc
	serverMetricsCollectionMutex  sync.Mutex
)

// Timeout for metrics collection operations
const collectionTimeout = 5 * time.Second

// collectCPUMetrics collects CPU usage percentage from the system
// Uses /proc/stat on Linux systems to calculate CPU usage since last collection
// Returns CPU usage percentage (0-100 range)
func (mc *MetricsCollector) collectCPUMetrics() (float64, error) {
	// Lock to ensure thread safety when updating shared variables
	cpuMutex.Lock()
	defer cpuMutex.Unlock()

	// Read /proc/stat file
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, fmt.Errorf("error reading /proc/stat: %w", err)
	}

	// Parse the first line which contains overall CPU stats
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return 0, fmt.Errorf("no data in /proc/stat")
	}

	fields := strings.Fields(lines[0])
	if len(fields) < 8 || fields[0] != "cpu" {
		return 0, fmt.Errorf("unexpected format in /proc/stat: %s", lines[0])
	}

	var total uint64
	var idle uint64

	// Parse CPU time fields
	for i := 1; i < len(fields); i++ {
		val, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("error parsing CPU time value: %w", err)
		}
		total += val
		// Idle time is the 5th field (index 4, zero-indexed)
		if i == 4 {
			idle = val
		}
	}

	// If this is the first run, store values and return 0
	if cpuFirstRun {
		cpuPrevTotal = total
		cpuPrevIdle = idle
		cpuFirstRun = false
		return 0, nil
	}

	// Calculate deltas
	totalDelta := total - cpuPrevTotal
	idleDelta := idle - cpuPrevIdle

	// Update previous values for next call
	cpuPrevTotal = total
	cpuPrevIdle = idle

	// Calculate CPU usage percentage
	if totalDelta == 0 {
		return 0, nil // Avoid division by zero
	}

	cpuUsage := 100.0 * (1.0 - float64(idleDelta)/float64(totalDelta))

	// Ensure value is in range 0-100
	if cpuUsage < 0 {
		cpuUsage = 0
	} else if cpuUsage > 100 {
		cpuUsage = 100
	}

	return cpuUsage, nil
}

// collectMemoryMetrics collects system memory usage statistics
// Uses /proc/meminfo on Linux systems to gather memory usage information
// Returns a MemoryMetrics struct with total, used memory in bytes, and usage percentage
func (mc *MetricsCollector) collectMemoryMetrics() (*MemoryMetrics, error) {
	// Read /proc/meminfo file
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, fmt.Errorf("error reading /proc/meminfo: %w", err)
	}

	// Parse memory information
	lines := strings.Split(string(data), "\n")
	if len(lines) < 3 {
		return nil, fmt.Errorf("unexpected format in /proc/meminfo")
	}

	// Initialize values
	var totalMemBytes, freeMemBytes, availableMemBytes, buffers, cached uint64

	// Parse the required lines
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				totalMemBytes, err = strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("error parsing MemTotal: %w", err)
				}
				// Convert from KB to bytes
				totalMemBytes *= 1024
			}
		} else if strings.HasPrefix(line, "MemFree:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				freeMemBytes, err = strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("error parsing MemFree: %w", err)
				}
				// Convert from KB to bytes
				freeMemBytes *= 1024
			}
		} else if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				availableMemBytes, err = strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("error parsing MemAvailable: %w", err)
				}
				// Convert from KB to bytes
				availableMemBytes *= 1024
			}
		} else if strings.HasPrefix(line, "Buffers:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				buffers, err = strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("error parsing Buffers: %w", err)
				}
				// Convert from KB to bytes
				buffers *= 1024
			}
		} else if strings.HasPrefix(line, "Cached:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 && !strings.HasPrefix(line, "Cached Swap:") {
				cached, err = strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("error parsing Cached: %w", err)
				}
				// Convert from KB to bytes
				cached *= 1024
			}
		}
	}

	// Check if required fields were found
	if totalMemBytes == 0 {
		return nil, fmt.Errorf("could not determine total memory")
	}

	// Calculate used memory (prefer MemAvailable if present, otherwise calculate from free+buffers+cached)
	var usedMemBytes uint64
	if availableMemBytes > 0 {
		usedMemBytes = totalMemBytes - availableMemBytes
	} else {
		usedMemBytes = totalMemBytes - freeMemBytes - buffers - cached
	}

	// Ensure usedMemBytes is not larger than totalMemBytes (avoid negative values)
	if usedMemBytes > totalMemBytes {
		usedMemBytes = totalMemBytes
	}

	// Calculate usage percentage
	usagePercent := float64(usedMemBytes) / float64(totalMemBytes) * 100.0

	return &MemoryMetrics{
		TotalBytes:   totalMemBytes,
		UsedBytes:    usedMemBytes,
		UsagePercent: usagePercent,
	}, nil
}

// isRealFilesystem determines if a filesystem should be monitored for metrics
// This excludes pseudo filesystems and includes only real storage devices
func isRealFilesystem(device string, fsType string) bool {
	// Check device path prefixes
	if strings.HasPrefix(device, "/dev") ||
		strings.HasPrefix(device, "/dev/mapper") ||
		strings.HasPrefix(device, "UUID=") ||
		strings.HasPrefix(device, "LABEL=") {
		return true
	}

	// Check filesystem type
	switch fsType {
	case "ext4", "xfs", "btrfs", "zfs":
		return true
	}

	return false
}

// collectSingleFilesystemMetrics collects metrics for a single filesystem
// Returns nil if collection fails
func (mc *MetricsCollector) collectSingleFilesystemMetrics(mountPoint string, fsType string) *DiskMetrics {
	var stat syscall.Statfs_t

	// Use a defer/recover to handle potential failures for specific mount points
	var diskMetric *DiskMetrics
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Warn().
					Str("mount_point", mountPoint).
					Interface("panic", r).
					Msg("Error getting disk statistics")
			}
		}()

		err := syscall.Statfs(mountPoint, &stat)
		if err != nil {
			log.Warn().
				Err(err).
				Str("mount_point", mountPoint).
				Msg("Error getting disk statistics")
			return
		}

		// Calculate disk space information
		totalBytes := uint64(stat.Blocks) * uint64(stat.Bsize)
		freeBytes := uint64(stat.Bavail) * uint64(stat.Bsize)
		usedBytes := totalBytes - freeBytes

		// Calculate usage percentage
		var usagePercent float64
		if totalBytes > 0 {
			usagePercent = float64(usedBytes) / float64(totalBytes) * 100.0
		}

		// Create the metric
		diskMetric = &DiskMetrics{
			MountPoint:   mountPoint,
			Filesystem:   fsType,
			TotalBytes:   totalBytes,
			UsedBytes:    usedBytes,
			UsagePercent: usagePercent,
		}
	}()

	return diskMetric
}

// collectDiskMetrics collects disk space usage statistics for all mounted filesystems
// Uses syscall.Statfs and /proc/mounts on Linux systems
// Returns a slice of DiskMetrics structs with mount point, filesystem type, and usage information
func (mc *MetricsCollector) collectDiskMetrics() ([]DiskMetrics, error) {
	// Read mounted filesystems from /proc/mounts
	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("error reading /proc/mounts: %w", err)
	}

	// Pre-allocate slice with a reasonable capacity to reduce reallocations
	// Most systems have fewer than 10 mounted filesystems we care about
	results := make([]DiskMetrics, 0, 10)

	// Parse mount points
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]

		// Skip pseudo filesystems
		if isRealFilesystem(device, fsType) {
			// Collect disk metrics for this filesystem
			diskMetric := mc.collectSingleFilesystemMetrics(mountPoint, fsType)
			if diskMetric != nil {
				results = append(results, *diskMetric)
			}
		}
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no valid disk metrics collected")
	}

	return results, nil
}

// updateServerMetrics collects and updates all server performance metrics
// This function collects CPU, memory, and disk metrics and updates the corresponding Prometheus metrics
// Uses metricsMutex for thread-safe operations and implements error handling with panic protection
func (mc *MetricsCollector) updateServerMetrics() {
	if !serverBasicMetricsEnabled {
		return
	}

	startTime := time.Now()

	// Use defer/recover pattern to ensure we never crash the metrics collection
	defer func() {
		if r := recover(); r != nil {
			log.Error().
				Interface("panic", r).
				Msg("Panic recovered in server metrics collection")
		}

		// Log total collection time
		elapsedMs := time.Since(startTime).Milliseconds()
		log.Debug().
			Int64("total_elapsed_ms", elapsedMs).
			Msg("Server metrics collection completed")
	}()

	// Monitor CPU metrics collection
	var cpuUsage float64
	monitorCollectionPerformance("cpu", func() error {
		var err error
		cpuUsage, err = mc.collectCPUMetrics()
		if err != nil {
			return err
		}

		// Use metricsMutex to protect Prometheus metrics updates
		metricsMutex.Lock()
		serverCPUUsagePercent.WithLabelValues(vm_host).Set(cpuUsage)
		metricsMutex.Unlock()
		return nil
	})

	// Monitor memory metrics collection
	var memMetrics *MemoryMetrics
	monitorCollectionPerformance("memory", func() error {
		var err error
		memMetrics, err = mc.collectMemoryMetrics()
		if err != nil {
			return err
		}

		// Use metricsMutex to protect Prometheus metrics updates
		metricsMutex.Lock()
		serverMemoryUsedBytes.WithLabelValues(vm_host).Set(float64(memMetrics.UsedBytes))
		serverMemoryTotalBytes.WithLabelValues(vm_host).Set(float64(memMetrics.TotalBytes))
		serverMemoryUsagePercent.WithLabelValues(vm_host).Set(memMetrics.UsagePercent)
		metricsMutex.Unlock()
		return nil
	})

	// Monitor disk metrics collection
	var diskMetrics []DiskMetrics
	monitorCollectionPerformance("disk", func() error {
		var err error
		diskMetrics, err = mc.collectDiskMetrics()
		if err != nil {
			return err
		}

		// Use metricsMutex to protect Prometheus metrics updates
		metricsMutex.Lock()
		for _, disk := range diskMetrics {
			serverDiskUsedBytes.WithLabelValues(vm_host, disk.MountPoint, disk.Filesystem).Set(float64(disk.UsedBytes))
			serverDiskTotalBytes.WithLabelValues(vm_host, disk.MountPoint, disk.Filesystem).Set(float64(disk.TotalBytes))
			serverDiskUsagePercent.WithLabelValues(vm_host, disk.MountPoint, disk.Filesystem).Set(disk.UsagePercent)
		}
		metricsMutex.Unlock()

		log.Debug().
			Int("filesystem_count", len(diskMetrics)).
			Msg("Updated disk metrics")
		return nil
	})
}

// monitorCollectionPerformance wraps a metrics collection function with performance monitoring
// and implements timeout protection using collectionTimeout
// Returns the elapsed time and any error from the collection function
func monitorCollectionPerformance(name string, collectionFunc func() error) time.Duration {
	startTime := time.Now()

	// Create a channel for the result
	done := make(chan error, 1)

	// Run the collection function in a goroutine with panic protection
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("panic in metrics collection: %v", r)
			}
		}()
		done <- collectionFunc()
	}()

	// Wait for completion or timeout
	var err error
	select {
	case result := <-done:
		err = result
	case <-time.After(collectionTimeout):
		err = fmt.Errorf("operation timed out after %v", collectionTimeout)
		log.Warn().
			Str("collector", name).
			Dur("timeout", collectionTimeout).
			Msg("Metrics collection timed out")
	}

	// Calculate elapsed time
	elapsed := time.Since(startTime)

	// Log performance information with consistent structure
	logEvent := log.Debug()
	if err != nil {
		logEvent = log.Warn().Err(err)
	}

	logEvent.
		Str("collector", name).
		Dur("elapsed_ms", elapsed).
		Msg(fmt.Sprintf("Metrics collection %s",
			map[bool]string{true: "failed", false: "completed"}[err != nil]))

	return elapsed
}

// startServerMetricsCollection starts a background goroutine that periodically updates server metrics
// This follows the pattern in the implementation plan for 5-minute interval collection
func (mc *MetricsCollector) startServerMetricsCollection(ctx context.Context) {
	if !serverBasicMetricsEnabled {
		log.Debug().Msg("Server basic metrics disabled, not starting collection")
		return
	}

	// Ensure we don't start multiple collection goroutines
	serverMetricsCollectionMutex.Lock()
	defer serverMetricsCollectionMutex.Unlock()

	// Cancel any existing collection routine before starting a new one
	if serverMetricsCollectionCancel != nil {
		serverMetricsCollectionCancel()
		serverMetricsCollectionCancel = nil
	}

	log.Info().Msg("Starting server performance metrics collection")

	// Create a cancelable context derived from the parent context
	collectionCtx, cancel := context.WithCancel(ctx)
	serverMetricsCollectionCancel = cancel

	// Update metrics immediately for the first time with error handling
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error().
					Interface("panic", r).
					Msg("Panic recovered in initial server metrics collection")
			}
		}()
		mc.updateServerMetrics()
	}()

	// Start a goroutine to periodically update metrics
	go func() {
		// Update metrics every 5 minutes as specified in the implementation plan
		ticker := time.NewTicker(5 * time.Minute)
		defer func() {
			ticker.Stop()
			log.Info().Msg("Server metrics collection stopped")
		}()

		consecutiveFailures := 0
		maxConsecutiveFailures := 3 // After this many failures, log at error level

		for {
			select {
			case <-ticker.C:
				// Use a closure to handle panics and track failures
				func() {
					defer func() {
						if r := recover(); r != nil {
							consecutiveFailures++
							if consecutiveFailures > maxConsecutiveFailures {
								log.Error().
									Interface("panic", r).
									Int("consecutive_failures", consecutiveFailures).
									Msg("Multiple failures in server metrics collection")
							} else {
								log.Warn().
									Interface("panic", r).
									Int("consecutive_failures", consecutiveFailures).
									Msg("Panic recovered in server metrics collection")
							}
						} else {
							// Reset failure counter on success
							consecutiveFailures = 0
						}
					}()

					// Collect and update metrics
					mc.updateServerMetrics()
				}()
			case <-collectionCtx.Done():
				log.Info().Msg("Stopping server metrics collection due to context cancellation")
				return
			}
		}
	}()
}

// stopServerMetricsCollection stops the metrics collection goroutine
// This is called during server shutdown to ensure clean termination
func (mc *MetricsCollector) stopServerMetricsCollection() {
	serverMetricsCollectionMutex.Lock()
	defer serverMetricsCollectionMutex.Unlock()

	if serverMetricsCollectionCancel != nil {
		log.Info().Msg("Stopping server metrics collection")
		serverMetricsCollectionCancel()
		serverMetricsCollectionCancel = nil
	}
}
