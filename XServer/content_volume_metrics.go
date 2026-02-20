package XServer

import (
	"os"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

var (
	// Content Volume metric
	contentVolumeCounter *prometheus.CounterVec

	// Configuration flags
	contentVolumeEnabled bool
	configOnce           sync.Once
)

// initContentVolumeMetrics initializes the content volume counter metric
// and reads configuration from environment variables.
// The metric is only created if both metricsEnabled and contentVolumeEnabled are true.
// It also logs the initialization details.
// The metric is labeled with content_type, vendor, client_id, language_code, model, and vm_host.

func initContentVolumeMetrics() {
	configOnce.Do(func() {
		// Parse environment variables
		metricsEnabled = parseBoolEnv("METRICS_ENABLED", true)
		contentVolumeEnabled = parseBoolEnv("VENDOR_CONTENT_VOLUME", true)

		log.Info().
			Bool("metricsEnabled", metricsEnabled).
			Bool("contentVolumeEnabled", contentVolumeEnabled).
			Str("vm_host_name", vm_host).
			Msg("Content volume metrics configuration initialized")

		// Only create the metric if both flags are true
		if metricsEnabled && contentVolumeEnabled {
			contentVolumeCounter = promauto.NewCounterVec(prometheus.CounterOpts{
				Name: "addi_content_volume",
				Help: "Counter metric to track content processing volumes across TTS, translation, and audio generation services",
			}, []string{"content_type", "vendor", "client_name", "subclient_name", "language_code", "model", "vm_host_name"})

			log.Info().Msg("Content volume counter metric registered")
		}
	})
}

// parseBoolEnv parses boolean environment variable with default value
// If the environment variable is not set or invalid, it returns the default value.
// It logs a warning if the variable is invalid.
// parameters:
// - key: The name of the environment variable to parse.
// - defaultValue: The default value to return if the environment variable is not set or invalid.
// returns:
// - bool: The parsed boolean value or the default value if parsing fails.
func parseBoolEnv(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		log.Warn().
			Err(err).
			Str("key", key).
			Bool("default", defaultValue).
			Msg("Invalid boolean environment variable, using default")
		return defaultValue
	}
	return parsed
}

// RecordTTSCharacters records TTS character processing with panic recovery
// This function counts the number of characters in the provided text and updates the content volume metric.
// It labels the metric with content_type as "tts_characters" and includes vendor, clientID, languageCode, model, and vm_host.
// parameters:
// - vendor: The vendor of the TTS service (e.g., "google", "aws").
// - clientID: The client ID associated with the TTS request.
// - languageCode: The language code of the TTS request (e.g., "en-US").
// - model: The TTS model used for the request.
// - text: The text for which TTS characters are being recorded.
// It recovers from any panic that occurs during the recording process and logs the error.
func (mc *MetricsCollector) RecordTTSCharacters(vendor, clientName, subclientName, languageCode, model string, text string) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in RecordTTSCharacters")
		}
	}()

	if !isContentVolumeMetricsEnabled() {
		return
	}

	characterCount := utf8.RuneCountInString(text)

	contentVolumeCounter.WithLabelValues(
		"tts_characters",
		vendor,
		clientName,
		subclientName,
		languageCode,
		model,
		vm_host,
	).Add(float64(characterCount))

	log.Debug().
		Str("vendor", vendor).
		Str("clientName", clientName).
		Str("subclientName", subclientName).
		Str("languageCode", languageCode).
		Str("model", model).
		Int("characterCount", characterCount).
		Msg("Recorded TTS characters to content volume metric")
}

// RecordTTSAudioSeconds records TTS audio duration generated with panic recovery
// This function calculates the audio duration in seconds based on the size of the audio content
// and updates the content volume metric.
// It labels the metric with content_type as "tts_audio_seconds" and includes vendor, clientID, languageCode, model, and vm_host.
// parameters:
// - vendor: The vendor of the TTS service (e.g., "google", "aws").
// - clientID: The client ID associated with the TTS request.
// - languageCode: The language code of the TTS request (e.g., "en-US").
// - model: The TTS model used for the request.
// - audioSeconds: The duration of the generated audio in seconds.
// returns:
// - This function does not return a value, but it updates the content volume metric.
func (mc *MetricsCollector) RecordTTSAudioSeconds(vendor, clientName, subclientName, languageCode, model string, audioSeconds float64) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in RecordTTSAudioSeconds")
		}
	}()

	if !isContentVolumeMetricsEnabled() {
		return
	}

	contentVolumeCounter.WithLabelValues(
		"tts_audio_seconds",
		vendor,
		clientName,
		subclientName,
		languageCode,
		model,
		vm_host,
	).Add(audioSeconds)

	log.Debug().
		Str("vendor", vendor).
		Str("clientName", clientName).
		Str("subclientName", subclientName).
		Str("languageCode", languageCode).
		Str("model", model).
		Float64("audioSeconds", audioSeconds).
		Msg("Recorded TTS audio seconds to content volume metric")
}

// RecordTranslationCharacters records translation character processing with panic recovery
// This function counts the number of characters in the provided text and updates the content volume metric.
// It labels the metric with content_type as "translation_characters" and includes vendor, clientID, sourceLanguageCode, targetLanguageCode, model, and vm_host.
// parameters:
// - vendor: The vendor of the translation service (e.g., "google", "aws").
// - clientID: The client ID associated with the translation request.
// - sourceLanguageCode: The source language code of the translation request (e.g., "en").
// - targetLanguageCode: The target language code of the translation request (e.g., "fr").
// - model: The translation model used for the request.
// - text: The text for which translation characters are being recorded.
// returns:
// - This function does not return a value, but it updates the content volume metric.
func (mc *MetricsCollector) RecordTranslationCharacters(vendor, clientName, subclientName, sourceLanguageCode, targetLanguageCode, model string, text string) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in RecordTranslationCharacters")
		}
	}()

	if !isContentVolumeMetricsEnabled() {
		return
	}

	characterCount := utf8.RuneCountInString(text)
	languageCode := sourceLanguageCode + "->" + targetLanguageCode

	contentVolumeCounter.WithLabelValues(
		"translation_characters",
		vendor,
		clientName,
		subclientName,
		languageCode,
		model,
		vm_host,
	).Add(float64(characterCount))

	log.Debug().
		Str("vendor", vendor).
		Str("clientName", clientName).
		Str("subclientName", subclientName).
		Str("sourceLanguageCode", sourceLanguageCode).
		Str("targetLanguageCode", targetLanguageCode).
		Str("model", model).
		Int("characterCount", characterCount).
		Msg("Recorded translation characters to content volume metric")
}

// isContentVolumeMetricsEnabled checks if content volume metrics are enabled
// It checks the global flags metricsEnabled and contentVolumeEnabled to determine if the metrics should be recorded.
// returns:
// - bool: Returns true if both metricsEnabled and contentVolumeEnabled are true, indicating that content volume metrics should be recorded.
func isContentVolumeMetricsEnabled() bool {
	initContentVolumeMetrics() // Ensures initialization has occurred
	return metricsEnabled && contentVolumeEnabled
}

// CleanupContentVolumeMetrics performs cleanup during shutdown
// This function is called to clean up content volume metrics when the application is shutting down.
// It logs a message indicating that cleanup is occurring.
// returns:
// - This function does not return a value, but it serves as a placeholder for any cleanup logic that may be needed in the future.
func CleanupContentVolumeMetrics() {
	log.Info().Msg("Cleaning up content volume metrics")
}
