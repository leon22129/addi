package ASR

import (
	shared "Translator/XSERVICE/SHARED"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	speech "cloud.google.com/go/speech/apiv1"
	"cloud.google.com/go/speech/apiv1/speechpb"
	"github.com/rs/zerolog/log"
)

type XASR_Google struct {
	XASRBase

	client *speech.Client
	stream speechpb.Speech_StreamingRecognizeClient
	ctx    context.Context
}

func (x *XASR_Google) Init() error {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_GOOGLE,
		"init",
		x.languageCode,
		x.model,
	)

	// Record performance metrics
	defer x.RecordMetrics(perfTimer)

	x.audio = bytes.Buffer{}
	x.closing = false

	var err error

	x.ctx = context.Background()

	x.client, err = speech.NewClient(x.ctx)
	if err != nil {
		log.Fatal().Err(err)
	}

	x.stream, err = x.client.StreamingRecognize(x.ctx)
	if err != nil {
		log.Fatal().Err(err)
		return err
	}

	phrases := []string{"hey addie", "ttek"}
	speechContext := &speechpb.SpeechContext{Phrases: phrases}

	var alternates []string
	if len(x.AlternateCode()) > 0 {
		alternates = []string{x.AlternateCode()}
	}

	cfg := speechpb.RecognitionConfig{
		//Encoding:                   speechpb.RecognitionConfig_LINEAR16,
		//SampleRateHertz:            16000,

		Encoding:             speechpb.RecognitionConfig_MULAW,
		SampleRateHertz:      8000,
		AudioChannelCount:    1,
		LanguageCode:         x.LanguageCode(),
		Model:                x.Model(),
		EnableWordConfidence: true,
		SpeechContexts:       []*speechpb.SpeechContext{speechContext},
	}

	if len(alternates) > 0 {
		cfg.AlternativeLanguageCodes = alternates
		log.Info().Str("Alternates", strings.Join(alternates, ",")).Msg("Alternate Languages")
	}

	// Send the initial configuration message.
	if err := x.stream.Send(&speechpb.StreamingRecognizeRequest{
		StreamingRequest: &speechpb.StreamingRecognizeRequest_StreamingConfig{
			StreamingConfig: &speechpb.StreamingRecognitionConfig{
				Config: &cfg,
				//EnableVoiceActivityEvents: true,
			},
		},
	}); err != nil {
		log.Fatal().Err(err)
		return err
	}

	log.Info().Str("language", x.LanguageCode()).Str("model", x.Model()).Msg("Google ASR Engine Initialized")
	return nil
}

func (x *XASR_Google) ProcessBuffer() {
	// Start performance metrics with all required parameters
	if x.ProcessBufferPerf == nil {
		x.ProcessBufferPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_GOOGLE,
			"process_buffer",
			x.languageCode,
			x.model,
		)
	}

	if x.audio.Len() >= 512 {
		buf := make([]byte, 1024)
		n, err := x.audio.Read(buf)
		//log.Info().Msgf("ASR Read Buffer: %d", n)
		if err != nil {
			log.Fatal().Err(err)
		} else {
			if n > 0 && x.stream != nil {
				if err := x.stream.Send(&speechpb.StreamingRecognizeRequest{
					StreamingRequest: &speechpb.StreamingRecognizeRequest_AudioContent{
						AudioContent: buf[:n],
					},
				}); err != nil {
					log.Printf("Could not send audio: %v", err)
				}
			}
		}
	}
}

func (x *XASR_Google) ProcessResults() {
	log.Info().Str("language", x.LanguageCode()).Str("model", x.Model()).Msg("Google ASR Engine Processing Results")

	// Start performance metrics with all required parameters
	if x.ProcessResultsPerf == nil {
		x.ProcessResultsPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_GOOGLE,
			"process_results",
			x.languageCode,
			x.model,
		)
	}

	for {
		resp, err := x.stream.Recv()

		if x.closing {
			log.Info().Msg("ASR Closing Requested")
			break
		}

		if err == io.EOF {
			log.Info().Msg("ASR Exiting EOF")
			break
		}

		if err != nil {
			if x.onError != nil {
				statusCode := shared.ExtractGoogleStatusCode(err)
				x.onError(err, statusCode, shared.VENDOR_NAME_GOOGLE, shared.SERVICE_TYPE_ASR)
			}

			errString := err.Error()
			if errString == "rpc error: code = Canceled desc = grpc: the client connection is closing" ||
				errString == "rpc error: code = Canceled desc = context canceled" {
				log.Info().Msg("ASR Stream Canceled")
				break
			} else {
				log.Error().Msgf("Error: %v", errString)
			}
		}
		if err != nil {
			log.Fatal().Err(err).Msg("Cannot stream result")
		}
		if err := resp.Error; err != nil {
			if x.onError != nil {
				x.onError(fmt.Errorf("%v", err), 0, shared.VENDOR_NAME_GOOGLE, shared.SERVICE_TYPE_ASR)
			}

			msg := fmt.Sprintf("Could not recognize: %v", err)
			log.Error().Msg(msg)
			break
		}

		txt := ""
		confidence := float32(0.0)

		for i, result := range resp.Results {
			msg := fmt.Sprintf("%s\n", strings.Repeat("-", 20))
			msg = msg + fmt.Sprintf("Result %d    IsFinal: %v\n", i+1, result.IsFinal)
			msg = ""
			for j, alternative := range result.Alternatives {
				log.Info().
					Int("result", i+1).
					Int("alternate", j+1).
					Str("language", result.LanguageCode).
					Str("text", alternative.Transcript).
					Float32("confidence", alternative.Confidence).
					Msg("Speech Recognition")

				if len(alternative.Transcript) == 0 {
					log.Info().Msg("No Text")
				}
				confidence = alternative.Confidence
				txt = txt + alternative.Transcript
			}
		}

		if txt != "" && x.onText != nil {
			x.onText(txt, confidence)
		}

		eType := resp.GetSpeechEventType()
		eTS := resp.GetSpeechEventTime()

		if eType.String() != "SPEECH_EVENT_UNSPECIFIED" {
			log.Info().Msg(fmt.Sprintf("Event Type: %v   Timestamp: %v", eType, eTS))
		}

		/*
			for _, result := range resp.Results {
				msg := fmt.Sprintf("Result: %+v\n", result)
				log.Warn().Msg(msg)
			}

		*/
	}
	log.Warn().Str("language", x.LanguageCode()).Str("model", x.Model()).Msg("Google ASR Engine Processing Results Exited")

	x.Close()

}

func (x *XASR_Google) Silence() {}

func (x *XASR_Google) Close() {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_GOOGLE,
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

	log.Info().Msg("Closing ASR")

	if x.stream != nil {
		if err := x.stream.CloseSend(); err != nil {
			log.Error().Err(err)
		}
	}

	if x.client != nil {
		if err := x.client.Close(); err != nil {
			log.Error().Err(err)
		}
	}

	log.Info().Msg("ASR Closed")

	x.closing = false

}
