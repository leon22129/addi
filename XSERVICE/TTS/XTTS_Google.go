package TTS

import (
	shared "Translator/XSERVICE/SHARED"
	"context"
	"fmt"

	texttospeech "cloud.google.com/go/texttospeech/apiv1"
	"cloud.google.com/go/texttospeech/apiv1/texttospeechpb"
	"github.com/rs/zerolog/log"
)

type XTTS_Google struct {
	XTTSBase

	CTX    context.Context
	Client *texttospeech.Client
}

func (x *XTTS_Google) Init() error {
	x.enabled = true

	// Initialize the vendor name
	x.vendorName = shared.VENDOR_NAME_GOOGLE

	var err error

	// Instantiates a client.
	x.CTX = context.Background()

	x.Client, err = texttospeech.NewClient(x.CTX)
	if err != nil {
		log.Fatal().Err(err)
		return err
	}

	//x.ListVoices("")

	return nil
}

func (x *XTTS_Google) ListVoices(code string) error {
	ctx := context.Background()

	client, err := texttospeech.NewClient(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	// Performs the list voices request.
	resp, err := client.ListVoices(ctx, &texttospeechpb.ListVoicesRequest{})
	if err != nil {
		return err
	}

	fmt.Sprintf("Voices:\n")

	vName := ""
	vGender := ""

	for _, voice := range resp.Voices {
		// Display the voice's name. Example: tpc-vocoded
		vName = voice.Name
		vGender = voice.SsmlGender.String()

		// Display the supported language codes for this voice. Example: "en-US"
		for _, languageCode := range voice.LanguageCodes {
			fmt.Println(languageCode + "," + vName + "," + vGender)
		}
	}
	return nil
}

func (x *XTTS_Google) SpeakLanguage(text string, lang string, model string) ([]byte, error) {
	if x.closing {
		return nil, fmt.Errorf("Client is closing")
	}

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
		Msg("Starting Google TTS request")

	// Perform the text-to-speech request on the text input with the selected
	// voice parameters and audio file type.
	req := texttospeechpb.SynthesizeSpeechRequest{
		// Set the text input to be synthesized.
		Input: &texttospeechpb.SynthesisInput{
			InputSource: &texttospeechpb.SynthesisInput_Text{Text: text},
		},
		// Build the voice request, select the language code ("en-US") and the SSML
		// voice gender ("neutral").
		Voice: &texttospeechpb.VoiceSelectionParams{
			LanguageCode: lang,
			SsmlGender:   texttospeechpb.SsmlVoiceGender_FEMALE,
			Name:         model,
		},
		// Select the type of audio file you want returned.
		AudioConfig: &texttospeechpb.AudioConfig{
			AudioEncoding:   texttospeechpb.AudioEncoding_MULAW,
			SampleRateHertz: 8000,
		},
	}

	// Start a timer specifically for audio generation
	// audioGenTimer := x.StartPerformanceTimer(
	// 	x.vendorName,
	// 	fmt.Sprintf("audio_generation_%d_chars", len(text)),
	// 	lang,
	// 	model,
	// )

	resp, err := x.Client.SynthesizeSpeech(x.CTX, &req)
	// Record the audio generation latency immediately
	// if audioGenTimer != nil {
	// 	// Add audio bytes info for better correlation between input and output size
	// 	x.RecordMetrics(audioGenTimer, x.vendorName, lang, "FEMALE", 0.0, true)
	// }

	if err != nil {
		// Record failure metrics
		x.RecordMetrics(perfTimer, x.vendorName, lang, "FEMALE", 0.0, false)

		if x.onError != nil {
			statusCode := shared.ExtractGoogleStatusCode(err)
			x.onError(err, statusCode, shared.VENDOR_NAME_GOOGLE, shared.SERVICE_TYPE_TTS)
		}

		log.Fatal().Err(err)
		return nil, err
	}

	// Record Prometheus metrics for TTS operation using the shared base method
	x.RecordTTSMetrics("google", lang, model, text, len(resp.AudioContent), 8000.0)
	log.Debug().Msgf("TTS Audio content size: %v", len(resp.AudioContent))

	// On success:
	audioDuration := float64(len(resp.AudioContent)) / 8000.0
	x.RecordMetrics(perfTimer, x.vendorName, lang, "FEMALE", audioDuration, true)

	log.Info().
		Str("vendor", x.vendorName).
		Str("language", lang).
		Str("model", model).
		Int("char_count", len(text)).
		Int("audio_bytes", len(resp.AudioContent)).
		Float64("duration_sec", audioDuration).
		Msg("Google TTS completed successfully")

	return resp.AudioContent, nil
}

func (x *XTTS_Google) Speak(text string) ([]byte, error) {
	return x.SpeakLanguage(text, x.target, x.model)
}

func (x *XTTS_Google) Close() {
	log.Info().Msg("Closing TTS Client")
	x.closing = true
	x.Client.Close()
	log.Info().Msg("TTS Client Closed")
}
