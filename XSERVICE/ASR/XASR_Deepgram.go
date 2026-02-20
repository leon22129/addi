package ASR

import (
	shared "Translator/XSERVICE/SHARED"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	api "github.com/deepgram/deepgram-go-sdk/pkg/api/listen/v1/websocket/interfaces"
	interfaces "github.com/deepgram/deepgram-go-sdk/pkg/client/interfaces"
	client "github.com/deepgram/deepgram-go-sdk/pkg/client/live"
	"github.com/rs/zerolog/log"
)

type XASR_DeepgramCB struct {
	sb     *strings.Builder
	parent *XASR_Deepgram
}

func (c XASR_DeepgramCB) Open(or *api.OpenResponse) error {
	// handle the open
	//fmt.Printf("\n[Open] Received\n")
	return nil
}
func (c XASR_DeepgramCB) Message(mr *api.MessageResponse) error {
	sentence := strings.TrimSpace(mr.Channel.Alternatives[0].Transcript)

	if len(mr.Channel.Alternatives) == 0 || len(sentence) == 0 {
		return nil
	}

	if mr.IsFinal {
		c.sb.WriteString(sentence)
		c.sb.WriteString(" ")

		//if mr.SpeechFinal {
		if mr.SpeechFinal && mr.IsFinal {
			txt := strings.TrimSpace(c.sb.String())
			if len(txt) > 0 {
				lc := txt[len(txt)-1:]
				if strings.Contains(".?!%", lc) {
					c.sb.Reset()
					log.Info().
						Str("language", c.parent.LanguageCode()).
						Str("text", txt).
						Float32("confidence", 1.0).
						Msg("Speech Recognition - End of Utterance")
					if txt != "" && c.parent.onText != nil {
						c.parent.onText(txt, 1.0)
					}
				}
			}
		}
	} else {
		//fmt.Printf("[Interm Result]: %s\n", sentence)
	}

	return nil
}

func (c XASR_DeepgramCB) Silence() {
	txt := strings.TrimSpace(c.sb.String())
	log.Info().Str("text", txt).Msg("Deepgram ASR Engine - Silence Detected")

	if len(txt) > 0 {
		c.sb.Reset()
		log.Info().
			Str("language", c.parent.LanguageCode()).
			Str("text", txt).
			Float32("confidence", 1.0).
			Msg("Speech Recognition - SILENCE Driven")
		if txt != "" && c.parent.onText != nil {
			c.parent.onText(txt, 1.0)
		}
	}
}

func (c XASR_DeepgramCB) Metadata(md *api.MetadataResponse) error {
	// handle the metadata
	log.Info().Str("RequestID", strings.TrimSpace(md.RequestID)).
		Int("Channels", md.Channels).
		Str("Created", strings.TrimSpace(md.Created)).
		Msg("Deepgram Metadata Received")
	return nil
}
func (c XASR_DeepgramCB) SpeechStarted(ssr *api.SpeechStartedResponse) error {
	//fmt.Printf("\n[SpeechStarted] Received\n")
	return nil
}
func (c XASR_DeepgramCB) UtteranceEnd(ur *api.UtteranceEndResponse) error {
	utterance := strings.TrimSpace(c.sb.String())
	if len(utterance) > 0 {
		fmt.Printf("[------- UtteranceEnd]: %s\n", utterance)
		c.sb.Reset()
	} else {
		//fmt.Printf("\n[UtteranceEnd] Received\n")
	}

	return nil
}
func (c XASR_DeepgramCB) Close(cr *api.CloseResponse) error {
	// handle the close
	log.Info().Msg("Deepgram Close Received")
	return nil
}
func (c XASR_DeepgramCB) Error(er *api.ErrorResponse) error {
	// handle the error
	fmt.Printf("\n[Error] Received\n")
	fmt.Printf("Error.Type: %s\n", er.Type)
	fmt.Printf("Error.ErrCode: %s\n", er.ErrCode)
	fmt.Printf("Error.Description: %s\n\n", er.Description)

	num, err := strconv.Atoi(er.ErrCode)
	if err != nil {
		num = 0
	}

	if c.parent.onError != nil {
		jsonData, err := json.Marshal(er)
		if err != nil {
			c.parent.onError(fmt.Errorf("unknown_error"), num, shared.VENDOR_NAME_DEEPGRAM, shared.SERVICE_TYPE_ASR)
		} else {
			c.parent.onError(errors.New(string(jsonData)), num, shared.VENDOR_NAME_DEEPGRAM, shared.SERVICE_TYPE_ASR)
		}
	}

	return nil
}
func (c XASR_DeepgramCB) UnhandledEvent(byData []byte) error {
	// handle the unhandled event
	log.Info().Str("event", string(byData)).Msg("Deepgram Unhandled Event")
	return nil
}

type XASR_Deepgram struct {
	XASRBase

	client   *client.Client
	ctx      context.Context
	callback *XASR_DeepgramCB
	cancel   context.CancelFunc
}

func (x *XASR_Deepgram) Init() error {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_DEEPGRAM,
		"init",
		x.languageCode,
		x.model,
	)
	// Record performance metrics
	defer x.RecordMetrics(perfTimer)

	x.audio = bytes.Buffer{}
	x.closing = false

	var err error

	// STEP 1: init Deepgram client library
	//client.InitWithDefault()

	//client.Init(client.InitLib{
	//	LogLevel: client.LogLevelDefault, // LogLevelDefault, LogLevelFull, LogLevelDebug, LogLevelTrace
	//})
	// STEP 2: define context to manage the lifecycle of the request
	ctx := context.Background()
	ctx, x.cancel = context.WithCancel(ctx)

	// STEP 3: define options for the request
	//transcriptOptions := interfaces.LiveTranscriptionOptions{
	//	Model:       "nova-2",
	//	Language:    "en-US",
	//	SmartFormat: true,
	//}

	// set the Transcription options
	transcriptOptions := &interfaces.LiveTranscriptionOptions{
		//Model:       "nova-2",
		Model: x.Model(),
		//Language:    "en-US",
		Language:    x.LanguageCode(),
		Punctuate:   true,
		Encoding:    "mulaw",
		Channels:    1,
		SampleRate:  8000,
		SmartFormat: false,
		VadEvents:   true,
		// To get UtteranceEnd, the following must be set:
		//InterimResults: true,
		//UtteranceEndMs: "1000",
		// End of UtteranceEnd settings
	}

	clientOptions := &interfaces.ClientOptions{}

	x.callback = &XASR_DeepgramCB{
		sb:     &strings.Builder{},
		parent: x,
	}

	// STEP 4: create a Deepgram client using default settings
	// NOTE: you can set your API KEY in your bash profile by typing the following line in your shell:
	// export DEEPGRAM_API_KEY = "YOUR_DEEPGRAM_API_KEY"
	x.client, err = client.NewWithCancel(ctx, x.cancel, "30387e3192d748f4036e4e2f0d8b2e8292efae1f", clientOptions, transcriptOptions, x.callback)
	if err != nil {
		log.Error().Str("vendor", "Deepgram").Err(err).Msg("ERROR creating Deepgram LiveTranscription connection")
		return err
	}

	// STEP 5: connect to the Deepgram service
	bConnected := x.client.Connect()
	if !bConnected {
		log.Error().Str("vendor", "Deepgram").Msg("ERROR connecting to Deepgram LiveTranscription service")
		return fmt.Errorf("ERROR connecting to Deepgram LiveTranscription service")
	}

	log.Info().Str("vendor", "Deepgram").Str("language", x.LanguageCode()).Str("model", x.Model()).Msg("Deepgram ASR Engine Initialized")

	return nil
}

func (x *XASR_Deepgram) Silence() {
	if x.callback != nil {
		go x.callback.Silence()
	}
}

func (x *XASR_Deepgram) ProcessBuffer() {
	// Start performance metrics with all required parameters
	if x.ProcessBufferPerf == nil {
		x.ProcessBufferPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_DEEPGRAM,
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
			if n > 0 && x.client != nil {
				_, err = x.client.Write(buf[:n])
				if err != nil {
					log.Error().Err(err).Msg("ERROR writing to Deepgram LiveTranscription service")
				}
			}
		}
	}
}

func (x *XASR_Deepgram) ProcessResults() {
	log.Info().Str("language", x.LanguageCode()).Str("model", x.Model()).Msg("Deepgram ASR Engine Processing Results - NOOP")

	// Start performance metrics with all required parameters
	if x.ProcessResultsPerf == nil {
		x.ProcessResultsPerf = x.StartPerformanceTimer(
			shared.VENDOR_NAME_DEEPGRAM,
			"process_results",
			x.languageCode,
			x.model,
		)
	}

	/*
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
					Str("language", result.DialectCode).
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



	*/
}

func (x *XASR_Deepgram) Close() {
	// Start performance metrics with all required parameters
	perfTimer := x.StartPerformanceTimer(
		shared.VENDOR_NAME_DEEPGRAM,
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

	x.client.Stop()

	log.Info().Msg("ASR Closed")

	x.closing = false

}
