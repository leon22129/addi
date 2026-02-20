package TTS

import (
	shared "Translator/XSERVICE/SHARED"

	"github.com/rs/zerolog/log"
)

// ServiceMetrics defines a minimal interface for metrics tracking
type ServiceMetrics interface {
	StartServicePerformanceTimer(serviceType, vendor, operation, clientID, subClientID, languageCode, model string) interface{}
	RecordServicePerformance(timer interface{})

	RecordTTSRequest(subClientID, vendor, dialect, gender string, success bool, duration float64)
	RecordAudioProcessed(subClientID string, durationSeconds float64)
}

// XTTS is the interface all TTS implementations must satisfy
type XTTS interface {
	Init() error
	ListVoices(code string) error
	SpeakLanguage(text string, lang string, model string) ([]byte, error)
	Speak(text string) ([]byte, error)
	Close()

	ProjectID() string
	ProjectID_Set(id string)

	Target() string
	Target_Set(id string)

	Model() string
	Model_Set(id string)

	Enabled() bool
	Enabled_Set(val bool)

	// Metrics injection
	SetMetricsCollector(mc ServiceMetrics)
	SetClientInfo(clientID, subClientID string)

	SetOnError(routine func(error, int, string, string))
}

// XTTSBase provides common fields and methods for TTS engines
type XTTSBase struct {
	projectID string
	target    string
	model     string
	enabled   bool
	closing   bool

	// Fields for metrics
	metricsCollector ServiceMetrics
	clientID         string
	subClientID      string

	vendorName string
	onError    func(error, int, string, string)
}

func (x *XTTSBase) ProjectID() string {
	return x.projectID
}

func (x *XTTSBase) Target() string {
	return x.target
}

func (x *XTTSBase) Model() string {
	return x.model
}

func (x *XTTSBase) Enabled() bool {
	return x.enabled
}

func (x *XTTSBase) ProjectID_Set(val string) {
	x.projectID = val
}

func (x *XTTSBase) Target_Set(val string) {
	x.target = val
}

func (x *XTTSBase) Model_Set(val string) {
	x.model = val
}

func (x *XTTSBase) Enabled_Set(val bool) {
	x.enabled = val
}

func (x *XTTSBase) SetOnError(routine func(error, int, string, string)) {
	x.onError = routine
}

// RecordTTSMetrics is a base functuion to record TTS metrics if the collector supports it
// This function is useful for tracking TTS usage and performance metrics.
// It uses the GetMetricsContext function to retrieve the collector and clientID
// If the collector implements the RecordTTSCharacters and RecordTTSAudioSeconds methods,
// it will record the number of characters in the text and the audio duration in seconds.
// The audio duration is calculated as the length of the audio content divided by the sample rate.
// Parameters:
// - vendor: The TTS vendor (e.g., "Google", "Azure").
// - lang: The language code (e.g., "en-US").
// - model: The TTS model used (e.g., "standard", "neural").
// - text: The text that was converted to speech.
// - audioContentLen: The length of the audio content in bytes.
// - sampleRate: The sample rate of the audio content in Hz.
// Returns: None. It records metrics directly to the collector.
func (x *XTTSBase) RecordTTSMetrics(vendor, lang, model, text string, audioContentLen int, sampleRate float64) {
	if collector, clientID := GetMetricsContext(); collector != nil && clientID != "" {
		if mc, ok := collector.(interface {
			RecordTTSCharacters(vendor, clientID, languageCode, model string, text string)
			RecordTTSAudioSeconds(vendor, clientID, languageCode, model string, audioSeconds float64)
		}); ok {
			mc.RecordTTSCharacters(vendor, clientID, lang, model, text)
			audioSeconds := float64(audioContentLen) / sampleRate
			mc.RecordTTSAudioSeconds(vendor, clientID, lang, model, audioSeconds)
		}
	}
}

type XTTS_Sample struct {
	XTTSBase
}

func (x *XTTS_Sample) Init() error {
	return nil
}

func (x *XTTS_Sample) Speak(msg string) ([]byte, error) {
	return nil, nil
}

func (x *XTTS_Sample) SpeakLanguage(text string, lang string, model string) ([]byte, error) {
	return nil, nil
}

func (x *XTTS_Sample) Close() {

}

func (x *XTTS_Sample) ListVoices(code string) error {
	return nil
}

func test() {
	var TI XTTS
	TI = &XTTS_Google{}
	TI.Speak("")
	TI.SpeakLanguage("", "", "")
}

// Metrics integration methods
func (x *XTTSBase) SetMetricsCollector(mc ServiceMetrics) {
	x.metricsCollector = mc
}

func (x *XTTSBase) SetClientInfo(clientID, subClientID string) {
	x.clientID = clientID
	x.subClientID = subClientID
}

// StartPerformanceTimer starts a timer for performance metrics
func (x *XTTSBase) StartPerformanceTimer(vendor, operation, dialect, model string) interface{} {
	// Don't impact primary functionality if metrics are unavailable
	if x.metricsCollector == nil {
		return nil
	}

	clientID := x.clientID
	if clientID == "" {
		clientID = "unknown"
	}

	subClientID := x.subClientID
	if subClientID == "" {
		subClientID = "unknown"
	}

	// Try to collect metrics, but don't let failures impact service
	var timer interface{}
	defer func() {
		if r := recover(); r != nil {
			log.Warn().Interface("recover", r).Msg("Failed to start TTS performance timer")
		}
	}()

	timer = x.metricsCollector.StartServicePerformanceTimer(
		shared.SERVICE_TYPE_TTS,
		vendor,
		operation,
		clientID,
		subClientID,
		dialect, // This is the language_code in the metrics
		model,
	)

	return timer
}

// RecordMetrics records metrics for a TTS operation
func (x *XTTSBase) RecordMetrics(timer interface{}, vendor, dialect string, gender string, audioDuration float64, success bool) {
	// Don't impact primary functionality if metrics are unavailable
	if x.metricsCollector == nil {
		return
	}

	subClientID := x.subClientID
	if subClientID == "" {
		subClientID = "unknown"
	}

	// Try to record metrics, but don't let failures impact service
	defer func() {
		if r := recover(); r != nil {
			log.Warn().Interface("recover", r).Msg("Failed to record TTS metrics")
		}
	}()

	if success {
		// Only record successful TTS operations
		if subClientID != "" {
			x.metricsCollector.RecordTTSRequest(subClientID, vendor, dialect, gender, true, audioDuration)
			x.metricsCollector.RecordAudioProcessed(subClientID, audioDuration)
		}
	} else {
		// Record failed TTS operations
		if subClientID != "" {
			x.metricsCollector.RecordTTSRequest(subClientID, vendor, dialect, gender, false, audioDuration)
		}
	}

	// Record the performance timer if available
	if timer != nil {
		x.metricsCollector.RecordServicePerformance(timer)
	}
}
