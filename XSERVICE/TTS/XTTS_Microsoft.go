package TTS

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/Microsoft/cognitive-services-speech-sdk-go/common"
	"github.com/Microsoft/cognitive-services-speech-sdk-go/speech"
	"github.com/rs/zerolog/log"
)

type XTTS_Microsoft struct {
	XTTSBase

	CTX         context.Context
	Client      *speech.SpeechSynthesizer
	SDK_API_KEY string
	SDK_REGION  string
}

func (x *XTTS_Microsoft) Init() error {
	x.enabled = true

	apiKey := getAzureApiKey()
	x.SDK_API_KEY = apiKey["MS_SPEECH_KEY"]
	x.SDK_REGION = apiKey["MS_SPEECH_REGION"]

	// Set up the Azure Text-to-Speech client
	x.CTX = context.Background()

	// x.ListVoices("")

	return nil
}

func (x *XTTS_Microsoft) ListVoices(code string) error {
	url := fmt.Sprintf("https://%s.tts.speech.microsoft.com/cognitiveservices/voices/list", x.SDK_REGION)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal().Err(err)
	}

	req.Header.Set("Ocp-Apim-Subscription-Key", x.SDK_API_KEY)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal().Err(err)
	}

	var voiceList []speech.VoiceInfo
	err = json.NewDecoder(resp.Body).Decode(&voiceList)
	if err != nil {
		log.Fatal().Err(err)
	}

	for _, voice := range voiceList {
		fmt.Println(voice.Locale + "," + voice.Name + "," + parseGender(voice.Gender))
	}
	return nil
}

func (x *XTTS_Microsoft) SpeakLanguage(text string, lang string, model string) ([]byte, error) {
	if x.closing {
		return nil, fmt.Errorf("Client is closing")
	}

	config, err := speech.NewSpeechConfigFromSubscription(x.SDK_API_KEY, x.SDK_REGION)
	if err != nil {
		log.Fatal().Err(err)
		return nil, err
	}

	config.SetSpeechSynthesisLanguage(lang)
	config.SetSpeechSynthesisVoiceName(model)
	config.SetSpeechSynthesisOutputFormat(common.Raw8Khz8BitMonoMULaw)

	x.Client, err = speech.NewSpeechSynthesizerFromConfig(config, nil)
	if err != nil {
		log.Fatal().Err(err)
		return nil, err
	}

	task := x.Client.SpeakTextAsync(text)
	var outcome speech.SpeechSynthesisOutcome
	select {
	case outcome = <-task:
	case <-time.After(30 * time.Second):
		err := errors.New("Timed out")
		log.Fatal().Err(err)
		return nil, err
	}
	defer outcome.Close()
	if outcome.Error != nil {
		log.Fatal().Err(outcome.Error)
		return nil, outcome.Error
	}

	// On success:
	audioDuration := float64(len(outcome.Result.AudioData)) / 8000.0

	log.Info().
		Str("vendor", x.vendorName).
		Str("language", lang).
		Str("model", model).
		Int("char_count", len(text)).
		Int("audio_bytes", len(outcome.Result.AudioData)).
		Float64("duration_sec", audioDuration).
		Msg("Microsoft TTS completed successfully")

	// go saveAndPlayAudio(outcome.Result.AudioData)

	return outcome.Result.AudioData, nil
}

func saveAndPlayAudio(audioData []byte) {
	fileName := "microsoft_output.wav"

	err := os.WriteFile(fileName, audioData, 0644)
	if err != nil {
		log.Fatal().Err(err)
	}

	cmd := exec.Command("aplay", fileName)

	err = cmd.Start()
	if err != nil {
		log.Fatal().Err(err)
	}
}

func (x *XTTS_Microsoft) Speak(text string) ([]byte, error) {
	return x.SpeakLanguage(text, x.target, x.model)
}

func (x *XTTS_Microsoft) Close() {
	log.Info().Msg("Closing TTS Client")
	x.closing = true
	x.Client.Close()
	log.Info().Msg("TTS Client Closed")
}

func parseGender(gender common.SynthesisVoiceGender) string {
	switch gender {
	case 0:
		return "Gender Unknown"
	case 1:
		return "female"
	case 2:
		return "male"
	default:
		return ""
	}
}

func getAzureApiKey() map[string]string {
	sdk_api_key := os.Getenv("MS_SPEECH_KEY")
	if sdk_api_key == "" {
		log.Warn().Msg("SDK_API_KEY environment variable is not set")
	}

	sdk_region := os.Getenv("MS_SPEECH_REGION")
	if sdk_region == "" {
		log.Warn().Msg("SDK_REGION environment variable is not set")
	}

	return map[string]string{
		"MS_SPEECH_KEY":    sdk_api_key,
		"MS_SPEECH_REGION": sdk_region,
	}
}
