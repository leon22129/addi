package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	messageProcessingLogsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_message_processing_logs_total",
			Help: "Total count of message processing logs created",
		},
		[]string{"message_type", "processing_status", "vm_host_name"},
	)

	messageProcessingDurationSecondsHistogram = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "addi_message_processing_duration_seconds",
			Help:    "Histogram of message processing durations in seconds",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"message_type", "vm_host_name"},
	)

	messageProcessingRetriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_message_processing_retries_total",
			Help: "Total number of retry attempts for message processing",
		},
		[]string{"message_type", "system_name", "vm_host_name"},
	)

	messageProcessingErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_message_processing_errors_total",
			Help: "Total count of message processing failures grouped by error code",
		},
		[]string{"message_type", "error_code", "vm_host_name"},
	)
)

func (mc *MetricsCollector) RecordMessageProcessingLogsTotal(messageType CONFIG.MessageType, processing_status CONFIG.ProcessingStatus) {
	messageProcessingLogsTotal.WithLabelValues(
		string(messageType),
		string(processing_status),
		vm_host,
	).Inc()
}

func (mc *MetricsCollector) RecordMessageProcessingDurationSecondsHistogram(messageType CONFIG.MessageType, durationMs int) {
	messageProcessingDurationSecondsHistogram.WithLabelValues(
		string(messageType),
		vm_host,
	).Observe(float64(durationMs) / 1000)
}

func (mc *MetricsCollector) RecordMessageProcessingRetriesTotal(messageType CONFIG.MessageType, systemName string) {
	messageProcessingRetriesTotal.WithLabelValues(
		string(messageType),
		systemName,
		vm_host,
	).Inc()
}

func (mc *MetricsCollector) RecordMessageProcessingErrorsTotal(messageType CONFIG.MessageType, errorCode string) {
	messageProcessingErrorsTotal.WithLabelValues(
		string(messageType),
		errorCode,
		vm_host,
	).Inc()
}

func (mc *MetricsCollector) RecordProcessingLogMetrics(log *CONFIG.MessageProcessingLog) {
	if !metricsEnabled || !messageProcessingLogMetricsEnabled {
		return
	}

	mc.RecordMessageProcessingLogsTotal(log.MessageType, log.ProcessingStatus)

	if log.ProcessingDurationMs != nil {
		mc.RecordMessageProcessingDurationSecondsHistogram(log.MessageType, *log.ProcessingDurationMs)
	}

	if log.ProcessingStatus == CONFIG.ProcessingStatusRetrying {
		mc.RecordMessageProcessingRetriesTotal(log.MessageType, log.SystemName)
	}

	if log.ProcessingStatus == CONFIG.ProcessingStatusFailed && log.ErrorCode != nil {
		mc.RecordMessageProcessingErrorsTotal(log.MessageType, *log.ErrorCode)
	}
}
