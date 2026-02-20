package XServer

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Fallback values for system metrics when collection fails
var (
	// Mutex for thread-safe access to fallback values
	fallbackMutex sync.RWMutex

	// Last known good values for metrics
	lastLoadAverages    = map[string]float64{"1m": 0, "5m": 0, "15m": 0}
	lastCPUWaitPercent  = map[string]float64{"iowait": 0, "steal": 0, "idle": 0}
	lastContextSwitches uint64
	lastProcessCounts   *ProcessCounts
	lastUptime          float64
	lastBootTime        int64

	// Error counters to track persistent issues
	loadAverageErrors   int
	cpuWaitErrors       int
	contextSwitchErrors int
	processCountErrors  int
	uptimeErrors        int

	// Maximum error count before logging at ERROR level
	maxErrorsBeforeEscalation = 3

	// Default timeout for system metric collection operations
	defaultMetricTimeout = 2 * time.Second
)

// WithTimeout runs a function with a timeout and returns its result or an error if the timeout is exceeded
func withTimeout(timeout time.Duration, operation func() (interface{}, error)) (interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resultCh := make(chan struct {
		result interface{}
		err    error
	}, 1)

	go func() {
		result, err := operation()
		select {
		case <-ctx.Done():
			// Don't send on closed/cancelled context
			return
		default:
			resultCh <- struct {
				result interface{}
				err    error
			}{result, err}
		}
	}()

	select {
	case <-ctx.Done():
		err := ctx.Err()
		if err == context.DeadlineExceeded {
			return nil, fmt.Errorf("operation timed out after %v: deadline exceeded", timeout)
		}
		return nil, fmt.Errorf("operation cancelled: %v", err)
	case res := <-resultCh:
		return res.result, res.err
	}
}

// collectLoadAverages reads the system load averages from /proc/loadavg
// Returns load averages for 1m, 5m, and 15m intervals and any error encountered
func collectLoadAverages() (float64, float64, float64, error) {
	// Run collection with timeout
	result, err := withTimeout(defaultMetricTimeout, func() (interface{}, error) {
		content, err := os.ReadFile("/proc/loadavg")
		if err != nil {
			return nil, fmt.Errorf("failed to read /proc/loadavg: %w", err)
		}

		fields := strings.Fields(string(content))
		if len(fields) < 3 {
			return nil, fmt.Errorf("invalid format in /proc/loadavg: %s", string(content))
		}

		load1, err := strconv.ParseFloat(fields[0], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse 1m load average: %w", err)
		}

		load5, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse 5m load average: %w", err)
		}

		load15, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse 15m load average: %w", err)
		}

		// Return values as a slice
		return []float64{load1, load5, load15}, nil
	})

	// Handle errors with fallback
	if err != nil {
		fallbackMutex.RLock()
		load1 := lastLoadAverages["1m"]
		load5 := lastLoadAverages["5m"]
		load15 := lastLoadAverages["15m"]
		fallbackMutex.RUnlock()

		// Track errors for escalation
		loadAverageErrors++
		if loadAverageErrors >= maxErrorsBeforeEscalation {
			log.Error().Err(err).
				Int("error_count", loadAverageErrors).
				Msg("Persistent failure collecting load averages, using last known values")
		} else {
			log.Warn().Err(err).
				Msg("Temporary failure collecting load averages, using last known values")
		}

		return load1, load5, load15, err
	}

	// Reset error counter on success
	loadAverageErrors = 0

	// Type assertion
	values, ok := result.([]float64)
	if !ok || len(values) < 3 {
		return 0, 0, 0, fmt.Errorf("unexpected result type from load average collection")
	}

	load1, load5, load15 := values[0], values[1], values[2]

	// Update fallback values
	fallbackMutex.Lock()
	lastLoadAverages["1m"] = load1
	lastLoadAverages["5m"] = load5
	lastLoadAverages["15m"] = load15
	fallbackMutex.Unlock()

	log.Debug().
		Float64("load1", load1).
		Float64("load5", load5).
		Float64("load15", load15).
		Msg("Collected server load averages")

	return load1, load5, load15, nil
}

// collectCPUWaitTimes reads CPU statistics from /proc/stat
// Returns I/O wait percentage, CPU steal percentage, and idle percentage
func collectCPUWaitTimes() (float64, float64, float64, error) {
	// Run collection with timeout
	result, err := withTimeout(defaultMetricTimeout, func() (interface{}, error) {
		file, err := os.Open("/proc/stat")
		if err != nil {
			return nil, fmt.Errorf("failed to open /proc/stat: %w", err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "cpu ") {
				fields := strings.Fields(line)
				if len(fields) < 8 {
					return nil, fmt.Errorf("invalid format in /proc/stat: %s", line)
				}

				// CPU times are in USER_HZ (usually 1/100 of a second)
				// fields: user nice system idle iowait irq softirq steal guest guest_nice
				user, _ := strconv.ParseFloat(fields[1], 64)
				nice, _ := strconv.ParseFloat(fields[2], 64)
				system, _ := strconv.ParseFloat(fields[3], 64)
				idle, _ := strconv.ParseFloat(fields[4], 64)
				iowait, _ := strconv.ParseFloat(fields[5], 64)
				irq, _ := strconv.ParseFloat(fields[6], 64)
				softirq, _ := strconv.ParseFloat(fields[7], 64)
				steal, _ := strconv.ParseFloat(fields[8], 64)

				total := user + nice + system + idle + iowait + irq + softirq + steal
				if total == 0 {
					return nil, fmt.Errorf("total CPU time is zero")
				}

				iowaitPercent := (iowait / total) * 100
				stealPercent := (steal / total) * 100
				idlePercent := (idle / total) * 100

				// Return values as a slice
				return []float64{iowaitPercent, stealPercent, idlePercent}, nil
			}
		}

		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("error reading /proc/stat: %w", err)
		}

		return nil, fmt.Errorf("CPU information not found in /proc/stat")
	})

	// Handle errors with fallback
	if err != nil {
		fallbackMutex.RLock()
		iowait := lastCPUWaitPercent["iowait"]
		steal := lastCPUWaitPercent["steal"]
		idle := lastCPUWaitPercent["idle"]
		fallbackMutex.RUnlock()

		// Track errors for escalation
		cpuWaitErrors++
		if cpuWaitErrors >= maxErrorsBeforeEscalation {
			log.Error().Err(err).
				Int("error_count", cpuWaitErrors).
				Msg("Persistent failure collecting CPU wait times, using last known values")
		} else {
			log.Warn().Err(err).
				Msg("Temporary failure collecting CPU wait times, using last known values")
		}

		return iowait, steal, idle, err
	}

	// Reset error counter on success
	cpuWaitErrors = 0

	// Type assertion
	values, ok := result.([]float64)
	if !ok || len(values) < 3 {
		return 0, 0, 0, fmt.Errorf("unexpected result type from CPU wait time collection")
	}

	iowaitPercent, stealPercent, idlePercent := values[0], values[1], values[2]

	// Update fallback values
	fallbackMutex.Lock()
	lastCPUWaitPercent["iowait"] = iowaitPercent
	lastCPUWaitPercent["steal"] = stealPercent
	lastCPUWaitPercent["idle"] = idlePercent
	fallbackMutex.Unlock()

	log.Debug().
		Float64("iowait_percent", iowaitPercent).
		Float64("steal_percent", stealPercent).
		Float64("idle_percent", idlePercent).
		Msg("Collected CPU wait percentages")

	return iowaitPercent, stealPercent, idlePercent, nil
}

// collectContextSwitches reads the total number of context switches from /proc/stat
func collectContextSwitches() (uint64, error) {
	// We need to calculate delta of context switches since last collection
	var previousCtxt uint64
	fallbackMutex.RLock()
	previousCtxt = lastContextSwitches
	fallbackMutex.RUnlock()

	// Run collection with timeout
	result, err := withTimeout(defaultMetricTimeout, func() (interface{}, error) {
		file, err := os.Open("/proc/stat")
		if err != nil {
			return uint64(0), fmt.Errorf("failed to open /proc/stat: %w", err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "ctxt ") {
				fields := strings.Fields(line)
				if len(fields) < 2 {
					return uint64(0), fmt.Errorf("invalid format in /proc/stat: %s", line)
				}

				ctxt, err := strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return uint64(0), fmt.Errorf("failed to parse context switches count: %w", err)
				}

				return ctxt, nil
			}
		}

		if err := scanner.Err(); err != nil {
			return uint64(0), fmt.Errorf("error reading /proc/stat: %w", err)
		}

		return uint64(0), fmt.Errorf("context switches information not found in /proc/stat")
	})

	// Handle errors
	if err != nil {
		// Track errors for escalation
		contextSwitchErrors++
		if contextSwitchErrors >= maxErrorsBeforeEscalation {
			log.Error().Err(err).
				Int("error_count", contextSwitchErrors).
				Msg("Persistent failure collecting context switches")
		} else {
			log.Warn().Err(err).
				Msg("Temporary failure collecting context switches")
		}

		// Return 0 delta on error
		return 0, err
	}

	// Reset error counter on success
	contextSwitchErrors = 0

	// Type assertion
	currentCtxt, ok := result.(uint64)
	if !ok {
		return 0, fmt.Errorf("unexpected result type from context switches collection")
	}

	// Calculate delta (handle counter reset/overflow)
	var delta uint64
	if currentCtxt >= previousCtxt {
		delta = currentCtxt - previousCtxt
	} else {
		delta = currentCtxt
		log.Warn().
			Uint64("previous", previousCtxt).
			Uint64("current", currentCtxt).
			Msg("Context switch counter appears to have reset")
	}

	// Update last seen value
	fallbackMutex.Lock()
	lastContextSwitches = currentCtxt
	fallbackMutex.Unlock()

	log.Debug().
		Uint64("context_switches_total", currentCtxt).
		Uint64("context_switches_delta", delta).
		Msg("Collected server context switches count")

	// Return the delta value for the counter
	return delta, nil
}

// ProcessCounts holds the counts of processes in different states
type ProcessCounts struct {
	Running  int
	Sleeping int
	Zombie   int
	Stopped  int
	Total    int
	Threads  int
}

// collectProcessCounts counts processes in different states by examining /proc directory
func collectProcessCounts() (*ProcessCounts, error) {
	// Run collection with timeout
	result, err := withTimeout(defaultMetricTimeout, func() (interface{}, error) {
		procDir, err := os.Open("/proc")
		if err != nil {
			return nil, fmt.Errorf("failed to open /proc: %w", err)
		}
		defer procDir.Close()

		entries, err := procDir.Readdir(-1)
		if err != nil {
			return nil, fmt.Errorf("failed to read /proc directory: %w", err)
		}

		counts := &ProcessCounts{}
		counts.Total = 0
		counts.Threads = 0

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// Check if the directory name is a number (PID)
			_, err := strconv.Atoi(entry.Name())
			if err != nil {
				continue
			}

			// Read process state
			statPath := fmt.Sprintf("/proc/%s/stat", entry.Name())
			statContent, err := os.ReadFile(statPath)
			if err != nil {
				// Process might have terminated
				continue
			}

			fields := strings.Fields(string(statContent))
			if len(fields) < 3 {
				continue
			}

			// State is the third field
			state := fields[2]
			counts.Total++

			switch state {
			case "R":
				counts.Running++
			case "S", "D":
				counts.Sleeping++
			case "Z":
				counts.Zombie++
			case "T", "t":
				counts.Stopped++
			}

			// Count threads
			statusPath := fmt.Sprintf("/proc/%s/status", entry.Name())
			statusContent, err := os.ReadFile(statusPath)
			if err != nil {
				continue
			}

			statusLines := strings.Split(string(statusContent), "\n")
			for _, line := range statusLines {
				if strings.HasPrefix(line, "Threads:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						threadsCount, err := strconv.Atoi(fields[1])
						if err == nil {
							counts.Threads += threadsCount
						}
					}
					break
				}
			}
		}

		return counts, nil
	})

	// Handle errors with fallback
	if err != nil {
		fallbackMutex.RLock()
		fallbackCounts := lastProcessCounts
		fallbackMutex.RUnlock()

		// Track errors for escalation
		processCountErrors++
		if processCountErrors >= maxErrorsBeforeEscalation {
			log.Error().Err(err).
				Int("error_count", processCountErrors).
				Msg("Persistent failure collecting process counts, using last known values")
		} else {
			log.Warn().Err(err).
				Msg("Temporary failure collecting process counts, using last known values")
		}

		// Return fallback values or empty counts if no fallback available
		if fallbackCounts == nil {
			return &ProcessCounts{}, err
		}
		return fallbackCounts, err
	}

	// Reset error counter on success
	processCountErrors = 0

	// Type assertion
	counts, ok := result.(*ProcessCounts)
	if !ok {
		return &ProcessCounts{}, fmt.Errorf("unexpected result type from process count collection")
	}

	// Update fallback values
	fallbackMutex.Lock()
	lastProcessCounts = counts
	fallbackMutex.Unlock()

	log.Debug().
		Int("processes_total", counts.Total).
		Int("processes_running", counts.Running).
		Int("processes_sleeping", counts.Sleeping).
		Int("processes_zombie", counts.Zombie).
		Int("processes_stopped", counts.Stopped).
		Int("threads_total", counts.Threads).
		Msg("Collected server processes and threads counts")

	return counts, nil
}

// collectSystemUptime reads system uptime and boot time from /proc/uptime and calculates boot time
func collectSystemUptime() (float64, int64, error) {
	// Run collection with timeout
	result, err := withTimeout(defaultMetricTimeout, func() (interface{}, error) {
		content, err := os.ReadFile("/proc/uptime")
		if err != nil {
			return nil, fmt.Errorf("failed to read /proc/uptime: %w", err)
		}

		fields := strings.Fields(string(content))
		if len(fields) < 1 {
			return nil, fmt.Errorf("invalid format in /proc/uptime: %s", string(content))
		}

		uptime, err := strconv.ParseFloat(fields[0], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse uptime: %w", err)
		}

		// Calculate boot time based on current time and uptime
		now := time.Now().Unix()
		bootTime := now - int64(uptime)

		// Return as array of values
		return []interface{}{uptime, bootTime}, nil
	})

	// Handle errors with fallback
	if err != nil {
		fallbackMutex.RLock()
		uptime := lastUptime
		bootTime := lastBootTime
		fallbackMutex.RUnlock()

		// Track errors for escalation
		uptimeErrors++
		if uptimeErrors >= maxErrorsBeforeEscalation {
			log.Error().Err(err).
				Int("error_count", uptimeErrors).
				Msg("Persistent failure collecting system uptime, using last known values")
		} else {
			log.Warn().Err(err).
				Msg("Temporary failure collecting system uptime, using last known values")
		}

		return uptime, bootTime, err
	}

	// Reset error counter on success
	uptimeErrors = 0

	// Type assertion
	values, ok := result.([]interface{})
	if !ok || len(values) < 2 {
		return 0, 0, fmt.Errorf("unexpected result type from uptime collection")
	}

	uptime, ok1 := values[0].(float64)
	bootTime, ok2 := values[1].(int64)
	if !ok1 || !ok2 {
		return 0, 0, fmt.Errorf("unexpected value types in uptime collection result")
	}

	// Update fallback values
	fallbackMutex.Lock()
	lastUptime = uptime
	lastBootTime = bootTime
	fallbackMutex.Unlock()

	log.Debug().
		Float64("server_uptime_seconds", uptime).
		Int64("server_boot_time", bootTime).
		Msg("Collected server uptime information")

	return uptime, bootTime, nil
}
