package TRANSLATION

import (
	shared "Translator/XSERVICE/SHARED"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/modernmt/modernmt-go"
	"github.com/rs/zerolog/log"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

const RETRIES = 3

type MMTAPI interface {
	Translate(source string, target string, q string, options *modernmt.TranslateOptions) (modernmt.Translation, error)
	ListSupportedLanguages() ([]string, error)
}

type XTRANSLATE_ModernMT struct {
	XTRANSLATEBase

	client MMTAPI
	ctx    context.Context
}

func (x *XTRANSLATE_ModernMT) Init() error {
	x.client = modernmt.Create(x.ProjectID())

	x.enabled = true
	x.vendorName = shared.VENDOR_NAME_MODERNMT

	x.ctx = context.Background()

	log.Info().Msg("ModernMT Translation Initialized")
	return nil
}

func (x *XTRANSLATE_ModernMT) Validate(lang string) error {
	log.Info().Str("language", lang).Msg("Get Supported Languages")

	resp, err := x.client.ListSupportedLanguages()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get supported languages")
		return fmt.Errorf("GetSupportedLanguages: %w", err)
	}

	for _, cd := range resp {
		lang, err := language.Parse(cd)
		if err != nil {
			log.Error().Err(err).Msg("Failed to parse language")
			return fmt.Errorf("language.Parse: %w", err)
		}

		en := display.English.Languages()
		ename := en.Name(lang)

		fmt.Printf("%v	%v\n", cd, ename)
	}

	return nil
}

func (x *XTRANSLATE_ModernMT) Translate(text string) (error, string) {
	if !x.Enabled() {
		return nil, text
	}

	if strings.TrimSpace(text) == "" {
		return nil, ""
	}

	// Create language pair for metrics (source-target format)
	languagePair := fmt.Sprintf("%s-%s", strings.ToUpper(x.SourceL()), strings.ToUpper(x.TargetL()))

	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		x.vendorName,
		fmt.Sprintf("translate_%d_chars", len(text)),
		languagePair,
		"unknown",
	)

	var translation modernmt.Translation
	for i := RETRIES; i > 0; i-- {
		var err error
		if translation, err = x.client.Translate(x.SourceL(), x.TargetL(), text, nil); err != nil {
			var apiErr modernmt.APIError
			if errors.As(err, &apiErr) {
				if (apiErr.Status == 429 || apiErr.Status == 503) && i != 1 {
					continue
				}

				// Record failure metrics before returning error
				x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), false)

				if x.onError != nil {
					x.onError(err, apiErr.Status, shared.VENDOR_NAME_MODERNMT, shared.SERVICE_TYPE_TRANSLATION)

				}

				return fmt.Errorf(`{"error":"%s","details":"%s"}`, apiErr.Type, apiErr.Message), ""
			}
			// Record failure metrics for network error
			x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), false)

			if x.onError != nil {
				x.onError(err, 0, shared.VENDOR_NAME_MODERNMT, shared.SERVICE_TYPE_TRANSLATION)
			}

			return fmt.Errorf(`{"error":"network failure","details":"%s"}`, err.Error()), ""
		}
		break
	}

	// Record successful metrics
	x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), true)

	log.Info().Str("vendor", x.vendorName).
		Str("source", x.SourceL()).
		Str("target", x.TargetL()).
		Str("text", text).
		Str("result", translation.Translation).
		Msg("ModernMT Translation")

	return nil, translation.Translation
}

func (x *XTRANSLATE_ModernMT) Close() {
	log.Info().Msg("ModernMT Closing Translate")

	x.closing = true
	x.client = nil

	log.Info().Msg("ModernMT Translate Closed")
}
