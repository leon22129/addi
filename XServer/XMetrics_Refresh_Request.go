package XServer

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	refreshRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_refresh_requests_total",
			Help: "Total number of refresh requests",
		},
		[]string{"request_type", "action", "table_name", "vm_host_name"},
	)

	refreshRequestsByTable = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_refresh_requests_by_table_total",
			Help: "Total number of refresh requests by table",
		},
		[]string{"table_name", "request_type", "action", "vm_host_name"},
	)

	refreshRequestsByAction = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_refresh_requests_by_action_total",
			Help: "Total number of refresh requests by action",
		},
		[]string{"action", "table_name", "vm_host_name"},
	)

	refreshRequestsCreatedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_refresh_requests_created_total",
			Help: "Total number of refresh requests by action",
		},
		[]string{"request_type", "table_name", "vm_host_name"},
	)

	refreshRequestErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "addi_refresh_request_errors_total",
			Help: "Total number of refresh request errors",
		},
		[]string{"request_type", "action", "table_name", "error_type", "vm_host_name"},
	)
)

func (mc *MetricsCollector) RecordRefreshRequest(requestType, tableName, action string) {
	if !metricsEnabled || !refreshMetricsEnabled {
		return
	}

	refreshRequestsTotal.WithLabelValues(requestType, action, tableName, vm_host).Inc()
	refreshRequestsByTable.WithLabelValues(tableName, requestType, action, vm_host).Inc()
	refreshRequestsByAction.WithLabelValues(action, tableName, vm_host).Inc()
	refreshRequestsCreatedTotal.WithLabelValues(requestType, tableName, vm_host).Inc()
}

func (mc *MetricsCollector) RecordRefreshRequestError(requestType, tableName, action, errorType string) {
	if !metricsEnabled || !refreshMetricsEnabled {
		return
	}

	refreshRequestErrors.WithLabelValues(requestType, action, tableName, errorType, vm_host).Inc()
}
