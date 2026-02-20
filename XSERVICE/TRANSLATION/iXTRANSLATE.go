package TRANSLATION

import (
	shared "Translator/XSERVICE/SHARED"
	"strings"

	"github.com/rs/zerolog/log"
)

type ServiceMetrics interface {
	// Generic performance metrics
	StartServicePerformanceTimer(serviceType, vendor, operation, clientID, subClientID, languageCode, model string) interface{}
	RecordServicePerformance(timer interface{})

	// Translation-specific metrics
	RecordTranslationRequest(subClientID, vendor, sourceDialect, targetDialect string, success bool, size int)
	RecordCharactersTranslated(subClientID string, charCount float64)
}

type XTRANSLATE interface {
	ProjectID() string
	SourceL() string
	TargetL() string
	Enabled() bool

	ProjectID_Set(string)
	SourceL_Set(string)
	TargetL_Set(string)
	Enabled_Set(bool)

	Init() error
	Validate(lang string) error
	Translate(text string) (error, string)
	Close()

	// Metrics injection
	SetMetricsCollector(mc ServiceMetrics)
	SetClientInfo(clientID, subClientID string)

	SetOnError(routine func(error, int, string, string))
}

type XTRANSLATEBase struct {
	projectID string
	sourceL   string
	targetL   string
	enabled   bool
	closing   bool

	metricsCollector ServiceMetrics
	clientID         string
	subClientID      string

	onError    func(error, int, string, string)
	vendorName string
}

func (x *XTRANSLATEBase) ProjectID() string {
	return x.projectID
}

func (x *XTRANSLATEBase) SourceL() string {
	return x.sourceL
}

func (x *XTRANSLATEBase) TargetL() string {
	return x.targetL
}

func (x *XTRANSLATEBase) Enabled() bool {
	return x.enabled
}

func (x *XTRANSLATEBase) ProjectID_Set(projectId string) {
	x.projectID = projectId
}

func (x *XTRANSLATEBase) SourceL_Set(sourcel string) {
	x.sourceL = sourcel
}

func (x *XTRANSLATEBase) TargetL_Set(targetl string) {
	x.targetL = targetl
}

func (x *XTRANSLATEBase) Enabled_Set(enabled bool) {
	x.enabled = enabled
}

func (x *XTRANSLATEBase) SetOnError(routine func(error, int, string, string)) {
	x.onError = routine
}

// Metrics integration methods
func (x *XTRANSLATEBase) SetMetricsCollector(mc ServiceMetrics) {
	x.metricsCollector = mc
	log.Info().Msg("Translation metrics collector set")
}

func (x *XTRANSLATEBase) SetClientInfo(clientID, subClientID string) {
	x.clientID = clientID
	x.subClientID = subClientID
	log.Info().Str("client_id", clientID).Str("subclient_id", subClientID).Msg("Translation client info set")
}

// StartPerformanceTimer starts a timer for performance metrics
func (x *XTRANSLATEBase) StartPerformanceTimer(vendor, operation, languagePair, model string) interface{} {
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
			log.Warn().Interface("recover", r).Msg("Failed to start performance timer")
		}
	}()

	timer = x.metricsCollector.StartServicePerformanceTimer(
		shared.SERVICE_TYPE_TRANSLATION,
		vendor,
		operation,
		clientID,
		subClientID,
		languagePair, // This is the language_code in the metrics
		model,
	)

	return timer
}

// RecordMetrics records metrics for a translation operation
func (x *XTRANSLATEBase) RecordMetrics(timer interface{}, vendor, languagePair string, charCount int, success bool) {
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
			log.Warn().Interface("recover", r).Msg("Failed to record metrics")
		}
	}()

	// Parse the language pair into source and target dialects
	sourceDialect := x.sourceL
	targetDialect := x.targetL

	// If languagePair contains the actual formatted pair, split it
	if parts := strings.Split(languagePair, "-"); len(parts) == 2 {
		sourceDialect = parts[0]
		targetDialect = parts[1]
	}

	if success {
		// Only record successful translations for character counts
		if subClientID != "" {
			x.metricsCollector.RecordTranslationRequest(subClientID, vendor, sourceDialect, targetDialect, true, charCount)
			x.metricsCollector.RecordCharactersTranslated(subClientID, float64(charCount))
		}
	} else {
		// Record failed translations
		if subClientID != "" {
			x.metricsCollector.RecordTranslationRequest(subClientID, vendor, sourceDialect, targetDialect, false, charCount)
		}
	}

	// Record the performance timer if available
	if timer != nil {
		x.metricsCollector.RecordServicePerformance(timer)
	}
}
