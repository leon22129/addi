package ASR

import (
	shared "Translator/XSERVICE/SHARED"
	"bytes"

	"github.com/rs/zerolog/log"
)

type ServiceMetrics interface {
	// Generic performance metrics
	StartServicePerformanceTimer(serviceType, vendor, operation, clientID, subClientID, languageCode, model string) interface{}
	RecordServicePerformance(timer interface{})
}

type XASR interface {
	Init() error
	ProcessBuffer()
	ProcessResults()
	Close()

	Write_Audio([]byte)
	SetOntext(routine func(string, float32))

	LanguageCode() string
	AlternateCode() string
	LanguageCode_Set(string, string)

	Model() string
	Model_Set(string)

	Silence()

	// Metrics injection
	SetMetricsCollector(mc ServiceMetrics)
	SetClientInfo(clientID, subClientID string)

	SetOnError(routine func(error, int, string, string))
}

type XASRBase struct {
	audio         bytes.Buffer
	languageCode  string
	alternateCode string
	model         string
	closing       bool

	metricsCollector   ServiceMetrics
	clientID           string
	subClientID        string
	ProcessBufferPerf  interface{}
	ProcessResultsPerf interface{}

	onText  func(string, float32)
	onError func(error, int, string, string)
}

func (x *XASRBase) LanguageCode() string {
	return x.languageCode
}

func (x *XASRBase) AlternateCode() string {
	return x.alternateCode
}

func (x *XASRBase) LanguageCode_Set(code string, alternate string) {
	x.languageCode = code
	x.alternateCode = alternate
}

func (x *XASRBase) Model() string {
	return x.model
}

func (x *XASRBase) Model_Set(code string) {
	x.model = code
}

func (x *XASRBase) Write_Audio(data []byte) {
	x.audio.Write(data)
}

func (x *XASRBase) SetOntext(routine func(string, float32)) {
	x.onText = routine
}

func (x *XASRBase) SetOnError(routine func(error, int, string, string)) {
	x.onError = routine
}

func (x *XASRBase) SetMetricsCollector(mc ServiceMetrics) {
	x.metricsCollector = mc
	log.Info().Msg("ASR metrics collector set")
}

func (x *XASRBase) SetClientInfo(clientID, subClientID string) {
	x.clientID = clientID
	x.subClientID = subClientID
	log.Info().Str("client_id", clientID).Str("subclient_id", subClientID).Msg("ASR client info set")
}

// StartPerformanceTimer starts a timer for performance metrics
func (x *XASRBase) StartPerformanceTimer(vendor, operation, languageCode, model string) interface{} {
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
			log.Warn().Interface("recover", r).Msg("Failed to start performance timer")
		}
	}()

	timer = x.metricsCollector.StartServicePerformanceTimer(
		shared.SERVICE_TYPE_ASR,
		vendor,
		operation,
		clientID,
		subClientID,
		languageCode,
		model,
	)

	return timer
}

// RecordMetrics records metrics for a asr operation
func (x *XASRBase) RecordMetrics(timer interface{}) {
	// Don't impact primary functionality if metrics are unavailable
	if x.metricsCollector == nil {
		return
	}

	// Try to record metrics, but don't let failures impact service
	defer func() {
		if r := recover(); r != nil {
			log.Warn().Interface("recover", r).Msg("Failed to record metrics")
		}
	}()

	// Record the performance timer if available
	if timer != nil {
		x.metricsCollector.RecordServicePerformance(timer)
	}
}
