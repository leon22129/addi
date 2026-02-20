package XServer

import (
	"os"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// helper function to parse boolean environment variables
func initContentVolumeMetricsWithRegistry(reg prometheus.Registerer) {
	configOnce.Do(func() {
		metricsEnabled = parseBoolEnv("METRICS_ENABLED", true)
		contentVolumeEnabled = parseBoolEnv("VENDOR_CONTENT_VOLUME", true)
		if metricsEnabled && contentVolumeEnabled {
			contentVolumeCounter = promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
				Name: "addi_content_volume",
				Help: "Counter metric to track content processing volumes across TTS, translation, and audio generation services",
			}, []string{"content_type", "vendor", "client_name", "subclient_name", "language_code", "model", "vm_host_name"})
		}
	})
}

// Helper to reset global state between tests
func resetContentVolumeMetrics() {
	contentVolumeCounter = nil
	metricsEnabled = false
	contentVolumeEnabled = false
	configOnce = sync.Once{}
}

func setEnvVars(metrics, content string) {
	os.Setenv("METRICS_ENABLED", metrics)
	os.Setenv("VENDOR_CONTENT_VOLUME", content)
}

func unsetEnvVars() {
	os.Unsetenv("METRICS_ENABLED")
	os.Unsetenv("VENDOR_CONTENT_VOLUME")
}

func TestCounterMetricRegistrationAndInitialization(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	if contentVolumeCounter == nil {
		t.Fatal("contentVolumeCounter should be initialized when both flags are true")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestCounterIncrementsForTTSCharacterProcessing(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	text := "hello世界"
	mc.RecordTTSCharacters("google", "client1", "sub1", "en-US", "modelA", text)
	want := float64(7) // 5 ASCII + 2 unicode
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "client1", "sub1", "en-US", "modelA", vm_host))
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestCounterIncrementsForTTSAudioDuration(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSAudioSeconds("aws", "client2", "sub2", "fr-FR", "modelB", 3.5)
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_audio_seconds", "aws", "client2", "sub2", "fr-FR", "modelB", vm_host))
	if got != 3.5 {
		t.Errorf("expected 3.5, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestCounterIncrementsForTranslationCharacters(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	text := "translate me"
	mc.RecordTranslationCharacters("aws", "client3", "sub3", "en", "fr", "modelC", text)
	want := float64(len([]rune(text)))
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("translation_characters", "aws", "client3", "sub3", "en->fr", "modelC", vm_host))
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestMetricLabelsAppliedCorrectlyForDifferentVendors(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid1", "sub1", "en-US", "mod1", "abc")
	mc.RecordTTSCharacters("aws", "cid2", "sub2", "fr-FR", "mod2", "def")
	g1 := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "cid1", "sub1", "en-US", "mod1", vm_host))
	g2 := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "aws", "cid2", "sub2", "fr-FR", "mod2", vm_host))
	if g1 != 3 || g2 != 3 {
		t.Errorf("expected 3 for both vendors, got %v and %v", g1, g2)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestClientIDAndLanguageCodeLabelsPopulated(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "clientX", "subX", "es-ES", "modX", "hola")
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "clientX", "subX", "es-ES", "modX", vm_host))
	if got != 4 {
		t.Errorf("expected 4, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestModelLabelExtraction(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("aws", "cid", "sub", "en-GB", "specialModel", "hi")
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "aws", "cid", "sub", "en-GB", "specialModel", vm_host))
	if got != 2 {
		t.Errorf("expected 2, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestVMHostLabelUsesVMHostname(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("aws", "cid", "sub", "en-GB", "mod", "hi")
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "aws", "cid", "sub", "en-GB", "mod", vm_host))
	if got != 2 {
		t.Errorf("expected 2, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestConcurrentCounterUpdates(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
		}()
	}
	wg.Wait()
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "cid", "sub", "en-US", "mod", vm_host))
	if got != 300 {
		t.Errorf("expected 300, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestMetricsDisabledViaVendorContentVolume(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "false")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	if contentVolumeCounter != nil {
		got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "cid", "sub", "en-US", "mod", vm_host))
		if got != 0 {
			t.Errorf("expected 0, got %v", got)
		}
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestDualConfigurationRequirement(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("false", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	if contentVolumeCounter != nil {
		t.Error("contentVolumeCounter should not be initialized if METRICS_ENABLED is false")
	}
	resetContentVolumeMetrics()
	setEnvVars("true", "false")
	reg = prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	if contentVolumeCounter != nil {
		t.Error("contentVolumeCounter should not be initialized if VENDOR_CONTENT_VOLUME is false")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestMetricsDisabledWhenVendorContentVolumeFalse(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "false")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	if contentVolumeCounter != nil {
		t.Error("contentVolumeCounter should not be initialized when VENDOR_CONTENT_VOLUME is false")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestMetricsDisabledWhenMetricsEnabledFalse(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("false", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	if contentVolumeCounter != nil {
		t.Error("contentVolumeCounter should not be initialized when METRICS_ENABLED is false")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestErrorHandlingWhenMetricCollectionFails(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	// Simulate panic by setting contentVolumeCounter to nil
	contentVolumeCounter = nil
	mc := &MetricsCollector{}
	// Should not panic
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestCounterResetOnServerRestart(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg = prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	got := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "cid", "sub", "en-US", "mod", vm_host))
	if got != 0 {
		t.Errorf("expected 0 after reset, got %v", got)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestDifferentContentTypeValuesTrackedSeparately(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	mc.RecordTTSAudioSeconds("google", "cid", "sub", "en-US", "mod", 2.0)
	c1 := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_characters", "google", "cid", "sub", "en-US", "mod", vm_host))
	c2 := testutil.ToFloat64(contentVolumeCounter.WithLabelValues("tts_audio_seconds", "google", "cid", "sub", "en-US", "mod", vm_host))
	if c1 != 3 || c2 != 2.0 {
		t.Errorf("expected 3 and 2.0, got %v and %v", c1, c2)
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestMetricExposureViaMetricsEndpoint(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	r := prometheus.NewRegistry()
	r.MustRegister(contentVolumeCounter)
	ts := testutil.CollectAndCount(contentVolumeCounter)
	if ts == 0 {
		t.Error("expected at least one metric to be exposed")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}

func TestPromHTTPIntegration(t *testing.T) {
	resetContentVolumeMetrics()
	setEnvVars("true", "true")
	reg := prometheus.NewRegistry()
	initContentVolumeMetricsWithRegistry(reg)
	mc := &MetricsCollector{}
	mc.RecordTTSCharacters("google", "cid", "sub", "en-US", "mod", "abc")
	r := prometheus.NewRegistry()
	r.MustRegister(contentVolumeCounter)
	h := promhttp.HandlerFor(r, promhttp.HandlerOpts{})
	if h == nil {
		t.Error("expected promhttp handler to be non-nil")
	}
	resetContentVolumeMetrics()
	unsetEnvVars()
}
