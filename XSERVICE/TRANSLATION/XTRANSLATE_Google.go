package TRANSLATION

import (
	shared "Translator/XSERVICE/SHARED"
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"
	"golang.org/x/text/language/display"

	translate "cloud.google.com/go/translate/apiv3"
	"cloud.google.com/go/translate/apiv3/translatepb"
	"golang.org/x/text/language"
)

type XTRANSLATE_Google struct {
	XTRANSLATEBase

	client *translate.TranslationClient
	ctx    context.Context
}

func (x *XTRANSLATE_Google) Init() error {
	// Instantiates a client
	var err error
	x.enabled = true
	x.vendorName = shared.VENDOR_NAME_GOOGLE

	x.ctx = context.Background()
	x.client, err = translate.NewTranslationClient(x.ctx)
	if err != nil {
		x.client.Close()
		return fmt.Errorf("NewTranslationClient: %w", err)
	}
	//defer client.Close()

	/*
		err = x.Validate("EN")
		if err != nil {
			return err
		}

	*/
	return nil
}

func (x *XTRANSLATE_Google) Validate(lang string) error {

	req := &translatepb.GetSupportedLanguagesRequest{
		Parent: fmt.Sprintf("projects/%s/locations/global", x.ProjectID()),
	}

	resp, err := x.client.GetSupportedLanguages(x.ctx, req)
	if err != nil {
		return fmt.Errorf("GetSupportedLanguages: %w", err)
	}

	// List language codes of supported languages
	for _, languageItem := range resp.GetLanguages() {
		cd := languageItem.GetLanguageCode()

		lang, err := language.Parse(cd)
		if err != nil {
			return fmt.Errorf("language.Parse: %w", err)
		}
		en := display.English.Languages()
		ename := en.Name(lang)

		//log.Warn().Msgf("Language code: %v  %v\n", cd, ename)
		fmt.Printf("%v	%v\n", cd, ename)
	}

	return nil
}

func (x *XTRANSLATE_Google) Translate(text string) (error, string) {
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

	// Log the start of the translation operation
	log.Debug().
		Str("vendor", x.vendorName).
		Str("source", x.SourceL()).
		Str("target", x.TargetL()).
		Int("char_count", len(text)).
		Msg("Starting Google translation request")

	// Construct request
	req := &translatepb.TranslateTextRequest{
		Parent:             fmt.Sprintf("projects/%s/locations/global", x.ProjectID()),
		SourceLanguageCode: x.SourceL(),
		TargetLanguageCode: x.TargetL(),
		MimeType:           "text/plain", // Mime types: "text/plain", "text/html"
		Contents:           []string{text},
	}

	resp, err := x.client.TranslateText(x.ctx, req)
	if err != nil {
		// Record failure metrics
		x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), false)

		if x.onError != nil {
			StatusCode := shared.ExtractGoogleStatusCode(err)
			x.onError(err, StatusCode, shared.VENDOR_NAME_GOOGLE, shared.SERVICE_TYPE_TRANSLATION)
		}

		return fmt.Errorf("TranslateText: %w", err), ""
	}

	// Display the translation for each input text provided
	response := ""
	for _, translation := range resp.GetTranslations() {
		response = response + translation.GetTranslatedText()
	}

	// Record successful metrics
	x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), true)

	// Log successful translation
	log.Info().
		Str("vendor", x.vendorName).
		Str("source", x.SourceL()).
		Str("target", x.TargetL()).
		Int("char_count", len(text)).
		Str("result", response).
		Msg("Google Translation completed")

	return nil, response
}

func (x *XTRANSLATE_Google) Close() {
	log.Info().Msg("Closing Translate")

	x.closing = true
	x.client.Close()

	log.Info().Msg("Translate Closed")
}
