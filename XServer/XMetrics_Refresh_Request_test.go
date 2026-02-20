package XServer

import (
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMetricsCounterRegistration(t *testing.T) {
	if refreshRequestsTotal == nil {
		t.Error("refreshRequestsTotal counter not initialized")
	}
	if refreshRequestsByTable == nil {
		t.Error("refreshRequestsByTable counter not initialized")
	}
	if refreshRequestsByAction == nil {
		t.Error("refreshRequestsByAction counter not initialized")
	}
	if refreshRequestsCreatedTotal == nil {
		t.Error("refreshRequestsCreatedTotal counter not initialized")
	}
	if refreshRequestErrors == nil {
		t.Error("refreshRequestErrors counter not initialized")
	}
}

func TestRecordRefreshRequestIncrementsCounters(t *testing.T) {
	metricsEnabled = true
	refreshMetricsEnabled = true
	vm_host = "host1"

	mc := &MetricsCollector{}

	resetAllCounters()

	mc.RecordRefreshRequest("typeA", "table1", "CREATE")

	checkCounterValue(t, refreshRequestsTotal, 1, "typeA", "CREATE", "table1", "host1")
	checkCounterValue(t, refreshRequestsByTable, 1, "table1", "typeA", "CREATE", "host1")
	checkCounterValue(t, refreshRequestsByAction, 1, "CREATE", "table1", "host1")
	checkCounterValue(t, refreshRequestsCreatedTotal, 1, "typeA", "table1", "host1")
}

func TestMetricsLabelsAppliedCorrectly(t *testing.T) {
	metricsEnabled = true
	refreshMetricsEnabled = true
	vm_host = "vm-test"

	mc := &MetricsCollector{}

	resetAllCounters()

	mc.RecordRefreshRequest("reqType", "testTable", "UPDATE")

	counter := refreshRequestsTotal.WithLabelValues("reqType", "UPDATE", "testTable", "vm-test")
	val := testutil.ToFloat64(counter)
	if val != 1 {
		t.Errorf("Expected 1 increment, got %v", val)
	}
}

func TestMetricsDisabledDoesNotIncrement(t *testing.T) {
	metricsEnabled = false
	refreshMetricsEnabled = false
	vm_host = "hostX"

	mc := &MetricsCollector{}

	resetAllCounters()

	mc.RecordRefreshRequest("typeX", "tableX", "DELETE")

	val := testutil.CollectAndCount(refreshRequestsTotal)
	if val != 0 {
		t.Errorf("Expected 0 metrics when disabled, got %v", val)
	}
}

func TestRecordRefreshRequestErrorIncrementsErrorCounter(t *testing.T) {
	metricsEnabled = true
	refreshMetricsEnabled = true
	vm_host = "errorHost"

	mc := &MetricsCollector{}

	resetAllCounters()

	mc.RecordRefreshRequestError("reqErrType", "errorTable", "DELETE", "DB_Error")

	checkCounterValue(t, refreshRequestErrors, 1, "reqErrType", "DELETE", "errorTable", "DB_Error", "errorHost")
}

func TestConcurrentRefreshRequestMetricsCollection(t *testing.T) {
	metricsEnabled = true
	refreshMetricsEnabled = true
	vm_host = "concurrentHost"

	mc := &MetricsCollector{}

	resetAllCounters()

	var wg sync.WaitGroup
	n := 100

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mc.RecordRefreshRequest("concurType", "concurTable", "CREATE")
		}()
	}

	wg.Wait()

	checkCounterValue(t, refreshRequestsTotal, float64(n), "concurType", "CREATE", "concurTable", "concurrentHost")
}

func TestMetricsSeparationByRequestTypeAndAction(t *testing.T) {
	metricsEnabled = true
	refreshMetricsEnabled = true
	vm_host = "sepHost"

	mc := &MetricsCollector{}

	resetAllCounters()

	mc.RecordRefreshRequest("type1", "tableA", "CREATE")
	mc.RecordRefreshRequest("type1", "tableA", "UPDATE")
	mc.RecordRefreshRequest("type2", "tableA", "CREATE")

	checkCounterValue(t, refreshRequestsTotal, 1, "type1", "CREATE", "tableA", "sepHost")
	checkCounterValue(t, refreshRequestsTotal, 1, "type1", "UPDATE", "tableA", "sepHost")
	checkCounterValue(t, refreshRequestsTotal, 1, "type2", "CREATE", "tableA", "sepHost")
}

func resetAllCounters() {
	refreshRequestsTotal.Reset()
	refreshRequestsByTable.Reset()
	refreshRequestsByAction.Reset()
	refreshRequestsCreatedTotal.Reset()
	refreshRequestErrors.Reset()
}

func checkCounterValue(t *testing.T, counter *prometheus.CounterVec, expected float64, labels ...string) {
	t.Helper()
	c := counter.WithLabelValues(labels...)
	val := testutil.ToFloat64(c)
	if val != expected {
		t.Errorf("Counter %v with labels %v expected %v but got %v", c.Desc(), labels, expected, val)
	}
}
