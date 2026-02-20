package TRANSLATION

// go get github.com/cluttrdev/deepl-go
// "github.com/cluttrdev/deepl-go/deepl"

import (
	shared "Translator/XSERVICE/SHARED"
	"context"
	"fmt"
	"strings"

	"github.com/cluttrdev/deepl-go/deepl"
	"github.com/rs/zerolog/log"
)

type XTRANSLATE_DeepL struct {
	XTRANSLATEBase

	translator *deepl.Translator
	ctx        context.Context
}

func (x *XTRANSLATE_DeepL) Init() error {

	authKey := x.ProjectID() // Replace with your key

	translator, err := deepl.NewTranslator(authKey)
	if err != nil {
		log.Error().Err(err)
		return err
	}

	x.translator = translator
	x.vendorName = shared.VENDOR_NAME_DEEPL

	x.enabled = true
	x.ctx = context.Background()

	//x.Validate("source")
	//x.Validate("target")

	log.Info().Msg("DeepL Translation Initialized")
	return nil
}

func (x *XTRANSLATE_DeepL) Validate(lang string) error {

	log.Info().Str("language", lang).Msg("Get Supported Languages")

	resp, err := x.translator.GetLanguages(lang)
	if err != nil {
		return fmt.Errorf("GetSupportedLanguages: %w", err)
	}

	// List language codes of supported languages
	for _, languageItem := range resp {
		nm := languageItem.Name
		cd := languageItem.Code
		form := languageItem.SupportsFormality

		log.Info().Str("name", nm).
			Str("code", cd).
			Bool("formality", form).
			Msg("Supported DeepL Language")
	}

	return nil
}

func (x *XTRANSLATE_DeepL) Translate(text string) (error, string) {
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

	opts := []deepl.TranslateOption{}
	opts = append(opts, deepl.WithSourceLang(x.SourceL()))
	opts = append(opts, deepl.WithFormality("prefer_more"))
	// glossary

	/*
		data := struct {
			Text       []string `json:"text"`
			TargetLang string   `json:"target_lang"`

			deepl.TranslateOptions
		}{
			Text:       []string{text},
			TargetLang: x.TargetL(),
		}
		if err := data.TranslateOptions.Gather(opts...); err != nil {
			log.Info().Err(err)
		}

		body, err := json.Marshal(data)
		log.Info().Msg(string(body))
	*/

	translations, err := x.translator.TranslateText([]string{text}, x.TargetL(), opts...)
	if err != nil {
		// Record failure metrics before returning error
		x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), false)

		if x.onError != nil {
			statusCode := shared.ExtractDeepLStatusCode(err)
			x.onError(err, statusCode, shared.VENDOR_NAME_DEEPL, shared.SERVICE_TYPE_TRANSLATION)
		}

		log.Error().Err(err)
		return err, ""
	}

	// Construct request
	//req := &translatepb.TranslateTextRequest{
	//	ParentCode: fmt.Sprintf("projects/%s/locations/global", x.ProjectID()),
	//ParentCode:             fmt.Sprintf("projects/%s", x.ProjectID()),
	//	SourceLanguageCode: x.SourceL(),
	//	TargetLanguageCode: x.TargetL(),
	//	MimeType:           "text/plain", // Mime types: "text/plain", "text/html"
	//	Contents:           []string{text},
	//}

	// Display the translation for each input text provided
	response := ""
	for _, translation := range translations {
		response = response + translation.Text
	}

	// Record successful metrics
	x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), true)

	log.Info().Str("vendor", x.vendorName).
		Str("source", x.SourceL()).
		Str("target", x.TargetL()).
		Str("text", text).
		Str("result", response).
		Msg("DeepL Translation")

	return nil, response
}

func (x *XTRANSLATE_DeepL) Close() {
	log.Info().Msg("DeepL Closing Translate")

	x.closing = true
	x.translator = nil

	log.Info().Msg("DeepL Translate Closed")
}
