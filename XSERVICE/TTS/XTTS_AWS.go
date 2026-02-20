package TTS

import (
	shared "Translator/XSERVICE/SHARED"
	"Translator/XSERVICE/TTS/utils"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/polly"
	"github.com/rs/zerolog/log"
	"github.com/zaf/g711"
)

type PollyAPI interface {
	SynthesizeSpeech(*polly.SynthesizeSpeechInput) (*polly.SynthesizeSpeechOutput, error)
	DescribeVoices(*polly.DescribeVoicesInput) (*polly.DescribeVoicesOutput, error)
}

type XTTS_AWS struct {
	XTTSBase

	CTX    *session.Session
	Client PollyAPI
}

func (x *XTTS_AWS) Init() error {
	x.enabled = true
	x.vendorName = shared.VENDOR_NAME_AWS

	var err error

	apiKey := getApiKey()

	x.CTX, err = session.NewSession(&aws.Config{
		Region:      aws.String(apiKey["AWS_REGION"]),
		Credentials: credentials.NewStaticCredentials(apiKey["AWS_ACCESS_KEY_ID"], apiKey["AWS_SECRET_ACCESS_KEY"], ""),
	})
	if err != nil {
		log.Error().Err(err).Msg("Got error creating session")
		return err
	}

	x.Client = polly.New(x.CTX)

	return nil
}

func (x *XTTS_AWS) ListVoices(code string) error {
	input := &polly.DescribeVoicesInput{LanguageCode: aws.String(code)}

	resp, err := x.Client.DescribeVoices(input)
	if err != nil {
		return fmt.Errorf("Failed to retrieve voices: %w", err)
	}

	for _, v := range resp.Voices {
		fmt.Println(*v.LanguageCode + "," + *v.Name + "," + *v.Gender)
	}
	return nil
}

func (x *XTTS_AWS) SpeakLanguage(text string, lang string, model string) ([]byte, error) {
	if x.closing {
		return nil, fmt.Errorf("Client is closing")
	}
	//I'm adding these becasue - TTS requests should always have valid language and model values
	if lang == "" {
		lang = x.target
	}
	if model == "" {
		model = x.model
	}
	//Adding below condition in case if the language or model is still unset after attempting to default,
	// which can return an error to prevent invalid TTS requests..
	if lang == "" || model == "" {
		log.Error().Str("model", model).Str("lang", lang).Msg("Missing required language or model")
		return nil, fmt.Errorf("Invalid request: language and model must be set")
	}

	log.Debug().Str("model", model).Str("lang", lang).Msgf("Speak_AWS with message: %s", text)

	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		x.vendorName,
		fmt.Sprintf("synthesize_%d_chars", len(text)),
		lang,
		model,
	)

	// Log the start of the TTS operation
	log.Debug().
		Str("vendor", x.vendorName).
		Str("language", lang).
		Str("model", model).
		Int("char_count", len(text)).
		Msg("Starting AWS TTS request")

	input := &polly.SynthesizeSpeechInput{
		OutputFormat: aws.String(polly.OutputFormatPcm),
		SampleRate:   aws.String("8000"),
		Text:         aws.String(text),
		VoiceId:      aws.String(model),
		LanguageCode: aws.String(lang),
	}

	// Start a timer specifically for audio generation
	// audioGenTimer := x.StartPerformanceTimer(
	// 	x.vendorName,
	// 	fmt.Sprintf("audio_generation_%d_chars", len(text)),
	// 	lang,
	// 	model,
	// )

	output, err := x.Client.SynthesizeSpeech(input)

	// if audioGenTimer != nil {
	// 	// This records the audio generation portion specifically
	// 	x.RecordMetrics(audioGenTimer, x.vendorName, lang, "NEUTRAL", 0.0, true)
	// }

	if err != nil {
		// Record failure metrics
		x.RecordMetrics(perfTimer, x.vendorName, lang, "NEUTRAL", 0.0, false)

		if x.onError != nil {
			statusCode := shared.ExtractAWSTTSStatusCode(err)
			x.onError(err, statusCode, shared.VENDOR_NAME_AWS, shared.SERVICE_TYPE_TTS)
		}

		log.Error().Err(err).Msg("Got error calling SynthesizeSpeech")
		return nil, fmt.Errorf("AWS Synthesize Failed: %w", err)
	}

	if output.AudioStream == nil {
		// Record failure metrics
		x.RecordMetrics(perfTimer, x.vendorName, lang, "NEUTRAL", 0.0, false)

		if x.onError != nil {
			x.onError(fmt.Errorf("audio stream is nil"), 0, shared.VENDOR_NAME_AWS, shared.SERVICE_TYPE_TTS)

		}

		return nil, fmt.Errorf("audio stream is nil")
	}

	audioData, err := io.ReadAll(output.AudioStream)
	if err != nil {
		// Record failure metrics
		x.RecordMetrics(perfTimer, x.vendorName, lang, "NEUTRAL", 0.0, false)

		if x.onError != nil {
			x.onError(err, 0, shared.VENDOR_NAME_AWS, shared.SERVICE_TYPE_TTS)

		}

		log.Error().Err(err).Msg("Error reading audio stream")
		return nil, err
	}

	result := g711.EncodeUlaw(audioData)

	// Record Prometheus metrics for TTS operation using the shared base method
	x.RecordTTSMetrics("aws", lang, model, text, len(result), 8000.0)

	// Record Prometheus metrics for TTS operation using the shared base method
	x.RecordTTSMetrics("aws", lang, model, text, len(result), 8000.0)

	// Calculate audio duration based on byte count and sample rate
	audioDuration := float64(len(result)) / 8000.0

	// Record successful metrics
	x.RecordMetrics(perfTimer, x.vendorName, lang, "NEUTRAL", audioDuration, true)

	// Add enhanced success logging
	log.Info().
		Str("vendor", x.vendorName).
		Str("language", lang).
		Str("model", model).
		Int("char_count", len(text)).
		Int("audio_bytes", len(result)).
		Float64("duration_sec", audioDuration).
		Msg("AWS TTS completed successfully")

	go utils.SaveAudio(result)
	return result, nil
}

func (x *XTTS_AWS) Speak(text string) ([]byte, error) {
	if x.CTX == nil {
		return nil, errors.New("aws session is not initialized")
	}
	if text == "" {
		return nil, errors.New("invalid request parameters")
	}
	return x.SpeakLanguage(text, x.target, x.model)
}

func (x *XTTS_AWS) Close() {
	log.Info().Msg("Closing TTS Client")
	x.closing = true
	log.Info().Msg("TTS Client Closed")
}

func getApiKey() map[string]string {
	awsRegion := os.Getenv("AWS_REGION")
	if awsRegion == "" {
		log.Warn().Msg("AWS_REGION environment variable is not set")
	}

	awsAccessKeyID := os.Getenv("AWS_ACCESS_KEY_ID")
	if awsAccessKeyID == "" {
		log.Warn().Msg("AWS_ACCESS_KEY_ID environment variable is not set")
	}

	awsSecretAccessKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	if awsSecretAccessKey == "" {
		log.Warn().Msg("AWS_SECRET_ACCESS_KEY environment variable is not set")
	}

	return map[string]string{
		"AWS_REGION":            awsRegion,
		"AWS_ACCESS_KEY_ID":     awsAccessKeyID,
		"AWS_SECRET_ACCESS_KEY": awsSecretAccessKey,
	}
}
