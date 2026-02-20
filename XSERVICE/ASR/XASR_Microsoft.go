package ASR

import (
	shared "Translator/XSERVICE/SHARED"
	"os"

	"github.com/Microsoft/cognitive-services-speech-sdk-go/audio"
	"github.com/Microsoft/cognitive-services-speech-sdk-go/speech"
	"github.com/rs/zerolog/log"
	"github.com/zaf/g711"
)

type XASR_Microsoft struct {
	XASRBase

	client      *speech.SpeechRecognizer
	audioStream *audio.PushAudioInputStream

	SDK_API_KEY string
	SDK_REGION  string
}

func (x *XASR_Microsoft) Init() error {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_MICROSOFT,
		"init",
		x.languageCode,
		x.model,
	)

	// Record performance metrics
	defer x.RecordMetrics(perfTimer)

	x.closing = false

	apiKey := getAzureApiKey()
	x.SDK_API_KEY = apiKey["MS_SPEECH_KEY"]
	x.SDK_REGION = apiKey["MS_SPEECH_REGION"]

	config, err := speech.NewSpeechConfigFromSubscription(x.SDK_API_KEY, x.SDK_REGION)
	if err != nil {
		log.Error().Err(err).Msg("Failed to initialize speech config")
		return err
	}

	err = config.SetSpeechRecognitionLanguage(x.languageCode)
	if err != nil {
		log.Error().Err(err).Msg("Failed to set Speech Recognition Language")
		return err
	}

	// Note: Currently, only WAV / PCM with 16-bit samples, 16 kHz sample rate, but here we are using 8000kHz
	format, err := audio.GetWaveFormatPCM(8000, 16, 1)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get audio format")
		return err
	}

	x.audioStream, err = audio.CreatePushAudioInputStreamFromFormat(format)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create push audio stream")
		return err
	}

	audioConfig, err := audio.NewAudioConfigFromStreamInput(x.audioStream)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create audio config")
		return err
	}

	x.client, err = speech.NewSpeechRecognizerFromSourceLanguage(config, x.languageCode, audioConfig)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create speech recognizer")
		return err
	}

	log.Info().Str("language", x.LanguageCode()).Msg("Microsoft ASR Engine Initialized")
	return nil
}

func (x *XASR_Microsoft) ProcessBuffer() {
	// Start performance metrics with all required parameters
	if x.ProcessBufferPerf == nil {
		x.ProcessBufferPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_MICROSOFT,
			"process_buffer",
			x.languageCode,
			x.model,
		)
	}

	if x.audio.Len() >= 1024 {
		buf := make([]byte, 2048)
		n, err := x.audio.Read(buf)
		if err != nil {
			log.Error().Err(err)
		} else {
			if n > 0 && x.audioStream != nil {
				// convert G.711 mulaw encoded audio into 16-bit PCM
				pcm16 := g711.DecodeUlaw(buf[:n])
				if err := x.audioStream.Write(pcm16); err != nil {
					log.Error().Err(err).Msg("Failed to send audio")
				}
			}
		}
	}
}

func (x *XASR_Microsoft) ProcessResults() {
	log.Info().Str("language", x.LanguageCode()).Msg("Microsoft ASR Engine Processing Results")

	// Start performance metrics with all required parameters
	if x.ProcessResultsPerf == nil {
		x.ProcessResultsPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_MICROSOFT,
			"process_results",
			x.languageCode,
			x.model,
		)
	}

	x.client.Recognized(func(event speech.SpeechRecognitionEventArgs) {
		defer event.Close()

		if event.Result.Text != "" && x.onText != nil {
			log.Info().
				Str("language", x.LanguageCode()).
				Str("text", event.Result.Text).
				Float32("confidence", 1.0).
				Msg("Microsoft Speech Recognition")
			x.onText(event.Result.Text, 1)
		}
	})

	err := <-x.client.StartContinuousRecognitionAsync()
	if err != nil {
		log.Error().Err(err).Msg("Failed to start continuous recognition")
	}

	for {
		if x.closing {
			log.Info().Msg("ASR Closing Requested")
			break
		}
	}

	log.Warn().Str("language", x.LanguageCode()).Msg("Microsoft ASR Engine Processing Results Exited")

	err = <-x.client.StopContinuousRecognitionAsync()
	if err != nil {
		log.Error().Err(err).Msg("Failed to stop continuous recognition")
	}
	log.Info().Msg("Stopped continuous recognition")

	x.Close()
}

func (x *XASR_Microsoft) Silence() {}

func (x *XASR_Microsoft) Close() {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_MICROSOFT,
		"close",
		x.languageCode,
		x.model,
	)

	// Record performance metrics
	defer func() {
		if x.ProcessBufferPerf != nil {
			x.RecordMetrics(x.ProcessBufferPerf)
			x.ProcessBufferPerf = nil
		}
		if x.ProcessResultsPerf != nil {
			x.RecordMetrics(x.ProcessResultsPerf)
			x.ProcessResultsPerf = nil
		}

		x.RecordMetrics(perfTimer)
	}()

	if x.closing {
		return
	}
	x.closing = true

	log.Info().Msg("Closing Microsoft ASR Engine")

	if x.client != nil {
		x.client.Close()
	}

	log.Info().Msg("Microsoft ASR Engine Closed")
	x.closing = false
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
