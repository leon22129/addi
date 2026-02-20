package TRANSLATION

import (
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/client"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/translate"
	"github.com/aws/aws-sdk-go/service/translate/translateiface"
	"github.com/rs/zerolog/log"
)

const (
	MaxCharsPerRequest = 5000
)

type XTRANSLATE_AWS struct {
	XTRANSLATEBase

	ctx        *session.Session
	translator translateiface.TranslateAPI
}

func (x *XTRANSLATE_AWS) Init() error {
	x.enabled = true
	x.vendorName = shared.VENDOR_NAME_AWS

	var err error

	apiKeys := strings.Split(x.ProjectID(), ":")

	x.ctx, err = session.NewSession(&aws.Config{
		Region:      aws.String("us-east-2"),
		Credentials: credentials.NewStaticCredentials(apiKeys[0], apiKeys[1], ""),
		Retryer: client.DefaultRetryer{
			NumMaxRetries: client.DefaultRetryerMaxNumRetries,
		},
	})

	if err != nil {
		log.Error().Err(err)
		return err
	}

	x.translator = translate.New(x.ctx)

	log.Info().Msg("AWS Translation Initialized")
	return nil
}

func (x *XTRANSLATE_AWS) Validate(lang string) error {
	result, err := x.translator.ListLanguages(&translate.ListLanguagesInput{DisplayLanguageCode: &lang})
	if err != nil {
		return fmt.Errorf("GetSupportedLanguages: %w", err)
	}

	for _, lang := range result.Languages {
		log.Info().
			Str("name", *lang.LanguageName).
			Str("code", *lang.LanguageCode).
			Msg("Supported AWS Language")
	}
	log.Info().Str("language", lang).Msg("Validating Supported AWS Languages")
	return nil
}

func (x *XTRANSLATE_AWS) Translate(text string) (error, string) {
	if !x.Enabled() {
		return nil, text
	}

	if len(text) == 0 {
		log.Error().Msg("Translate called with empty text")
		return fmt.Errorf("empty text provided"), ""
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
		Int("chunks", len(chunkText(text))).
		Msg("Starting AWS translation request")

	chunks := chunkText(text)
	var translatedChunks []string

	for _, chunk := range chunks {
		input := &translate.TextInput{
			SourceLanguageCode: aws.String(x.SourceL()),
			TargetLanguageCode: aws.String(x.TargetL()),
			Text:               aws.String(chunk),
		}
		result, err := x.translator.Text(input)

		if err != nil {
			// Record failure metrics
			x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), false)

			if x.onError != nil {
				statusCode := shared.ExtractAWSTranslationStatusCode(err)
				x.onError(err, statusCode, shared.VENDOR_NAME_AWS, shared.SERVICE_TYPE_TRANSLATION)
			}

			return handleTranslateError(err), ""
		}
		translatedChunks = append(translatedChunks, *result.TranslatedText)
	}

	finalTranslation := strings.Join(translatedChunks, " ")

	// Record successful metrics
	x.RecordMetrics(perfTimer, x.vendorName, languagePair, len(text), true)

	log.Info().
		Str("vendor", x.vendorName).
		Str("source", x.SourceL()).
		Str("target", x.TargetL()).
		Int("char_count", len(text)).
		Int("chunks", len(chunks)).
		Str("result", finalTranslation).
		Msg("AWS Translation completed")

	return nil, finalTranslation
}

func (x *XTRANSLATE_AWS) Close() {
	log.Info().Msg("AWS Translator Closing")

	x.closing = true
	x.translator = nil

	log.Info().Msg("AWS Translator Closed")
}

func chunkText(text string) []string {
	var chunks []string
	var currentChunk strings.Builder
	sentenceEndings := regexp.MustCompile(`([.!?])\s+`)

	sentences := sentenceEndings.Split(text, -1)

	for _, sentence := range sentences {
		if currentChunk.Len()+len(sentence) > MaxCharsPerRequest {
			chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
			currentChunk.Reset()
		}
		currentChunk.WriteString(sentence + " ")
	}

	if currentChunk.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
	}

	return chunks
}

func handleTranslateError(err error) error {
	if strings.Contains(err.Error(), "EmptyStaticCreds") {
		return fmt.Errorf("aws credentials are missing")
	}

	if awsErr, ok := err.(awserr.Error); ok {
		switch awsErr.Code() {
		case translate.ErrCodeInvalidRequestException:
			return fmt.Errorf("invalid input text or unsupported languages")
		case translate.ErrCodeTextSizeLimitExceededException:
			return fmt.Errorf("text exceeds maximum allowed size")
		case translate.ErrCodeTooManyRequestsException:
			return fmt.Errorf("aws rate limiting")
		case translate.ErrCodeInternalServerException:
			return fmt.Errorf("aws service failure or other internal errors")
		case "InvalidSignatureException":
			return fmt.Errorf("aws credentials are not configured properly")
		default:
			return fmt.Errorf("aws error: %v", awsErr.Message())
		}
	}

	return err
}
