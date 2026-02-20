package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/emiago/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/go-audio/wav"
	"github.com/gorilla/websocket"
	"github.com/pion/rtp"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/zaf/g711"
)

var (
	// CLI Flags
	serverAddr        string
	fromUser          string
	toUser            string
	audioFile         string
	duration          int
	asrEngine         string
	ttsEngine         string
	translationEngine string
	wsServerAddr      string
	logLevel          string
	spoofTrunk        string

	// SIGNAL Handling
	activeDialog *sipgo.DialogClientSession
	activeClient *SIPClient
	activeCancel context.CancelFunc
)

var rootCmd = &cobra.Command{
	Use:   "sip-client",
	Short: "SIP client application",
	Long:  `A SIP client application for making calls with audio playback and ASR/TTS capabilities.`,
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Print("\n")
		fmt.Println("==============================================================")
		fmt.Println("        ADDI Single-Leg SIP Client - Automated Test				   ")
		fmt.Println("==============================================================")
		fmt.Printf(" SIP Server        : %s\n", serverAddr)
		fmt.Printf(" From              : %s\n", fromUser)
		fmt.Printf(" To                : %s\n", toUser)
		fmt.Printf(" WebSocket Server  : %s\n", wsServerAddr)
		fmt.Printf(" SIP Trunk         : %s\n", spoofTrunk)
		fmt.Printf(" Audio File        : %s\n", audioFile)
		fmt.Printf(" Call Duration     : %d seconds\n", duration)
		fmt.Printf(" ASR Engine        : %s\n", asrEngine)
		fmt.Printf(" TTS Engine        : %s\n", ttsEngine)
		fmt.Printf(" Translation Engine: %s\n", translationEngine)
		fmt.Printf(" Log Level         : %s\n", logLevel)
		fmt.Println("==============================================================")
		fmt.Print("\n")

		// Setup signal handling for graceful shutdown
		setupSignalHandler()

		// Initialize logging with configurable level
		log := initLogger(logLevel)

		// Validate audio file exists
		if _, err := os.Stat(audioFile); os.IsNotExist(err) {
			log.Fatal().Str("file", audioFile).Msg("Audio file does not exist")
		}

		// Create SIP client
		client, err := createSIPClient(&log)
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to create SIP client")
		}
		defer client.Close()

		// Convert audio file to PCMU
		pcmuData, err := convertWAVToPCMU(audioFile, &log)
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to convert audio file")
		}

		// Calculate call duration
		callDuration := duration
		if callDuration == 0 {
			// Use audio file duration (frames * 20ms per frame / 1000)
			totalFrames := len(pcmuData) / 160
			callDuration = (totalFrames * 20) / 1000
			log.Info().Int("autoDuration", callDuration).Msg("Using audio file duration")
		}

		// Make the call
		if err = makeCall(
			client,
			serverAddr,
			fromUser,
			toUser,
			pcmuData,
			callDuration,
			asrEngine,
			ttsEngine,
			translationEngine,
			wsServerAddr,
			&log,
		); err != nil {
			log.Fatal().Err(err).Msg("Call failed")
		}
		log.Info().Msg("Call completed successfully")
	},
}

func init() {
	// Define flags
	rootCmd.Flags().StringVarP(&serverAddr, "server", "s", "", "SIP server address with port (e.g., 172.24.207.13:5060)")
	rootCmd.Flags().StringVarP(&fromUser, "from", "f", "", "User (e.g., client, dev, etc)")
	rootCmd.Flags().StringVarP(&toUser, "to", "t", "", "Directory Phone Number (e.g., +1234567890)")
	rootCmd.Flags().StringVarP(&audioFile, "audio", "a", "", "Path to audio file to play (e.g., ./wav/test.wav)")
	rootCmd.Flags().IntVarP(&duration, "duration", "d", 0, "Call duration in seconds (default: 0 = use audio file duration)")
	rootCmd.Flags().StringVar(&asrEngine, "asr", "", "ASR Engine UUID")
	rootCmd.Flags().StringVar(&ttsEngine, "tts", "", "TTS Engine UUID")
	rootCmd.Flags().StringVar(&translationEngine, "translation", "", "Translation Engine UUID")
	rootCmd.Flags().StringVarP(&wsServerAddr, "websocket", "w", "", "WebSocket server address with port (e.g., 172.24.207.13:8080)")
	rootCmd.Flags().StringVar(&logLevel, "log-level", "info", "Log level (debug, info, warn, error)")
	rootCmd.Flags().StringVar(&spoofTrunk, "trunk", "", "SIP trunk identifier for ADDI_SPOOF_TRUNK (required)")

	// Mark required flags
	rootCmd.MarkFlagRequired("server")
	rootCmd.MarkFlagRequired("from")
	rootCmd.MarkFlagRequired("to")
	rootCmd.MarkFlagRequired("audio")
	rootCmd.MarkFlagRequired("asr")
	rootCmd.MarkFlagRequired("tts")
	rootCmd.MarkFlagRequired("translation")
	rootCmd.MarkFlagRequired("websocket")
	rootCmd.MarkFlagRequired("trunk")
}

// initLogger initializes the logger with the specified level
func initLogger(level string) zerolog.Logger {
	// Set global log level based on string input
	switch strings.ToLower(level) {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn", "warning":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
		fmt.Printf("Unknown log level '%s', defaulting to 'info'\n", level)
	}

	// Configure zerolog to put timestamp first
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.TimestampFieldName = "timestamp"

	// Create a custom console writer for better formatting
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "15:04:05.000",
		FormatLevel: func(i interface{}) string {
			return fmt.Sprintf("| %-5s |", strings.ToUpper(fmt.Sprintf("%s", i)))
		},
	}

	// Create logger with custom console output
	return zerolog.New(output).With().Timestamp().Logger()
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// setupSignalHandler sets up graceful shutdown on SIGINT/SIGTERM
func setupSignalHandler() {
	c := make(chan os.Signal, 1)
	// Handle more signal types for better coverage
	signal.Notify(c,
		os.Interrupt,    // Ctrl+C (SIGINT)
		syscall.SIGTERM, // Termination request
		syscall.SIGHUP,  // Terminal closed/hangup
		syscall.SIGQUIT, // Ctrl+\ (quit with core dump)
		syscall.SIGTSTP, // Ctrl+Z (suspend) - we'll handle this specially
	)
	go handleSignal(c)
}

// handleSignal processes shutdown signals for graceful termination
func handleSignal(c chan os.Signal) {
	sig := <-c
	fmt.Printf("Received signal %v - initiating graceful shutdown...\n", sig)

	// Terminate active call
	if activeDialog != nil {
		terminateActiveCall()
	}

	// Cancel main context
	if activeCancel != nil {
		activeCancel()
	}

	// Wait for background tasks with timeout
	waitForBackgroundTasks()

	fmt.Println("Graceful shutdown complete")
	os.Exit(0)
}

// terminateActiveCall sends BYE to terminate the active SIP dialog
func terminateActiveCall() {
	fmt.Println("Sending BYE to terminate active call...")
	byeCtx, byeCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer byeCancel()

	if err := activeDialog.Bye(byeCtx); err != nil {
		fmt.Printf("BYE failed: %v (server may have already terminated)\n", err)
	} else {
		fmt.Println("BYE sent successfully")
	}
	activeDialog.Close()
	activeDialog = nil
}

// waitForBackgroundTasks waits for all background tasks to complete with timeout
func waitForBackgroundTasks() {
	if activeClient != nil {
		fmt.Println("Waiting for background tasks to complete...")

		done := make(chan struct{})
		go func() {
			activeClient.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			fmt.Println("Background tasks completed")
		case <-time.After(5 * time.Second):
			fmt.Println("Background tasks timed out after 5 seconds")
		}
	}
}

// SIPClient represents our SIP client with proper dialog management
type SIPClient struct {
	ua     *sipgo.UserAgent
	client *sipgo.Client
	log    *zerolog.Logger
	wg     sync.WaitGroup
}

// createSIPClient initializes a new SIP client following ADDI patterns
func createSIPClient(log *zerolog.Logger) (*SIPClient, error) {
	// Create User Agent
	ua, err := sipgo.NewUA()

	if err != nil {
		return nil, fmt.Errorf("failed to create user agent: %w", err)
	}

	// Create SIP client
	client, err := sipgo.NewClient(ua)
	if err != nil {
		ua.Close()
		return nil, fmt.Errorf("failed to create SIP client: %w", err)
	}

	return &SIPClient{
		ua:     ua,
		client: client,
		log:    log,
	}, nil
}

// Close properly shuts down the SIP client
func (c *SIPClient) Close() {
	if c.client != nil {
		c.client.Close()
	}
	if c.ua != nil {
		c.ua.Close()
	}
}

// convertWAVToPCMU converts a WAV file to PCMU (G.711) format
func convertWAVToPCMU(filename string, log *zerolog.Logger) ([]byte, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open audio file: %w", err)
	}
	defer f.Close()

	// Decode WAV file
	decoder := wav.NewDecoder(f)
	buf, err := decoder.FullPCMBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to decode WAV file: %w", err)
	}

	// Validate audio format - following ADDI's audio requirements
	if decoder.SampleRate != 8000 {
		return nil, fmt.Errorf("unsupported sample rate %d Hz, only 8000Hz supported", decoder.SampleRate)
	}
	if decoder.NumChans != 1 {
		return nil, fmt.Errorf("unsupported channel count %d, only mono audio supported", decoder.NumChans)
	}
	if decoder.BitDepth != 16 {
		return nil, fmt.Errorf("unsupported bit depth %d, only 16-bit supported", decoder.BitDepth)
	}

	log.Info().
		Int("sampleRate", int(decoder.SampleRate)).
		Int("channels", int(decoder.NumChans)).
		Int("bitDepth", int(decoder.BitDepth)).
		Int("samples", len(buf.Data)).
		Msg("Audio file loaded successfully")

	// Convert to PCMU (G.711 μ-law) - following ADDI patterns
	playPCM := make([]byte, len(buf.Data)*2)
	for i, sample := range buf.Data {
		// Convert to 16-bit PCM bytes (little endian)
		s16 := uint16(int16(clampSample(sample)))
		playPCM[i*2] = byte(s16)
		playPCM[i*2+1] = byte(s16 >> 8)
	}

	// Encode to G.711 μ-law
	pcmu := g711.EncodeUlaw(playPCM)
	log.Info().Int("pcmuBytes", len(pcmu)).Msg("Audio converted to PCMU format")
	return pcmu, nil
}

// streamAudioAsync starts audio streaming in a background goroutine
func streamAudioAsync(ctx context.Context, msess *media.MediaSession, audioData []byte, duration int, log *zerolog.Logger) <-chan error {
	audioComplete := make(chan error, 1)
	go func() {
		err := streamAudioWithContext(ctx, msess, audioData, duration, log)
		audioComplete <- err
	}()
	return audioComplete
}

// waitForUserInput waits for user to press ENTER
func waitForUserInput() <-chan bool {
	userInput := make(chan bool, 1)
	go func() {
		var input string
		fmt.Scanln(&input) // Wait for user to press Enter
		userInput <- true
	}()
	return userInput
}

// handleWebSocketConnection establishes WebSocket connection and starts collection
func handleWebSocketConnection(
	ctx context.Context,
	client *SIPClient,
	wsServerAddr string,
	dialog *sipgo.DialogClientSession,
	transactionID string,
	callParams CallParameters,
	callMeta CallMetadata,
	log *zerolog.Logger,
) (*websocket.Conn, error) {

	// Get transaction ID from response or generate one
	if addiTxnIDHdr := dialog.InviteResponse.GetHeader("ADDI-TRANSACTION-ID"); addiTxnIDHdr != nil {
		transactionID = addiTxnIDHdr.Value()
		log.Info().Str("transactionID", transactionID).Msg("Using ADDI-TRANSACTION-ID from SIP response")
	} else {
		if transactionID == "" {
			log.Error().Msg("No ADDI-TRANSACTION-ID found in response and no transaction ID provided")
			return nil, fmt.Errorf("no ADDI-TRANSACTION-ID found in response and no transaction ID provided")
		}
	}

	// Update call metadata with actual transaction ID
	callMeta.TransactionID = transactionID

	// Connect to WebSocket
	wsURI := fmt.Sprintf("ws://%s/live/%s/ws", wsServerAddr, transactionID)
	log.Info().Str("wsURI", wsURI).Msg("Connecting to WebSocket")

	wsConn, _, err := websocket.DefaultDialer.Dial(wsURI, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to WebSocket")
		return nil, err
	}

	log.Info().Msg("WebSocket connection established")

	// Start WebSocket collection in background
	client.wg.Add(1)
	go func() {
		defer client.wg.Done()
		streamAndCollectWebSocket(ctx, wsConn, transactionID, callParams, callMeta, log)
	}()

	return wsConn, nil
}

// makeCall performs the SIP call using proper dialog management
func makeCall(
	client *SIPClient,
	serverAddr, fromUser, toUser string,
	audioData []byte,
	duration int,
	asrEngine, ttsEngine, translationEngine, wsServerAddr string,
	log *zerolog.Logger,
) error {
	// Set as active client for signal handling
	activeClient = client
	defer func() { activeClient = nil }()

	// Create cancellable context for signal handling
	ctx, cancel := context.WithCancel(context.Background())
	activeCancel = cancel
	defer func() {
		activeCancel = nil
		cancel()
	}()

	// Parse server address
	host, port, err := net.SplitHostPort(serverAddr)
	if err != nil {
		return fmt.Errorf("invalid server address %s: %w", serverAddr, err)
	}

	// Create recipient URI
	recipientURI := sip.Uri{
		User: toUser,
		Host: host,
		Port: parsePort(port),
	}

	// Get local IP address
	localIP, err := getLocalIP()
	if err != nil {
		return fmt.Errorf("failed to get local IP: %w", err)
	}

	// Create contact header
	contactHDR := sip.ContactHeader{
		Address: sip.Uri{
			User: fromUser,
			Host: localIP.String(),
		},
	}

	// Create from header with proper tag
	fromHDR := &sip.FromHeader{
		Address: sip.Uri{
			User: fromUser,
			Host: localIP.String(),
		},
	}
	fromHDR.Params = make(sip.HeaderParams)
	fromHDR.Params.Add("tag", sip.GenerateTagN(16))

	addiModelHDR := sip.NewHeader("ADDI-Model", fmt.Sprintf("%s,%s,%s", asrEngine, ttsEngine, translationEngine))

	// Create content type header
	contentHDR := sip.NewHeader("Content-Type", "application/sdp")

	// Create User-Agent header with ADDI_SPOOF_TRUNK value
	userAgent := fmt.Sprintf("ADDI_SPOOF_TRUNK:%s", spoofTrunk)
	uaHDR := sip.NewHeader("User-Agent", userAgent)

	dialogCli := sipgo.NewDialogClient(client.client, contactHDR)

	// Create media session
	msess, err := createMediaSession(localIP, log)
	if err != nil {
		return fmt.Errorf("failed to create media session: %w", err)
	}
	defer func() {
		msess.Close()
		log.Info().Msg("Media session closed")
	}()

	// Generate SDP offer
	sdpOffer := generateSDPOffer(localIP, msess.Laddr.Port)
	log.Info().
		Str("from", fromUser).
		Str("to", toUser).
		Str("server", serverAddr).
		Str("localIP", localIP.String()).
		Int("rtpPort", msess.Laddr.Port).
		Msg("Starting INVITE")

	// Send INVITE
	dialog, err := dialogCli.Invite(ctx, recipientURI, []byte(sdpOffer), fromHDR, contentHDR, uaHDR, addiModelHDR)
	if err != nil {
		return fmt.Errorf("INVITE failed: %w", err)
	}

	// Store dialog globally for signal handling
	activeDialog = dialog
	defer func() {
		activeDialog = nil
	}()

	// Wait for answer with timeout
	answerCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err = dialog.WaitAnswer(answerCtx, sipgo.AnswerOptions{})
	if err != nil {
		return fmt.Errorf("call not answered: %w", err)
	}

	// Handle SIP error responses
	if dialog.InviteResponse.StatusCode >= 300 {
		log.Error().
			Any("status", dialog.InviteResponse.StatusCode).
			Str("reason", dialog.InviteResponse.Reason).
			Msg("Call rejected by server")
		return fmt.Errorf("call rejected with status %d", dialog.InviteResponse.StatusCode)
	}

	log.Info().
		Int("statusCode", int(dialog.InviteResponse.StatusCode)).
		Str("reason", dialog.InviteResponse.Reason).
		Msg("Call answered")

	// Send ACK to confirm the dialog
	log.Debug().Msg("Sending ACK to confirm dialog")
	ackCtx, ackCancel := context.WithTimeout(ctx, 5*time.Second)
	defer ackCancel()
	if err := dialog.Ack(ackCtx); err != nil {
		return fmt.Errorf("failed to send ACK: %w", err)
	}
	log.Debug().Msg("ACK sent successfully - dialog confirmed")

	// Setup remote SDP
	if err = msess.RemoteSDP(dialog.InviteResponse.Body()); err != nil {
		return fmt.Errorf("failed to process remote SDP: %w", err)
	}
	log.Info().
		Str("remoteAddr", msess.Raddr.String()).
		Msg("Media session established")

	// Prepare call parameters and metadata
	callParams := CallParameters{
		ServerAddr:        serverAddr,
		FromUser:          fromUser,
		ToUser:            toUser,
		AudioFile:         audioFile,
		Duration:          duration,
		ASREngine:         asrEngine,
		TTSEngine:         ttsEngine,
		TranslationEngine: translationEngine,
		WSServerAddr:      wsServerAddr,
		SIPTrunk:          spoofTrunk,
	}

	callMeta := CallMetadata{
		TransactionID: "",
		StartTime:     time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		LocalIP:       localIP.String(),
	}

	// Connect to WebSocket and start collection
	wsConn, err := handleWebSocketConnection(ctx, client, wsServerAddr, dialog, "", callParams, callMeta, log)
	if err != nil {
		log.Error().Err(err).Msg("WebSocket connection failed - terminating call")

		// Send BYE immediately on WebSocket failure
		log.Info().Msg("Sending BYE due to WebSocket connection failure")
		byeCtx, byeCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer byeCancel()

		if byeErr := dialog.Bye(byeCtx); byeErr != nil {
			log.Warn().Err(byeErr).Msg("BYE failed after WebSocket connection failure")
		} else {
			log.Info().Msg("BYE sent successfully after WebSocket failure")
		}

		dialog.Close()
		// Clear global state before returning
		activeDialog = nil
		return fmt.Errorf("call terminated due to WebSocket connection failure: %w", err)
	}

	if wsConn != nil {
		defer wsConn.Close()
	}

	// Start audio streaming in background
	log.Info().Int("duration", duration).Msg("Starting audio stream")
	audioComplete := streamAudioAsync(ctx, msess, audioData, duration, log)

	log.Info().Msg("Audio streaming in progress..")
	log.Info().Msg("Please ENTER to hang up early or wait for completion")

	userInput := waitForUserInput()

	// Wait for call completion
	callCompleted := false
	select {
	case err := <-audioComplete:
		if err != nil {
			log.Error().Err(err).Msg("Audio streaming failed")
			return fmt.Errorf("audio streaming failed: %w", err)
		}
		log.Info().Msg("Audio streaming completed")
		callCompleted = true
	case <-userInput:
		log.Info().Msg("User requested early hangup")
		callCompleted = true
	case <-ctx.Done():
		log.Info().Msg("Call interrupted by signal - graceful shutdown initiated")
		// Don't return here, proceed to cleanup
	}

	// Cancel context to stop all background operations
	cancel()

	// Send BYE if call completed normally (not interrupted by signal)
	if callCompleted {
		log.Info().Msg("Sending BYE to terminate call")
		time.Sleep(100 * time.Millisecond) // Ensure RTP stream is processed

		// Use a fresh context for BYE since main context might be cancelled
		byeCtx, byeCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer byeCancel()

		if err := dialog.Bye(byeCtx); err != nil {
			// Handle specific SIP error codes
			if sipErr, ok := err.(*sipgo.ErrDialogResponse); ok {
				if sipErr.Res.StatusCode == 481 {
					log.Info().Msg("Call already terminated by server")
				} else {
					log.Warn().Err(err).Any("code", sipErr.Res.StatusCode).Msg("BYE failed")
				}
			} else {
				log.Warn().Err(err).Msg("BYE failed")
			}
		} else {
			log.Info().Msg("BYE sent successfully")
		}
	}

	// Wait briefly for WebSocket collection to finish
	// The server closes WebSocket after BYE, so collection should complete quickly
	if wsConn != nil {
		log.Info().Msg("Waiting for WebSocket collection to finish...")

		// Create a channel to signal when WaitGroup is done
		done := make(chan struct{})
		go func() {
			client.wg.Wait()
			close(done)
		}()

		// Wait with short timeout since server closes WebSocket after BYE
		select {
		case <-done:
			log.Info().Msg("WebSocket collection completed")
		case <-time.After(2 * time.Second):
			log.Info().Msg("WebSocket collection wait completed (server closed connection after BYE)")
		}
	}

	// Close dialog resources
	dialog.Close()
	return nil
}

// createMediaSession creates a new media session following ADDI patterns
func createMediaSession(localIP net.IP, log *zerolog.Logger) (*media.MediaSession, error) {
	// Create media session with automatic port allocation
	msess, err := media.NewMediaSession(&net.UDPAddr{IP: localIP, Port: 0})
	if err != nil {
		return nil, fmt.Errorf("failed to create media session: %w", err)
	}

	log.Info().
		Str("localAddr", msess.Laddr.String()).
		Msg("Media session created")
	return msess, nil
}

// generateSDPOffer creates SDP offer following ADDI patterns
func generateSDPOffer(localIP net.IP, rtpPort int) string {
	return fmt.Sprintf(`v=0
o=- %d %d IN IP4 %s
s=ADDI Single SIP Client
c=IN IP4 %s
t=0 0
m=audio %d RTP/AVP 0
a=rtpmap:0 PCMU/8000
a=sendrecv
`,
		time.Now().Unix(), // Session ID
		time.Now().Unix(), // Session Version
		localIP.String(),
		localIP.String(),
		rtpPort,
	)
}

// streamAudioWithContext streams PCMU audio data via RTP with context cancellation support
func streamAudioWithContext(ctx context.Context, msess *media.MediaSession, pcmuData []byte, duration int, log *zerolog.Logger) error {
	const (
		frameSize   = 160 // 20ms frames at 8000Hz (160 samples)
		frameTimeMs = 20  // 20 milliseconds per frame
		payloadType = 0   // PCMU payload type
	)

	// Calculate total frames and validate duration
	totalFrames := len(pcmuData) / frameSize
	audioDurationSec := totalFrames * frameTimeMs / 1000

	if audioDurationSec < duration {
		log.Info().
			Int("audioDuration", audioDurationSec).
			Int("requestedDuration", duration).
			Msg("Audio will play once, then silence until call duration")
	} else if audioDurationSec > duration {
		log.Info().
			Int("audioDuration", audioDurationSec).
			Int("requestedDuration", duration).
			Msg("Audio will be truncated to call duration")
	}

	log.Info().
		Int("totalFrames", totalFrames).
		Int("audioDurationSec", audioDurationSec).
		Int("frameSize", frameSize).
		Msg("Starting RTP stream")

	// Generate random sequence number to prevent duplicate detection
	randSeq, err := generateRandomSequence()
	if err != nil {
		log.Warn().Err(err).Msg("Failed to generate random sequence, using timestamp")
		randSeq = uint16(time.Now().UnixNano() & 0xFFFF)
	}

	// RTP packet setup
	packet := &rtp.Packet{
		Header: rtp.Header{
			Version:        2,
			PayloadType:    payloadType,
			SequenceNumber: randSeq, // Random start to prevent duplicates
			Timestamp:      0,
			SSRC:           0x12345678, // Fixed SSRC for this session
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(time.Duration(duration) * time.Second)
	frameCount := 0
	ticker := time.NewTicker(frameTimeMs * time.Millisecond)
	defer ticker.Stop()

	for time.Now().Before(endTime) {
		select {
		case <-ctx.Done():
			log.Info().Msg("Audio streaming cancelled by signal")
			return nil
		case <-ticker.C:
			// Calculate audio position
			var payload []byte
			if frameCount < totalFrames {
				start := frameCount * frameSize
				end := start + frameSize
				if end > len(pcmuData) {
					end = len(pcmuData)
				}
				payload = pcmuData[start:end]
			} else {
				// Send silence after audio finishes
				payload = make([]byte, frameSize)
				for i := range payload {
					payload[i] = 0xFF // PCMU silence
				}
			}

			// Create RTP packet
			packet.Payload = payload
			packet.Header.SequenceNumber = uint16(frameCount+1) + randSeq
			packet.Header.Timestamp = uint32(frameCount * frameSize)

			// Send RTP packet
			if err := msess.WriteRTP(packet); err != nil {
				log.Error().Err(err).Int("frame", frameCount).Msg("Failed to send RTP packet")
				continue
			}

			frameCount++
			if frameCount%(5*1000/frameTimeMs) == 0 {
				elapsed := time.Since(startTime).Seconds()
				remaining := int(time.Until(endTime).Seconds())
				log.Info().
					Int("frame", frameCount).
					Float64("elapsed", elapsed).
					Int("remaining", remaining).
					Msg("Audio streaming progress")
			}
		default:
			// Check context cancellation more frequently
			select {
			case <-ctx.Done():
				log.Info().Msg("Audio streaming cancelled by signal")
				return nil
			default:
				time.Sleep(time.Millisecond)
			}
		}
	}

	log.Info().
		Int("totalFramesSent", frameCount).
		Float64("duration", time.Since(startTime).Seconds()).
		Msg("Audio streaming completed")
	return nil
}

// getLocalIP returns the local IP address for SIP communication
func getLocalIP() (net.IP, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP, nil
}

// parsePort converts string port to int, returns 5060 as default
func parsePort(portStr string) int {
	if portStr == "" {
		return 5060
	}
	var port int
	fmt.Sscanf(portStr, "%d", &port)
	if port == 0 {
		return 5060
	}
	return port
}

// clampSample clamps audio sample to int16 range
func clampSample(s int) int {
	if s > 32767 {
		return 32767
	}
	if s < -32768 {
		return -32768
	}
	return s
}

// generateRandomSequence creates random RTP sequence number
func generateRandomSequence() (uint16, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(65536))
	if err != nil {
		return 0, err
	}
	return uint16(n.Int64()), nil
}

// WebSocketMessage represents a WebSocket message for NDJSON stream collection
type WebSocketMessage struct {
	Timestamp string `json:"timestamp"`
	Message   string `json:"message"`
}

// CallParameters represents the runtime parameters used for the SIP call
type CallParameters struct {
	ServerAddr        string `json:"sip_server"`
	FromUser          string `json:"from"`
	ToUser            string `json:"to"`
	AudioFile         string `json:"audio_file"`
	Duration          int    `json:"duration"`
	ASREngine         string `json:"asr_engine"`
	TTSEngine         string `json:"tts_engine"`
	TranslationEngine string `json:"translation_engine"`
	WSServerAddr      string `json:"ws_server"`
	SIPTrunk          string `json:"sip_trunk"`
}

// CallMetadata represents metadata about the call session
type CallMetadata struct {
	TransactionID string `json:"transaction_id"`
	StartTime     string `json:"start_time"`
	LocalIP       string `json:"local_ip"`
}

// WebSocketStreamHandler manages WebSocket communication with NDJSON stream collection
type WebSocketStreamHandler struct {
	conn          *websocket.Conn
	transactionID string
	outputFile    *os.File
	encoder       *json.Encoder
	messages      chan WebSocketMessage
	done          chan struct{}
	log           *zerolog.Logger
	filename      string
	mu            *sync.Mutex
	messageCount  int
	callParams    CallParameters
	callMeta      CallMetadata
}

// readMessages reads messages from WebSocket connection for stream collection
func (h *WebSocketStreamHandler) readMessages(ctx context.Context) {
	defer close(h.messages)
	defer close(h.done)

	type readResult struct {
		messageType int
		message     []byte
		err         error
	}
	readChan := make(chan readResult, 1)

	// Goroutine to perform the blocking ReadMessage call
	go func() {
		for {
			messageType, message, err := h.conn.ReadMessage()
			select {
			case readChan <- readResult{messageType, message, err}:
				if err != nil {
					return // Exit inner goroutine on error
				}
			case <-ctx.Done():
				// Context cancelled while trying to send result, exit inner goroutine
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			h.log.Info().Msg("WebSocket reader cancelled by context")
			return
		case result := <-readChan:
			if result.err != nil {
				// Handle error from ReadMessage
				if websocket.IsCloseError(result.err, websocket.CloseNoStatusReceived, websocket.CloseAbnormalClosure) {
					h.log.Info().Msg("WebSocket closed by server (expected after BYE)")
				} else if websocket.IsUnexpectedCloseError(result.err, websocket.CloseGoingAway) {
					h.log.Warn().Err(result.err).Msg("WebSocket connection closed unexpectedly")
				} else {
					h.log.Debug().Err(result.err).Msg("WebSocket read error")
				}
				return
			}

			if result.messageType == websocket.TextMessage {
				wsMsg := WebSocketMessage{
					Timestamp: time.Now().UTC().Format(time.RFC3339),
					Message:   string(result.message),
				}

				select {
				case h.messages <- wsMsg:
					if h.log.GetLevel() == zerolog.DebugLevel {
						h.log.Debug().Str("message", string(result.message)).Msg("WebSocket message received")
					}
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

// streamCollectMessages collects messages and writes them immediately to NDJSON
func (h *WebSocketStreamHandler) streamCollectMessages(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			h.log.Info().Msg("WebSocket stream collection cancelled by context")
			return
		case msg, ok := <-h.messages:
			if !ok {
				// Channel closed by reader - we're done
				h.log.Info().Msg("WebSocket message channel closed")
				return
			}

			// Create message entry with all attributes preserved, including call metadata
			messageEntry := map[string]interface{}{
				"type":            "websocket_message",
				"timestamp":       msg.Timestamp,
				"transaction_id":  h.transactionID,
				"message":         msg.Message,
				"sequence":        h.messageCount + 1,
				"call_parameters": h.callParams,
				"call_metadata":   h.callMeta,
			}

			// Try to parse message as JSON to preserve structure
			var parsedMessage interface{}
			if err := json.Unmarshal([]byte(msg.Message), &parsedMessage); err == nil {
				messageEntry["parsed_message"] = parsedMessage
			}

			// Write message to NDJSON file immediately (stream collection)
			h.mu.Lock()
			if err := h.encoder.Encode(messageEntry); err != nil {
				h.log.Error().Err(err).Msg("Failed to write message to NDJSON stream")
			} else {
				h.messageCount++
				// Flush to ensure data is written immediately
				if err := h.outputFile.Sync(); err != nil {
					h.log.Warn().Err(err).Msg("Failed to sync NDJSON file")
				}
			}
			h.mu.Unlock()

			// Log at appropriate level
			h.log.Info().
				Str("timestamp", msg.Timestamp).
				Int("msgLength", len(msg.Message)).
				Int("sequence", h.messageCount).
				Msg("WebSocket message written to NDJSON stream")

			// Also log the full message content at debug level
			h.log.Debug().
				Str("messageContent", msg.Message).
				Msg("WebSocket message content")
		}
	}
}

// finishCollection ensures final data sync and logs completion

// streamAndCollectWebSocket handles WebSocket streaming and collection
func streamAndCollectWebSocket(
	ctx context.Context,
	wsConn *websocket.Conn,
	transactionID string,
	callParams CallParameters,
	callMeta CallMetadata,
	log *zerolog.Logger,
) {
	log.Info().Msg("Starting WebSocket streaming and collection")

	// Create NDJSON output file
	filename := fmt.Sprintf("%s.ndjson", transactionID)
	outputFile, err := os.Create(filename)
	if err != nil {
		log.Error().Err(err).Str("filename", filename).Msg("Failed to create NDJSON output file")
		return
	}
	defer outputFile.Close()

	// Create encoder for NDJSON output
	encoder := json.NewEncoder(outputFile)

	log.Info().Str("filename", filename).Msg("NDJSON stream collection started")

	// Create WebSocket handler for stream collection
	handler := &WebSocketStreamHandler{
		conn:          wsConn,
		transactionID: transactionID,
		outputFile:    outputFile,
		encoder:       encoder,
		messages:      make(chan WebSocketMessage, 100),
		done:          make(chan struct{}),
		log:           log,
		filename:      filename,
		mu:            &sync.Mutex{},
		callParams:    callParams,
		callMeta:      callMeta,
	}

	// Start message reader
	go handler.readMessages(ctx)

	// Stream collect messages until done or context cancelled
	handler.streamCollectMessages(ctx)

	// Final sync to ensure all data is written
	if err := outputFile.Sync(); err != nil {
		log.Warn().Err(err).Msg("Failed to sync NDJSON file at completion")
	}

	log.Info().
		Int("messageCount", handler.messageCount).
		Str("filename", filename).
		Str("transactionID", transactionID).
		Msg("Successfully completed NDJSON stream collection")
}
