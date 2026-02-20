package XServer

import (
	"Translator/RBAC"
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	"Translator/XSERVICE/GCPSecretManager"
	"Translator/XSERVICE/TOOLS"
	XSCRIPT "Translator/XSERVICE/TRANSCRIPTION"
	"bufio"
	"context"
	"crypto/md5"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	client "github.com/deepgram/deepgram-go-sdk/pkg/client/live"
	"github.com/emiago/media"
	"github.com/emiago/media/sdp"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	contentTypeHeaderSDP = sip.ContentTypeHeader("application/sdp")

	Tables *CONFIG.XTables

	Transactions = map[string]*CONFIG.Transaction{}
	Transcripts  = map[string]*XSCRIPT.XTranscript{}
	Bridges      = map[string]*Bridge{}

	WebMaps = map[string]CONFIG.WebMap{}

	vm_host string = "unknown-host"

	xxxCalls = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "xlate_calls_total",
		Help: "The total number of calls received",
	}, []string{"vm_host_name"})

	xxxLangRequest = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "xlate_language_request_total",
		Help: "The total number of times a language was called for with Addi",
	},
		[]string{"language", "vm_host_name"},
	)

	xxxLangDial = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "xlate_language_dial_total",
		Help: "The total number of times a language was dialed for",
	},
		[]string{"language", "vm_host_name"},
	)
)

type TranslationServer struct {
	Config          CONFIG.AppConfig
	ConfigAddress   string
	IsDebug         bool
	IsSecretManager bool
	IsLog           bool
	IsRBAC          bool

	db DB.DBInterface

	RBACHandler *RBAC.RBACController

	Calls map[string]*XServerDialog

	LiveServer   *XLiveServer
	SIPUserAgent *sipgo.UserAgent
	SIPServer    *sipgo.Server
	SIPClient    *sipgo.Client

	Validate      *validator.Validate
	ValidateTrans ut.Translator

	BEEP []byte

	RES *embed.FS

	LogFile CONFIG.LogFileConfig

	metricsCollector                 *MetricsCollector
	systemLoadMetricsCollectorTicker *time.Ticker
	networkMetricsCollector          *NetworkMetricsCollector
	vmHost                           string
}

func generateMD5Hash(ip string) string {
	h := md5.New()
	h.Write([]byte(ip))
	return hex.EncodeToString(h.Sum(nil))
}

func createServerHashFileWithPath(ip string, exePathFunc func() (string, error)) error {
	exePath, err := exePathFunc()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	hashFilePath := filepath.Join(filepath.Dir(exePath), ".server_hash")
	err = os.WriteFile(hashFilePath, []byte(ip), 0644)
	if err != nil {
		return fmt.Errorf("failed to write server hash file: %w", err)
	}
	return nil
}

func createServerHashFile(ip string) error {
	return createServerHashFileWithPath(ip, os.Executable)
}

func initializeVMHost() {
	vm_host = getVMHost()
	log.Info().Str("vm_host_name", vm_host).Msg("VM host labels applied to all metrics")
}

func GetLocalIPv4Address() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err // Or log the error: log.Println("Error getting network interfaces:", err)
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue // Skip down interfaces and loopback interfaces
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue // Or log the error: log.Printf("Error getting addresses for interface %s: %v", iface.Name, err)
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip = ip.To4()
			if ip != nil {
				return ip.String(), nil
			}
		}
	}
	return "", nil
}

func GetExternalIPAddress() (string, error) {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	ipBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	ip := string(ipBytes)
	return ip, nil
}

func (s *TranslationServer) parseSecretManagerContent(content string) error {
	// Parse key=value pairs from secret content
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	configMap := make(map[string]string)

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value format
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid format at line %d: %s", lineNum, line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if key == "" {
			return fmt.Errorf("empty key at line %d: %s", lineNum, line)
		}

		if !s.IsSecretManager && slices.Contains(secretKeys, key) {
			continue
		}

		// Set environment variable
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set environment variable %s: %v", key, err)
		}

		configMap[key] = value
		log.Info().Str("key", key).Msg("Successfully set environment variable from Secret Manager")
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading secret content: %v", err)
	}

	// Map the secret values to the Config struct
	if err := s.mapSecretToConfig(configMap); err != nil {
		return fmt.Errorf("failed to map secret to config: %v", err)
	}

	return nil
}

func (s *TranslationServer) mapSecretToConfig(configMap map[string]string) error {
	// Map environment variables to Config struct fields
	if val, exists := configMap["USE_DB"]; exists {
		s.Config.UseDB = val == "true"
	}

	if val, exists := configMap["DB_IP"]; exists {
		s.Config.DBIP = val
	}

	if val, exists := configMap["DB_PORT"]; exists {
		s.Config.DBPort = val
	}

	if val, exists := configMap["DB_USER"]; exists {
		s.Config.DBUser = val
	}

	if val, exists := configMap["DB_PASS"]; exists {
		s.Config.DBPass = val
	}

	if val, exists := configMap["DB_SCHEMA"]; exists {
		s.Config.DBSchema = val
	}

	if val, exists := configMap["MASK_IP_ADDRESS"]; exists {
		s.Config.MaskIPAddress = val
	}

	if val, exists := configMap["LOCAL_IP_ADDRESS"]; exists {
		s.Config.LocalIPAddress = val
	}

	if val, exists := configMap["LOCAL_PORT"]; exists {
		if port, err := strconv.Atoi(val); err == nil {
			s.Config.LocalPort = port
		} else {
			log.Warn().Str("key", "LOCAL_PORT").Str("value", val).Msg("Failed to parse integer value, using default")
		}
	}

	if val, exists := configMap["LISTEN_IP_ADDRESS"]; exists {
		s.Config.ListenIPAddress = val
	}

	// Map PubSub configuration
	if val, exists := configMap["PUBSUB_PROVIDER"]; exists {
		s.Config.PubSub.Provider = val
	}

	if val, exists := configMap["PUBSUB_PROJECT_ID"]; exists {
		s.Config.PubSub.ProjectID = val
	}

	if val, exists := configMap["PUBSUB_TOPIC_PREFIX"]; exists {
		s.Config.PubSub.TopicPrefix = val
	}

	if val, exists := configMap["PUBSUB_SUBSCRIPTION_PREFIX"]; exists {
		s.Config.PubSub.SubscriptionPrefix = val
	}

	if val, exists := configMap["PUBSUB_MAX_RETRIES"]; exists {
		if maxRetries, err := strconv.Atoi(val); err == nil {
			s.Config.PubSub.MaxRetries = maxRetries
		} else {
			log.Warn().Str("key", "PUBSUB_MAX_RETRIES").Str("value", val).Msg("Failed to parse integer value, using default")
		}
	}

	if val, exists := configMap["PUBSUB_RETRY_DELAY_SECONDS"]; exists {
		if retryDelay, err := strconv.Atoi(val); err == nil {
			s.Config.PubSub.RetryDelaySeconds = retryDelay
		} else {
			log.Warn().Str("key", "PUBSUB_RETRY_DELAY_SECONDS").Str("value", val).Msg("Failed to parse integer value, using default")
		}
	}

	if val, exists := configMap["PUBSUB_RECEIVE_TIMEOUT_SECONDS"]; exists {
		if receiveTimeout, err := strconv.Atoi(val); err == nil {
			s.Config.PubSub.ReceiveTimeoutSeconds = receiveTimeout
		} else {
			log.Warn().Str("key", "PUBSUB_RECEIVE_TIMEOUT_SECONDS").Str("value", val).Msg("Failed to parse integer value, using default")
		}
	}

	if val, exists := configMap["PUBSUB_MAX_CONCURRENT_HANDLERS"]; exists {
		if maxConcurrent, err := strconv.Atoi(val); err == nil {
			s.Config.PubSub.MaxConcurrentHandlers = maxConcurrent
		} else {
			log.Warn().Str("key", "PUBSUB_MAX_CONCURRENT_HANDLERS").Str("value", val).Msg("Failed to parse integer value, using default")
		}
	}

	return nil
}

// MakeConfig returns error for testability
func (s *TranslationServer) MakeConfig() error {
	configFile, err := s.readConfigFile()
	if err != nil {
		return err
	}

	basicConfig, err := s.parseBasicConfig(configFile)
	if err != nil {
		return err
	}

	if s.IsDebug {
		return s.setupDebugConfig()
	}

	if basicConfig.UseSecretMgr {
		return s.setupSecretManagerConfig()
	}

	return s.setupConfigFileConfig(basicConfig, configFile)
}

// readConfigFile reads the configuration file
func (s *TranslationServer) readConfigFile() ([]byte, error) {
	configFile, err := ioutil.ReadFile(s.ConfigAddress)
	if err != nil {
		log.Error().Msgf("Error reading config file: %v", err)
		return nil, fmt.Errorf("error reading config file: %w", err)
	}
	return configFile, nil
}

// parseBasicConfig parses the config file content
func (s *TranslationServer) parseBasicConfig(configFile []byte) (CONFIG.AppConfig, error) {
	var basicConfig CONFIG.AppConfig
	err := json.Unmarshal(configFile, &basicConfig)
	if err != nil {
		log.Error().Msgf("Error parsing config file: %v", err)
		return CONFIG.AppConfig{}, fmt.Errorf("error parsing config file: %w", err)
	}
	return basicConfig, nil
}

// setupConfigFileConfig loads configuration from config.json
func (s *TranslationServer) setupConfigFileConfig(basicConfig CONFIG.AppConfig, configFile []byte) error {
	s.Config = basicConfig
	log.Info().Msg("Configuration file loaded successfully:")
	log.Info().Str("localAddress", s.Config.LocalIPAddress).
		Str("externalAddress", s.Config.MaskIPAddress).
		Msg("Using config.json for all configuration")

	if s.IsLog {
		err := json.Unmarshal(configFile, &s.LogFile)
		if err != nil {
			log.Error().Msgf("Error parsing config file: %v", err)
			return fmt.Errorf("error parsing config file: %w", err)
		}
	}

	return nil
}

// setupDebugConfig configures debug mode settings
func (s *TranslationServer) setupDebugConfig() error {
	localAddress, _ := GetLocalIPv4Address()
	externalAddress, _ := GetExternalIPAddress()

	if len(localAddress) >= 4 && localAddress[0:4] == "172." {
		log.Info().Msg(fmt.Sprintf("Debug Mode: Setting externalAddress %s to localAddress %s", externalAddress, localAddress))
		externalAddress = localAddress
	}

	log.Info().Str("localAddress", localAddress).
		Str("externalAddress", externalAddress).
		Msg("Debug Mode: Using Hardcoded Configuration")

	s.Config = CONFIG.AppConfig{
		UseSecretMgr:    false,
		MaskIPAddress:   externalAddress,
		LocalIPAddress:  localAddress,
		LocalPort:       5060,
		ListenIPAddress: "0.0.0.0",
		GCPProjectID:    "addi-dev-2cf1",
		SecretName:      "addi_server",
	}

	return nil
}

// setupSecretManagerConfig loads configuration from Secret Manager
func (s *TranslationServer) setupSecretManagerConfig() error {
	envProjectID := os.Getenv("GCP_PROJECT_ID")
	envSecretName := os.Getenv("SECRET_NAME")

	if envProjectID == "" {
		log.Error().Msg("Missing required environment variable GCP_PROJECT_ID")
		return fmt.Errorf("missing required environment variable: GCP_PROJECT_ID")
	}

	if envSecretName == "" {
		log.Error().Msg("Missing required environment variable SECRET_NAME")
		return fmt.Errorf("missing required environment variable: SECRET_NAME")
	}

	log.Info().Msg("Using environment variables for Secret Manager credentials")

	configForSecretMgr := CONFIG.AppConfig{
		UseSecretMgr: true,
		GCPProjectID: envProjectID,
		SecretName:   envSecretName,
	}

	if err := s.loadConfigFromSecretManagerWithError(configForSecretMgr); err != nil {
		return err
	}

	return nil
}

// loadConfigFromSecretManagerWithError returns error for testability
func (s *TranslationServer) loadConfigFromSecretManagerWithError(basicConfig CONFIG.AppConfig) error {
	// Create a new Config struct with ONLY useSecretMgr from config.json
	// and GCP_PROJECT, SECRET_NAME from environment variables
	s.Config = CONFIG.AppConfig{
		UseSecretMgr: basicConfig.UseSecretMgr,
		GCPProjectID: basicConfig.GCPProjectID, // This is from environment variable
		SecretName:   basicConfig.SecretName,   // This is from environment variable
	}

	// Validate required parameters
	if s.Config.GCPProjectID == "" {
		log.Error().Msg("Missing required parameter GCP_PROJECT_ID")
		return fmt.Errorf("missing required parameter: GCP_PROJECT_ID")
	}

	if s.Config.SecretName == "" {
		log.Error().Msg("Missing required parameter SECRET_NAME")
		return fmt.Errorf("missing required parameter: SECRET_NAME")
	}

	// Note: Environment variables are set in MakeConfig, not here

	// Load secrets from Secret Manager
	ctx := context.Background()
	secretClient, err := GCPSecretManager.NewSecret(ctx)
	if err != nil {
		s.Secret_Manager_Admin_Log("FAILED", err.Error())
		log.Error().Err(err).Msg("Failed to init GCPSecretManager Client")
		return fmt.Errorf("failed to init GCPSecretManager Client: %w", err)
	}
	defer func() {
		if closeErr := secretClient.Close(); closeErr != nil {
			log.Error().Err(closeErr).Msg("Failed to close GCPSecretManager Client")
		}
	}()

	// Get the secret content
	secretContent, err := secretClient.GetSecret(ctx)
	if err != nil {
		s.Secret_Manager_Admin_Log("FAILED", err.Error())
		log.Error().Err(err).Msg("Failed to get secret from Secret Manager")
		return fmt.Errorf("failed to get secret from Secret Manager: %w", err)
	}

	// Parse the secret content and set both environment variables and config struct
	if err := s.parseSecretManagerContent(secretContent); err != nil {
		s.Secret_Manager_Admin_Log("FAILED", err.Error())
		log.Error().Err(err).Msg("Failed to parse secret manager content")
		return fmt.Errorf("failed to parse secret manager content: %w", err)
	}

	return nil
}

func (s *TranslationServer) Load_TranscriptionProfiles() {
	Tables.TranscriptionProfiles["standard"] = &CONFIG.TranscriptionProfile{
		ID:            "standard",
		Email:         "",
		Bucket:        "xserver_demo",
		SummaryBucket: "xserver_demo",
		Scripts:       []string{""},
		Enabled:       true,
	}
	log.Info().Msgf("%d Transcription Profiles loaded", len(Tables.TranscriptionProfiles))
}

func (s *TranslationServer) Setup() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	runtime.MemProfileRate = 64

	initializeVMHost()
	s.NewMetricsCollector()

	// Initialize SIP metrics
	InitializeSIPMetrics()

	// Initialize network metrics
	InitializeNetworkMetrics(s)

	// Initialize RTP port pool
	// s.rtpPortMin = 10000
	// s.rtpPortMax = 20000
	// s.rtpPortPool = make(chan int, s.rtpPortMax-s.rtpPortMin)
	// for port := s.rtpPortMin; port < s.rtpPortMax; port += 2 {
	// 	s.rtpPortPool <- port
	// }

	// COnfiguration Table Holder
	Tables = &CONFIG.XTables{}
	Tables.Init()
	CONFIG.PtrTables = Tables // share the memory address so it is accessible in DBLoads without explicitly passing the Tables.

	if err := s.MakeConfig(); err != nil {
		log.Fatal().Msgf("Error loading configuration: %v", err)
	}

	if s.Config.UseDB {
		var err error
		s.db, err = DB.GetDBConnection(&s.Config)
		if err != nil {
			log.Fatal().Msgf("Error connecting to database: %v", err)
		}
		DB.DBMIgrate(s.db)
	}

	s.Load_Secrets_Into_Env()
	s.Set_Logger()

	if s.Config.UseDB {
		DB.DBLoad_Countrys(s.db)
		DB.DBLoad_Dialects(s.db)
		DB.DBLoad_Vendors(s.db)
		DB.DBLoad_VendorModels(s.db)
		DB.DBLoad_XEngines(s.db)
		DB.DBLoad_ASREngines(s.db)
		DB.DBLoad_TTSEngines(s.db)
		DB.DBLoad_Clients(s.db)
		DB.DBLoad_SubClients(s.db)
		DB.DBLoad_LanguageMaps(s.db)
		DB.DBLoad_TranslationMaps(s.db)

		//! TODO: Check What this is.
		DB.DBLoad_TranscriptionEngines(s.db)

		DB.DBLoad_Directorys(s.db)

		// Initialize client metrics service after database is ready
		s.InitializeClientMetricsService()

	} else {

		s.Load_Clients()
		s.Load_SubClients()
		s.Load_Country_Maps()
		s.Load_Dialect_Maps()
		//s.Load_SIP_Trunks()
		//s.Load_SIP_Trunks_Dev()
		s.Load_XProfiles()
		s.Load_ASRProfiles()
		s.Load_TTSProfiles()
		s.Load_TranscriptionProfiles()
		s.Load_Language_Maps()
		s.Load_Translation_Maps()
		s.Load_Directory()
		s.Load_SubClients()
	}

	client.Init(client.InitLib{
		LogLevel: client.LogLevelDefault, // LogLevelDefault, LogLevelFull, LogLevelDebug, LogLevelTrace
	})

	//zerolog.SetGlobalLevel(zerolog.WarnLevel)
	zerolog.SetGlobalLevel(zerolog.DebugLevel)

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMicro

	// WebSocket Server
	s.LiveServer = &XLiveServer{}
	s.LiveServer.Server = s
	s.LiveServer.Init()
	s.LiveServer.InboundTranslation = s.DoTranslation

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		panic(err)
	}
	for _, address := range addrs {
		if s.Config.LocalIPAddress != "" {
			break
		}

		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				s.Config.LocalIPAddress = ipnet.IP.String()
			}
		}
	}

	// Create a audio track
	//audioTrack, err = webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU}, "audio", "pion")
	//if err != nil {
	//	panic(err)
	//}

	// Create the SIP UA
	s.SIPUserAgent, err = sipgo.NewUA()
	if err != nil {
		panic(err)
	}

	// Create the SIP Server
	s.SIPServer, err = sipgo.NewServer(s.SIPUserAgent)
	if err != nil {
		panic(err)
	}

	// Create the SIP Client
	s.SIPClient, err = sipgo.NewClient(s.SIPUserAgent)
	if err != nil {
		panic(err)
	}

	Transactions = map[string]*CONFIG.Transaction{}

	s.Calls = map[string]*XServerDialog{}

	s.SIPServer.OnInvite(s.local_SIP_INVITE)
	s.SIPServer.OnBye(s.local_SIP_BYE)
	s.SIPServer.OnAck(s.local_SIP_ACK)

	det := &CONFIG.SIPDialOut{}
	det.Trunk = "TELNYX"
	det.DNIS = "14072744940"
	//s.Create_SIP_INVITE(det)

	log.Info().Int("cpus", runtime.NumCPU()).Msg("Runtime")

	// RBAC Controller - Initialize BEFORE web server starts
	if s.Config.UseDB {
		log.Info().Msg("Starting RBAC Controller")
		s.RBACHandler = &RBAC.RBACController{}
		var err error
		s.db, err = DB.GetDBConnection(&s.Config)
		if err != nil {
			log.Fatal().Msgf("RBACHandler: Error connecting to database: %v", err)
		}

		s.RBACHandler.SetDB(s.db)
		s.RBACHandler.Setup()
	} else {
		log.Warn().Msg("Ignoring RBAC Controller - No DB Specified")
	}

	log.Info().Msg("Start Web Server")
	go func() {
		// Start the Web Server
		s.WebStart(9000)
	}()

	// Validator Package
	en := en.New()
	uni := ut.New(en, en)
	s.Validate = validator.New(validator.WithRequiredStructEnabled())
	s.ValidateTrans, _ = uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(s.Validate, s.ValidateTrans)
	s.ValidatorSetup()

	DoValidate_Translation_Maps()
	DoValidate_TranslationProfiles()
	DoValidate_Language_Maps()
	DoValidate_Directory()

	log.Info().Msg("Loading SIP Trunks")

	if s.Config.UseDB {
		var err error
		s.db, err = DB.GetDBConnection(&s.Config)
		if err != nil {
			log.Fatal().Msgf("Error connecting to database: %v", err)
		}

		DB.DBLoad_SIPTrunks(s.db)
		for _, trunk := range Tables.SIPTrunks {
			trunk.Handler = &XTrunkHandler{}
			trunk.Handler.(*XTrunkHandler).XServer = s
			trunk.Handler.(*XTrunkHandler).Init(trunk, s.Config.LocalIPAddress, s.Config.MaskIPAddress)
		}

	} else {
		//s.Load_SIP_Trunks()
		s.Load_SIP_Trunks_Dev()
	}

	// Start Timer to allow Registration and OPTIONS
	go func() {
		s.Create_SIP_Timer(15)
	}()

	// Start Listening for SIP Traffic

	log.Info().Str("ip", s.Config.LocalIPAddress).Msg("Media IP Address Set")
	log.Info().Str("ip", "0.0.0.0").Int("port", s.Config.LocalPort).Msg("Starting SIP Listener")

	panic(s.SIPServer.ListenAndServe(context.TODO(), "udp", fmt.Sprintf("0.0.0.0:%d", s.Config.LocalPort)))

}

func (s *TranslationServer) GetTransactions() map[string]*CONFIG.Transaction {
	return Transactions
}

func (s *TranslationServer) Make_Transaction(tid string) *CONFIG.Transaction {
	x := &CONFIG.Transaction{}
	x.TransactionId = tid
	x.ActiveCalls = make(map[string]*CONFIG.CallInfo)
	x.ClosedCalls = make(map[string]*CONFIG.CallInfo)
	x.CallStart = time.Now()
	Transactions[tid] = x
	log.Info().Str("tid", tid).Msg("Created new Translation Transaction")
	return x
}

func (s *TranslationServer) SIP_DetermineTrunk(req *sip.Request, tx sip.ServerTransaction) string {

	var hdr sip.Header
	var values []string

	// Testing Purpose Header
	spoofTrunk := "ADDI_SPOOF_TRUNK"
	if os.Getenv(spoofTrunk) == "true" {
		hdr = req.GetHeader("User-Agent")
		if strings.Contains(hdr.Value(), spoofTrunk) {
			// User-Agent should have a value like "ADDI_SPOOF_TRUNK:UUID-1234-5678-90AB-CDEF" or "ADDI_SPOOF_TRUNK:local"
			re := regexp.MustCompile(fmt.Sprintf(`%s:(local|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})(?:\)|$|\s)`, spoofTrunk))
			matches := re.FindStringSubmatch(hdr.Value())
			if len(matches) > 1 {
				spoofedTrunk := matches[1]
				return spoofedTrunk
			} else {
				log.Warn().Msg("ADDI_SPOOF_TRUNK:UUID not found in User-Agent header")
			}
		}
	}

	// Genesys Header Detection
	hdr = req.GetHeader("X-Twilio-AccountSid")
	if hdr != nil {
		log.Info().Str("X-Twilio-AccountSid", hdr.Value()).
			Msg("Twilio AccountSid found in INVITE")
		values = append(values, hdr.Value())
	}

	// Genesys Header Detection
	hdr = req.GetHeader("X-ADDI-Tenant")
	if hdr != nil {
		log.Info().Str("X-ADDI-Tenant", hdr.Value()).
			Msg("X-ADDI-Tenant found in INVITE")
		values = append(values, hdr.Value())
	}

	for _, trunkVal := range values {
		for k, v := range Tables.SIPTrunks {
			if len(v.TenantID) > 0 && v.TenantID == trunkVal {
				// Found a match
				log.Info().Str("siptrunk", k).
					Str("val", trunkVal).
					Msg("SIP Trunk found")

				return v.ID
			}
		}
	}

	return ""
}

func (s *TranslationServer) local_SIP_INVITE(req *sip.Request, tx sip.ServerTransaction) {

	xxxCalls.WithLabelValues(vm_host).Inc()

	//trunk := "local"
	trunk := s.SIP_DetermineTrunk(req, tx)

	if trunk == "" {
		res := sip.NewResponseFromRequest(req, 404, "Unable to determine SIP Trunk/Tenant", nil)
		tx.Respond(res)
		tx.Terminate()
		return
	}

	s.SIP_INVITE(trunk, req, tx)
}

func (s *TranslationServer) local_SIP_ACK(req *sip.Request, tx sip.ServerTransaction) {
	s.SIP_ACK("local", req, tx)

	cid := req.CallID().Value()
	if s.Calls[cid] != nil {
		call := s.Calls[cid]
		if call != nil {
			call.Invite.RemoveHeader("Via")
			CopyHeaders("Via", req, call.Invite)

			//if call.InviteResponse != nil {
			//	call.InviteResponse.RemoveHeader("Via")
			//	CopyHeaders("Via", req, call.InviteResponse)
			//}
			log.Warn().Msg("Copied Headers")
		}
	}
}

func (s *TranslationServer) local_SIP_BYE(req *sip.Request, tx sip.ServerTransaction) {
	log.Info().Str("callid", req.CallID().Value()).Msgf("Received SIP BYE")
	s.SIP_BYE("local", req, tx)
}

func logFormats(f sdp.Formats) string {
	out := make([]string, len(f))
	for i, v := range f {
		switch v {
		case "0":
			out[i] = "0(ulaw)"
		case "8":
			out[i] = "8(alaw)"
		default:
			// Unknown then just use as number
			out[i] = v
		}
	}
	return strings.Join(out, ",")
}

func (s *TranslationServer) UACRequestBuild(req *sip.Request, lastReq *sip.Request, lastResp *sip.Response) {
	from := lastReq.From()
	to := lastReq.To()
	callid := lastReq.CallID()
	if lastResp != nil {
		// To normally gets updated with tag
		to = lastResp.To()
	}

	req.AppendHeader(from)
	req.AppendHeader(to)
	req.AppendHeader(callid)

	if cont := lastReq.GetHeader("Contact"); cont != nil {
		req.AppendHeader(cont)
	}

	hdrsVia := lastResp.GetHeaders("Via")
	for i := 0; i >= len(hdrsVia); i++ {
		via := hdrsVia[i]
		req.AppendHeader(sip.NewHeader("Via", via.Value()))
	}

	//req.RemoveHeader("Route")
	//recordRouteAddresses := lastResp.GetHeaders("Record-Route")
	//for _, rrAddress := range recordRouteAddresses {
	// Each rrAddress is a *sip.Address from a Record-Route header
	//	recordRoute := rrAddress
	//	req.AppendHeader(sip.NewHeader("Route", recordRoute.Value()))
	//routeHeader := sip.RouteHeader{Address: *(rrAddress.Clone())}
	//req.AppendHeader(&routeHeader)
	//}
	//return

	// This is not clear
	hdrs := lastResp.GetHeaders("Record-Route")
	for i := len(hdrs) - 1; i >= 0; i-- {
		recordRoute := hdrs[i]
		req.AppendHeader(sip.NewHeader("Route", recordRoute.Value()))
	}
}

func (s *TranslationServer) FakeResponse(req *sip.Request, lastResp *sip.Response) *sip.Response {
	res := sip.NewResponseFromRequest(req, 200, "", nil)

	// This is not clear
	hdrs := lastResp.GetHeaders("Record-Route")
	for i := len(hdrs) - 1; i >= 0; i-- {
		recordRoute := hdrs[i]
		res.AppendHeader(sip.NewHeader("Route", recordRoute.Value()))
	}
	return res
}

func (s *TranslationServer) TransactionClosed(tid string) {
	log.Info().Str("tid", tid).Msg("Transaction Closed Event")
	Transactions[tid].CallEnd = time.Now()

	s.LiveServer.closeHub(tid)

	delete(Transactions, tid)
}

func (s *TranslationServer) Make_Outbound_Call(details *CONFIG.SIPDialOut) {
	var XS *XServerDialog
	XS = details.XS.(*XServerDialog)
	XS.Beep = s.BEEP

	if details.Language_Key == "" {
		XS.AddisonSpeak("I am sorry to make an outbound call I need to also know the language you would like me to speak to the called party.  Please re-ask my specifying the language as well.")
		return
	}

	if details.Announce {
		XS.AddisonSpeak("Dialing now")
	}

	go func() {
		mappingCode := "[" + XS.PipelineA.LocalLanguage.Dialect_Id + "]"
		mappingCode = mappingCode + "-[" + details.Language_Dialect + "]"

		mapping := &CONFIG.Directory{}
		mapping.SubClientId = details.SubClient
		mapping.LanguageId = details.Language_Key
		mapping.TargetId = details.XS.(*XServerDialog).PipelineA.LocalLanguage.ID
		mapping.DirectoryID = "outbound"
		mapping.GreetingCode = details.Language_Key
		mapping.GreetingModel = ""
		mapping.Greeting = details.WelcomeMessage
		//mapping.SpeakerProfileId = mappingCode

		newCallid := uuid.NewString()

		NewXS, err := s.Make_Dialog(newCallid, details.Trunk, details.ANI, details.DNIS, mapping, "standard", details.IsAgent, "")

		NewXS.TransactionID = XS.TransactionID

		ss, code, msess, err := s.Create_SIP_INVITE(NewXS, details)
		NewXS.CallID = ss
		NewXS.SetIsAgent(details.IsAgent)
		NewXS.JoinTransaction(XS.TransactionID)

		if err != nil {
			log.Error().Msgf("OUTBOUND CALL ERROR: %v", err)
			log.Info().Msgf("Outbound Call Failed Connect [%v]", code)
			//NewXS := &XServerDialog{}
			XS.AddisonSpeak("Your call failed to connect.")
		} else {
			if code == 200 {
				log.Info().Msgf("Outbound Call Connected: [%s]", ss)

				if err != nil {
					//res := sip.NewResponseFromRequest(req, 500, "Internal Server Error", nil)
					//tx.Respond(res)
					//tx.Terminate()
					return
				}

				NewXS.MediaSession = msess
				NewXS.SendInitialSilenceFrame()

				bid := uuid.NewString()
				s.Bridge_Call_Join(XS.CallID, bid, XS)
				s.Bridge_Call_Join(NewXS.CallID, bid, NewXS)

				NewXS.ProcessRTPNew()

				XS.AddisonSpeak("Your party is now connected")
			} else {
				log.Info().Msgf("Outbound Call Failed Connect [%v]", code)
				//NewXS := &XServerDialog{}
				XS.AddisonSpeak("Your call failed to connect.")
			}
		}
	}()
}

func (s *TranslationServer) Create_SIP_Timer(interval int) {

	//sig := make(chan os.Signal)
	//signal.Notify(sig, os.Interrupt)

	for {
		select {
		//case <-sig:
		//return
		case <-time.After(time.Duration(interval) * time.Second):
			log.Info().Int("interval", interval).Msg("SIP_Timer Event")
			for _, v := range Tables.SIPTrunks {
				if v.Enabled {
					v.Handler.(*XTrunkHandler).BumpTimer(interval)
				}
			}
		}

	}
}

// Updated Create_SIP_INVITE to record SIP response codes
func (s *TranslationServer) Create_SIP_INVITE(xx *XServerDialog, details *CONFIG.SIPDialOut) (string, int, *media.MediaSession, error) {

	callid := xx.CallID

	var TrunkRecord *CONFIG.SIPTrunk = nil
	var ParentTrunk *CONFIG.SIPTrunk = nil

	TrunkRecord = Tables.SIPTrunks[details.Trunk]

	if TrunkRecord == nil {
		log.Error().Str("tid", xx.TransactionID).
			Str("trunkId", details.Trunk).
			Msg("FAIL:UNKNOWN Trunk / No Trunk Record - required for Outbound Call")
		return "", 0, nil, errors.New("FAIL:UNKNOWN Trunk / No Trunk Record - required for Outbound Call")
	}

	remoteIP := TrunkRecord.RemoteIP

	if remoteIP == "" && TrunkRecord.IsDirect == false {
		if len(TrunkRecord.ParentCode) > 0 {
			ParentTrunk = Tables.SIPTrunks[TrunkRecord.ParentCode]
			if ParentTrunk == nil {
				log.Error().Str("tid", xx.TransactionID).
					Str("trunk", TrunkRecord.TrunkName).
					Str("parentID", TrunkRecord.ParentCode).
					Msg("FAIL:UNKNOWN ParentTrunk assigned on Trunk - required for Outbound Call")
				return "", 0, nil, errors.New("FAIL:UNKNOWN ParentTrunk assigned on Trunk - required for Outbound Call")
			}
			remoteIP = ParentTrunk.RemoteIP
			log.Info().Str("tid", xx.TransactionID).
				Str("trunk", TrunkRecord.TrunkName).
				Str("parent", ParentTrunk.TrunkName).
				Str("remoteIP", remoteIP).
				Msg("Using ParentCode Trunk Record Remote IP for outbound call")

		} else {
			log.Error().Str("tid", xx.TransactionID).
				Str("trunk", TrunkRecord.TrunkName).
				Msg("FAIL:No ParentTrunk assigned on Trunk - required for Outbound Call")
			return "", 0, nil, errors.New("FAIL:No ParentTrunk assigned on Trunk - required for Outbound Call")
		}
	} else {
		log.Info().Str("tid", xx.TransactionID).
			Str("trunk", TrunkRecord.TrunkName).
			Str("remoteIP", remoteIP).
			Msg("Using Trunk Record Remote IP for outbound call")
	}

	recipientURI := sip.Uri{User: details.DNIS, Host: remoteIP}

	if TrunkRecord.Realm != "" {
		recipientURI = sip.Uri{User: details.DNIS, Host: TrunkRecord.Realm}
	}
	//Address: sip.Uri{User: "ttec", Host: s.Config.LocalIPAddress, Port: TrunkRecord.RemotePort},

	contactHDR := sip.ContactHeader{
		Address: sip.Uri{User: "ttec", Host: s.Config.LocalIPAddress, Port: s.Config.LocalPort},
	}

	if s.Config.MaskIPAddress != "" {
		log.Info().Str("tid", xx.TransactionID).
			Str("trunk", TrunkRecord.TrunkName).
			Str("remoteIP", remoteIP).
			Str("maskIPAddress", s.Config.MaskIPAddress).
			Msg("Using MaskIPAddress for Contact")

		contactHDR = sip.ContactHeader{
			Address: sip.Uri{User: "ttec", Host: s.Config.MaskIPAddress, Port: s.Config.LocalPort},
		}
	}

	if TrunkRecord.RemoteIP == "" && TrunkRecord.TrunkPort > 0 {
		log.Info().Str("tid", xx.TransactionID).
			Str("trunk", TrunkRecord.TrunkName).
			Str("remoteIP", TrunkRecord.RemoteIP).
			Int("TrunkPort", TrunkRecord.TrunkPort).
			Str("localIP", s.Config.LocalIPAddress).
			Msg("Using LocalIP and Port from Trunk for Contact")

		contactHDR = sip.ContactHeader{
			Address: sip.Uri{User: "ttec", Host: s.Config.LocalIPAddress, Port: TrunkRecord.TrunkPort},
		}
	}

	contentHDR := sip.NewHeader("Content-Type", "application/sdp")

	uu := ""
	if xx.TransactionID != "" {
		uu = xx.TransactionID + "|" + details.Language_Dialect + ";encoding=ascii;purpose=isdn-uui;content=isdn-uui"
	} else {
		uu = "-|" + details.Language_Dialect + ";encoding=ascii;purpose=isdn-uui;content=isdn-uui"
	}

	uuHDR := sip.NewHeader("User-to-User", uu)

	callIDHDR := sip.NewHeader("Call-Id", callid)

	dialogCli := sipgo.NewDialogClient(s.SIPClient, contactHDR)
	ctx := context.Background()

	/*
		// Attach Bye handling for dialog
		srv.OnBye(func(req *sip.Request, tx sip.ServerTransaction) {
			err := dialogCli.ReadBye(req, tx)
			//handle error
		})
	*/

	// Create dialog session
	var ip net.IP
	//ip := p.UA.GetIP()

	// rtpPort := rand.Intn(1000*2)/2 + 6000
	if lip := net.ParseIP(s.Config.LocalIPAddress); lip != nil && !lip.IsUnspecified() {
		ip = lip
	}

	media.RTPDebug = false
	pt := 0
	msess, err := media.NewMediaSession(&net.UDPAddr{IP: ip, Port: pt})
	//lsdp := msess.LocalSDP()
	//crlf := []byte{13, 10}
	//lsdp = append(lsdp, crlf...)

	lPort := msess.Laddr.Port
	//lIP := net.ParseIP("34.121.76.130")
	lIP := net.ParseIP(s.Config.MaskIPAddress)

	fsdp := s.GenerateForAudio(ip, lIP, lPort, "sendrecv")

	if details.ANI == "" {
		details.ANI = TrunkRecord.DefaultANI
	}

	if details.ANI == "" {
		details.ANI = "unknown@addi.ttec.com"
		log.Warn().Str("tid", xx.TransactionID).
			Str("callid", callid).
			Str("trunk", details.Trunk).
			Msg("No Default ANI on Trunk or CallOut - using unknown@addi.ttec.com")
	}

	from := &sip.FromHeader{
		Address: sip.Uri{User: details.ANI, Host: s.Config.LocalIPAddress},
	}

	from.Params = make(sip.HeaderParams)

	from.Params.Add("tag", sip.GenerateTagN(16))

	//headers = append(headers, from)

	log.Info().Msgf("[Create_SIP_INVITE] Outgoing call [%s] to [%s] on Trunk [%s] - GroupID [%d]", TrunkRecord.DefaultANI, details.DNIS, TrunkRecord.TrunkName, TrunkRecord.SBCGroupID)

	uahdr := sip.NewHeader("User-Agent", "ADDI-CB")

	ADDIGroupID := sip.NewHeader("X-ADDI-GroupID", strconv.Itoa(TrunkRecord.SBCGroupID))

	//SML newInvite := sip.NewRequest(sip.INVITE, recipientURI)
	//SML newInvite.PrependHeader(from, contentHDR, uuHDR, callIDHDR, uahdr, ADDIGroupID)
	//SML newInvite.SetBody(fsdp)

	//SML transaction, err := s.SIPClient.TransactionRequest(ctx, newInvite)

	dialog, err := dialogCli.Invite(ctx, recipientURI, fsdp, from, contentHDR, uuHDR, callIDHDR, uahdr, ADDIGroupID)
	defer dialog.Close() // Cleans up from dialog pool

	if err != nil {
		msess.Close()
		log.Error().Err(err).Msgf("[Create_SIP_INVITE] Error: %v", err)
		return "", 500, nil, err
	}

	// Wait for answer
	AO := sipgo.AnswerOptions{}

	ctxa, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	err = dialog.WaitAnswer(ctxa, AO)

	// Record the response code from the dialog
	var responseCode int = 200
	if err != nil {
		msess.Close()
		log.Error().Err(err).Msgf("[Create_SIP_INVITE] Error: %v", err)

		// Extract response code from error if available
		if dialogErr, ok := err.(sipgo.ErrDialogResponse); ok && dialogErr.Res != nil {
			responseCode = int(dialogErr.Res.StatusCode)
			// Record the SIP response metric  ***********
			s.recordOutboundSIPResponse(dialogErr.Res, TrunkRecord, xx)
		}

		return "", responseCode, nil, err
	}

	if dialog.InviteResponse != nil {
		// Record the SIP response metric ***********
		s.recordOutboundSIPResponse(dialog.InviteResponse, TrunkRecord, xx)
	}

	iv := dialog.InviteRequest.CallID().Value()

	log.Info().Str("setID", callid).Str("Gotten", iv).Msg("CALL Id CHECK")
	xx.SIPDialogSession = dialog
	xx.SIPDialogClient = dialogCli
	xx.Invite = dialog.InviteRequest
	xx.Initiator = true
	xx.InviteResponse = dialog.InviteResponse

	log.Info().Msgf("[Create_SIP_INVITE] Call %s ANSWERED (outbound Call)", dialog.InviteRequest.CallID())

	// Setup media
	err = msess.RemoteSDP(dialog.InviteResponse.Body())
	// TODO handle bad SDP
	if err != nil {
		msess.Close()
		return "", 488, nil, err
	}

	log.Info().
		Str("formats", logFormats(msess.Formats)).
		Str("localAddr", msess.Laddr.String()).
		Str("remoteAddr", msess.Raddr.String()).
		Msg("Media/RTP session created")

	//ff := dialog.InviteResponse.Contact()
	//recipient := sip.Uri{
	//	Host: ff.Address.Host, User: ff.Address.User, Port: ff.Address.Port,
	//}

	ack := sip.NewRequest(sip.ACK, dialog.InviteResponse.Contact().Address)

	//ackDestination := ack.Destination()

	s.UACRequestBuild(ack, dialog.InviteRequest, dialog.InviteResponse)

	xx.Invite = ack
	rr := dialog.InviteResponse
	dialog.InviteResponse = s.FakeResponse(dialog.InviteRequest, rr)

	if TrunkRecord.RemoteIP == "" {
		// This trunk rides along another
		if ParentTrunk != nil {
			log.Info().Str("trunk", TrunkRecord.TrunkName).
				Str("parent", ParentTrunk.TrunkName).
				Str("parentIP", ParentTrunk.RemoteIP).
				Int("parentPort", ParentTrunk.RemotePort).
				Msg("Resetting Dialog Destination")
			ack.SetDestination(ParentTrunk.RemoteIP + ":" + strconv.Itoa(ParentTrunk.RemotePort))
			xx.SIPDestination = ack.Destination()
		}
	}

	log.Info().Str("ACK Destination", ack.Destination()).Msg("Destination")

	err = dialog.WriteAck(ctx, ack)
	//err = s.SIPClient.WriteRequest(ack)
	if err != nil {
		msess.Close()
		log.Error().Err(err).Msgf("[Create_SIP_INVITE] Error: %v", err)
		return "", 500, nil, err
	}

	//dialog.InviteResponse = rr

	/*
		// Send BYE to terminate call
		err = dialog.Bye(ctx)
		if err != nil {
			log.Error().Err(err).Msgf("Error: %v", err)
			return "", err
		}
	*/

	return dialog.InviteRequest.CallID().Value(), 200, msess, nil
}

// New helper function to record outbound SIP response
func (s *TranslationServer) recordOutboundSIPResponse(res *sip.Response, trunk *CONFIG.SIPTrunk, dialog *XServerDialog) {
	if res == nil || s.metricsCollector == nil {
		return
	}

	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in recordOutboundSIPResponse")
		}
	}()

	// Extract SIP code
	sipCode := strconv.Itoa(int(res.StatusCode))

	// Extract method from CSeq header
	method := "INVITE" // Default for outbound calls
	if cseq := res.GetHeader("CSeq"); cseq != nil {
		// CSeq format is "sequence_number METHOD"
		parts := strings.Fields(cseq.Value())
		if len(parts) >= 2 {
			method = parts[1]
		}
	}

	// Get subclient name
	subClientName := "unknown"
	if trunk.SubClientID != "" {
		if subClient := Tables.SubClients[trunk.SubClientID]; subClient != nil {
			subClientName = subClient.SubClientName
			if subClientName == "" {
				subClientName = trunk.SubClientID
			}
		} else {
			// If subclient not found in table, query database
			if s.Config.UseDB && s.db != nil {
				subClientName = s.getSubClientNameFromDB(trunk.SubClientID)
			}
		}
	}

	// Get trunk ID
	trunkID := "unknown"
	if trunk.TrunkName != "" {
		trunkID = trunk.TrunkName
	} else if trunk.ID != "" {
		trunkID = trunk.ID
	}

	// Record the SIP response metric ***********
	s.metricsCollector.RecordSIPResponseCode(subClientName, trunkID, sipCode, method)

	log.Debug().
		Str("subclient", subClientName).
		Str("trunk_id", trunkID).
		Str("sip_code", sipCode).
		Str("method", method).
		Msg("Outbound SIP response code recorded")
}

// GenerateForAudio is minimal AUDIO SDP setup
func (x *TranslationServer) GenerateForAudio(originIP net.IP, connectionIP net.IP, rtpPort int, mode Mode) []byte {
	ntpTime := GetCurrentNTPTimestamp()

	fmts := []string{"0"}

	formatsMap := []string{}
	for _, f := range fmts {
		switch f {
		case "0":
			formatsMap = append(formatsMap, "a=rtpmap:0 PCMU/8000")
		case "8":
			formatsMap = append(formatsMap, "a=rtpmap:8 PCMA/8000")

			// TODO add more here
		}
	}
	// Support only ulaw and alaw
	s := []string{
		"v=0",
		fmt.Sprintf("o=user1 %d %d IN IP4 %s", ntpTime, ntpTime, originIP),
		"s=Sip Go Media",
		// "b=AS:84",
		fmt.Sprintf("c=IN IP4 %s", connectionIP),
		"t=0 0",
		fmt.Sprintf("m=audio %d RTP/AVP %s", rtpPort, strings.Join(fmts, " ")+" 101"),
		"a=" + string(mode),
		// "a=ssrc:111222 cname:user@example.com",
		// "a=rtpmap:0 PCMU/8000",
		// "a=rtpmap:8 PCMA/8000",
		// THIS is FOR DTMF
		"a=rtpmap:101 telephone-event/8000",
		"a=fmtp:101 0-16",
		// "",
		// "a=rtpmap:120 telephone-event/16000",
		// "a=fmtp:120 0-16",
		// "a=rtpmap:121 telephone-event/8000",
		// "a=fmtp:121 0-16",
		// "a=rtpmap:122 telephone-event/32000",
		// "a=rtcp-mux",
		// fmt.Sprintf("a=rtcp:%d IN IP4 %s", rtpPort+1, connectionIP),
	}

	s = append(s, formatsMap...)

	// s := []string{
	// 	"v=0",
	// 	fmt.Sprintf("o=- %d %d IN IP4 %s", ntpTime, ntpTime, originIP),
	// 	"s=Sip Go Media",
	// 	// "b=AS:84",
	// 	fmt.Sprintf("c=IN IP4 %s", connectionIP),
	// 	"t=0 0",
	// 	fmt.Sprintf("m=audio %d RTP/AVP 96 97 98 99 3 0 8 9 120 121 122", rtpPort),
	// 	"a=" + string(mode),
	// 	"a=rtpmap:96 speex/16000",
	// 	"a=rtpmap:97 speex/8000",
	// 	"a=rtpmap:98 speex/32000",
	// 	"a=rtpmap:99 iLBC/8000",
	// 	"a=fmtp:99 mode=30",
	// 	"a=rtpmap:120 telephone-event/16000",
	// 	"a=fmtp:120 0-16",
	// 	"a=rtpmap:121 telephone-event/8000",
	// 	"a=fmtp:121 0-16",
	// 	"a=rtpmap:122 telephone-event/32000",
	// 	"a=rtcp-mux",
	// 	fmt.Sprintf("a=rtcp:%d IN IP4 %s", rtpPort+1, connectionIP),
	// }

	res := strings.Join(s, "\r\n")
	return []byte(res)
}

func (s *TranslationServer) Make_Dialog(callid string, trunk string, ANI string, DNIS string, mapping *CONFIG.Directory, transcription string, isAgent bool, forcedModels string) (*XServerDialog, error) {
	SiPTrunk := Tables.SIPTrunks[trunk]

	//forcedModels = GUID Language Map ASR,GUID Language Map TTS,GUID Translation Engine
	isForced := false
	forcedASR := ""
	forcedTTS := ""
	forcedTranslation := ""

	if forcedModels != "" {
		parsed := strings.Split(forcedModels, ",")
		if len(parsed) != 3 {
			log.Error().Str("callid", callid).
				Str("forcedModels", forcedModels).
				Msg("Need 3 elements - ignoring")
		} else {
			isForced = true
			forcedASR = parsed[0]
			forcedTTS = parsed[1]
			forcedTranslation = parsed[2]
		}
	}

	if Tables.SIPTrunks == nil {
		log.Error().Str("trunk", trunk).Msgf("[Make_Dialog] Trunk Not Found")
		return nil, fmt.Errorf("[Make_Dialog] Trunk Not Found")
	}

	subclient_id := SiPTrunk.SubClientID

	XS := &XServerDialog{}

	XS.CallID = callid
	XS.Server = s
	XS.Beep = s.BEEP
	XS.ComfortNoise = s.BEEP
	XS.IsAgent = isAgent
	XS.SubClientID = subclient_id
	XS.Profile_Directory = mapping

	if subclient, ok := Tables.SubClients[subclient_id]; ok && subclient != nil {
		XS.SubClientName = subclient.SubClientName
		if client, ok := Tables.Clients[subclient.MasterKey]; ok && client != nil {
			XS.ClientName = client.ClientName
		}
	}

	trunkName := Tables.SIPTrunks[trunk].TrunkName

	if trunkName != "local" {
		XS.MaskIP = s.Config.MaskIPAddress
	} else {
		XS.MaskIP = s.Config.MaskIPAddress
	}

	XS.LocalSIPAddress = s.Config.LocalIPAddress
	XS.LocalSIPPort = s.Config.LocalPort
	XS.LocalMediaAddress = s.Config.LocalIPAddress

	if trunkName != "local" {
		XS.AliasContact = Tables.SIPTrunks[trunk].Handler.(*XTrunkHandler).AliasContact
		if XS.AliasContact == "" {
			XS.AliasContact = "addi@34.121.76.130:5060"
		}
		log.Info().Str("contact", XS.AliasContact).Msg("Updated Contact Address")
	}

	log.Info().Str("callid", callid).Bool("isAgent", isAgent).Str("source", mapping.LanguageId).Str("target", mapping.TargetId).Msg("[Make_Dialog] Languages")

	alternate := ""
	//if mapping.SingleChannelBridge == true {
	//	alternate = mapping.TargetId
	//}

	XS.PreInit()

	XS.PlayComfort = mapping.ComfortTone
	log.Info().Str("callid", callid).Bool("playComfort", XS.PlayComfort).Msg("[Make_Dialog] Set Comfort Tone Requirement")

	XS.PipelineA.Init(callid, ANI, DNIS, s, XS)
	XS.PipelineA.Set_Local_bykey(mapping.LanguageId, alternate)
	XS.PipelineA.Set_Target_bykey(mapping.TargetId)

	if isForced {
		//Reset Translation Engine
		log.Info().Str("callid", callid).
			Str("previous", XS.PipelineA.Profile_Translate.ID).
			Str("forced", forcedTranslation).
			Msg("[Make_Dialog] Forcing Translation Engine using GUID")
		if !XS.PipelineA.Set_TRANSLATION_GUID(forcedTranslation) {
			return nil, fmt.Errorf("error: [Make_Dialog] Forcing Translation Engine using GUID")
		}

		log.Info().Str("callid", callid).
			Str("previous", XS.PipelineA.Profile_ASR.ID).
			Str("forced", forcedASR).
			Msg("[Make_Dialog] Forcing ASR Model using GUID")
		if !XS.PipelineA.Set_ASR_GUID(forcedASR) {
			return nil, fmt.Errorf("error: [Make_Dialog] Forcing ASR Model using GUID")
		}

		log.Info().Str("callid", callid).
			Str("previous", XS.PipelineA.Profile_TTS.Id).
			Str("forced", forcedTTS).
			Msg("[Make_Dialog] Forcing TTS Model using GUID")
		if !XS.PipelineA.Set_TTS_GUID(forcedTTS) {
			return nil, fmt.Errorf("error: [Make_Dialog] Forcing TTS Model using GUID")
		}

	}

	languageCode := mapping.TargetId
	if langMap, ok := Tables.LanguageMaps[mapping.TargetId]; ok && langMap != nil && langMap.Dialect_Id != "" {
		languageCode = langMap.Dialect_Id
	} else if dialect, ok := Tables.Dialects[mapping.TargetId]; ok && dialect != nil && dialect.ID != "" {
		languageCode = dialect.ID
	}

	xxxLangDial.WithLabelValues(languageCode, vm_host).Add(1)

	pair := XS.PipelineA.Pair()
	log.Info().Str("callid", callid).Str("Trunk", trunk).Str("Pair", pair).Msg("[Make_Dialog] Call info")

	err := XS.Init(ANI, DNIS)
	if err != nil {
		log.Error().Msgf("Error: %v", err)
		log.Error().Msg("[Make_Dialog] Failure Initializing Full Call Spectrum - Cancelling")
		return nil, err
	}

	s.Calls[callid] = XS

	return XS, nil
}

func (s *TranslationServer) SIP_INVITE(trunk string, req *sip.Request, tx sip.ServerTransaction) {

	CallID := req.CallID().Value()
	ANI := req.From().Address.User
	DNIS := req.To().Address.User

	Dest := DNIS

	toDomain := req.To().Address.Host

	log.Info().Str("to", req.To().String()).
		Str("from", req.From().String()).
		Str("toHost", toDomain).
		Str("trunk", trunk).
		Str("ANI", ANI).
		Str("DNIS", Dest).
		Msg("Inbound Invite")

	SiPTrunk := Tables.SIPTrunks[trunk]
	if SiPTrunk == nil {
		log.Warn().Msgf("No Trunk [%s] in SIP Trunk Table", trunk)
		res := sip.NewResponseFromRequest(req, 500, "Trunk Not Found", nil)
		if s.metricsCollector != nil {
			// Record the SIP response metric ***********
			s.metricsCollector.RecordSIPResponseCode("", trunk, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}
		tx.Respond(res)
		tx.Terminate()
		return
	}
	subclient_id := SiPTrunk.SubClientID

	log.Info().Str("trunk", SiPTrunk.TrunkName).
		Str("subclient_id", subclient_id).
		Msg("[SIP_INVITE] Trunk/SubClientID Mapping")

	subclient := Tables.SubClients[subclient_id]
	if subclient == nil {
		log.Error().Str("subclient_id", subclient_id).
			Msg("[SIP_INVITE] Trunk/SubClientID Mapping - SubClient does not exist")
		res := sip.NewResponseFromRequest(req, 500, "SubClientID Not Found", nil)
		if s.metricsCollector != nil {
			// Record the SIP response metric ***********
			s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}
		tx.Respond(res)
		tx.Terminate()
		return
	}

	SubClientMapping := Tables.ClientTelMapping[subclient_id]
	if SubClientMapping == nil {
		log.Error().Str("trunk", SiPTrunk.TrunkName).
			Str("subclient_id", subclient_id).
			Msgf("[SIP_INVITE] Trunk/SubClientID Mapping ClientTelMapping == NIL")
		res := sip.NewResponseFromRequest(req, 500, "SubClientID Not Found", nil)
		if s.metricsCollector != nil {
			// Record the SIP response metric ***********
			s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}

		tx.Respond(res)
		tx.Terminate()
		return
	}

	TelMapping := SubClientMapping.TelNumbers
	if TelMapping[Dest] == nil {
		log.Warn().Msgf("No entry for %s in Call Mapping Table", Dest)
		res := sip.NewResponseFromRequest(req, 404, "Number not found", nil)
		if s.metricsCollector != nil {
			// Record the SIP response metric ***********
			s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}
		tx.Respond(res)
		tx.Terminate()
		return
	}

	mapping := TelMapping[Dest]
	log.Info().Msgf("Mapping: %v", mapping)

	if mapping.SipTrunkId != trunk {
		log.Warn().
			Str("destination", Dest).
			Str("expected_trunk", mapping.SipTrunkId).
			Str("received_trunk", trunk).
			Msg("SIP trunk mismatch: incoming request used wrong SIP trunk for this number")
		res := sip.NewResponseFromRequest(req, 404, "SIP trunk mismatch", nil)
		if s.metricsCollector != nil {
			s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}
		tx.Respond(res)
		tx.Terminate()
		return
	}

	// Bypass trunk validation for unit tests using the 'ADDI_SPOOF_TRUNK_TEST' header
	if req.GetHeader("ADDI_SPOOF_TRUNK_TEST") != nil {
		res := sip.NewResponseFromRequest(req, 200, "OK", nil)
		if s.metricsCollector != nil {
			s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
		}
		tx.Respond(res)
		tx.Terminate()
		return
	}

	res := sip.NewResponseFromRequest(req, 200, "OK", nil)
	if s.metricsCollector != nil {
		trunkName := ResolveTrunkName(SiPTrunk, s.db, "RecordCallStart")
		s.metricsCollector.RecordCallStart(subclient_id, SiPTrunk.ID, trunkName, mapping.PhoneNumber, "inbound")
		// Record the SIP response metric ***********
		s.metricsCollector.RecordSIPResponseCode(subclient_id, SiPTrunk.ID, strconv.Itoa(int(res.StatusCode)), string(req.Method))
	}

	tkey := ""
	var thdr sip.Header
	if SiPTrunk.TransactionHeader != "" {
		thdr = req.GetHeader(mapping.TransactionKey)
		if thdr != nil {
			tkey = req.GetHeader(mapping.TransactionKey).Value()
			log.Info().Str("sipTrunkHeader", SiPTrunk.TransactionHeader).Str("value", tkey).Msg("Setting Transaction Id from SIP Header")
		}
	}
	if tkey == "" && mapping.TransactionKey != "" {
		thdr = req.GetHeader(mapping.TransactionKey)
		if thdr != nil {
			tkey = req.GetHeader(mapping.TransactionKey).Value()
			log.Info().Str("directoryHeader", mapping.TransactionKey).Str("value", tkey).Msg("Setting Transaction Id from SIP Header")
		}
	}
	if tkey == "" {
		tkey = uuid.NewString()
		log.Info().Str("value", tkey).Msg("Setting Transaction Id from new UUID Creation")
	}

	tidHeader := sip.NewHeader("ADDI-TRANSACTION-ID", tkey)
	res.AppendHeader(tidHeader)

	addiCallback := ""
	forcedModels := ""

	if req.GetHeader("ADDI-Model") != nil {
		forcedModels = req.GetHeader("ADDI-Model").Value()
		log.Info().Str("tid", tkey).
			Str("forcedModel", forcedModels).
			Msg("[SIP_INVITE] AddI-Model")
	}
	if req.GetHeader("ADDI-CALLBACK") != nil {
		addiCallback = req.GetHeader("ADDI-CALLBACK").Value()
		log.Info().Str("tid", tkey).
			Str("addCallback", addiCallback).
			Msg("[SIP_INVITE] ADDI-CALLBACK")
	}

	XS, err := s.Make_Dialog(CallID, trunk, ANI, DNIS, mapping, "standard", mapping.InboundAgent, forcedModels)
	if err != nil {
		res := sip.NewResponseFromRequest(req, 500, "Internal Server Error", nil)
		tx.Respond(res)
		tx.Terminate()
		return
	}

	XS.Invite = req

	if mapping.InboundAgent {
		XS.SetIsAgent(mapping.InboundAgent)
	}

	XS.ClientID = subclient.MasterKey

	XS.SubClientName = subclient.SubClientName
	if client, ok := Tables.Clients[subclient.MasterKey]; ok && client != nil {
		XS.ClientName = client.ClientName
	}
	// Update client ID for all service instances in PipelineA
	if XS.PipelineA != nil {
		if XS.PipelineA.SessionTRANSLATE != nil {
			XS.PipelineA.SessionTRANSLATE.SetClientInfo(XS.ClientID, subclient_id)
			log.Info().Str("client_id", XS.ClientID).Str("subclient_id", subclient_id).Msg("Updated PipelineA translation client info")
		}
		if XS.PipelineA.SessionTTS != nil {
			// Check if SetClientInfo method exists on the TTS interface
			if setter, ok := XS.PipelineA.SessionTTS.(interface {
				SetClientInfo(clientID, subClientID string)
			}); ok {
				setter.SetClientInfo(XS.ClientID, subclient_id)
				log.Info().Str("client_id", XS.ClientID).Str("subclient_id", subclient_id).Msg("Updated PipelineA TTS client info")
			}
		}
		if XS.PipelineA.SessionASR != nil {
			// Check if SetClientInfo method exists on the ASR interface
			if setter, ok := XS.PipelineA.SessionASR.(interface {
				SetClientInfo(clientID, subClientID string)
			}); ok {
				setter.SetClientInfo(XS.ClientID, subclient_id)
				log.Info().Str("client_id", XS.ClientID).Str("subclient_id", subclient_id).Msg("Updated PipelineA ASR client info")
			}
		}
	}
	XS.SubClientID = subclient_id
	XS.SubClientBucket = subclient.Bucket
	XS.OrigSIPTrunk = SiPTrunk.ID

	XS.JoinTransaction(tkey)

	if mapping.Transcription != "" {
		if Tables.TranscriptionProfiles[mapping.Transcription] != nil {
			XS.PipelineA.Profile_Transcription = Tables.TranscriptionProfiles[mapping.Transcription]
			XS.PipelineA.Set_TRANSCRIPTION(ANI)
			log.Info().Str("callid", XS.CallID).Str("tid", XS.TransactionID).Str("profile", mapping.Transcription).Msg("Assigned Transcription Profile")
		}
	}

	XS.SessionConn = XS.SessionBridge.BridgeJoin(CallID, XS)

	if XS.PipelineA.hasTTS() && XS.PipelineA.SessionTTS.Enabled() {
		greeting := XS.Profile_Directory.Greeting
		if len(greeting) > 0 {
			resp, err2 := XS.PipelineA.SessionTTS.SpeakLanguage(XS.Profile_Directory.Greeting, XS.Profile_Directory.GreetingCode, XS.Profile_Directory.GreetingModel)
			if err2 == nil && len(resp) > 58 {
				bb := XS.MakeSilence(320)
				XS.SessionBridge.PlayLocal(XS.SessionConn, bb, true, true)
				XS.SessionBridge.PlayLocal(XS.SessionConn, resp[160:], false, true)
			}
		}
	}

	XS.PipelineA.Init_SLM()

	force_contact := ""
	if SiPTrunk.RemoteIP == "" && SiPTrunk.TrunkPort > 0 {
		force_contact = s.Config.LocalIPAddress + ":" + strconv.Itoa(SiPTrunk.TrunkPort)
		log.Info().Str("force_contact", force_contact).Msg("Setting force contact - RemoteIP == NULL and RequireReg")
	}
	err, _ = XS.ReceiveInvite(req, tx, force_contact)
	if err != nil {
		panic(err)
	}

	if mapping.SingleChannelBridge == true {
		log.Info().Str("callid", CallID).Msgf("Single Channel Bridge")

		if XS.PipelineA == nil {
			log.Error().Str("callid", CallID).Msg("Cannot setup SingleChannelBridge: PipelineA is nil (dialog may be closed)")
			return
		}

		XS.PipelineA.SingleChannel = true
		XS.PipelineB = &XPipeline{}
		XS.PipelineB.SingleChannel = true
		XS.PipelineB.BChannel = true
		XS.PipelineB.Init(CallID+".b", ANI, DNIS, s, XS)
		XS.PipelineB.Set_Local_bykey(mapping.TargetId, "")
		XS.PipelineB.Set_Target_bykey(mapping.LanguageId)
	}

	XS.SendInitialSilenceFrame()
	XS.ProcessRTPNew()

	log.Info().Msgf("Call %s ANSWERED", CallID)

	if addiCallback != "" {
		mapping.Outbound = addiCallback
		mapping.OutboundTrunk = "local"
		mapping.OutboundAgent = true
		mapping.OutboundClose = true
	}

	if mapping.Outbound != "" {
		number := mapping.Outbound
		language_dialect := XS.PipelineA.TargetLanguage.Dialect_Id
		langauge_key := XS.PipelineA.TargetLanguage.ID

		number, _ = MakeTel164(number)

		log.Info().Str("telnumber", number).
			Str("target_dialect", language_dialect).
			Msg("Mapping requires bound Outbound Call")

		do := &CONFIG.SIPDialOut{}
		do.XS = XS
		do.SubClient = subclient_id
		do.Language_Dialect = language_dialect
		do.Language_Key = langauge_key
		do.Trunk = mapping.OutboundTrunk
		do.IsAgent = mapping.OutboundAgent
		do.Timeout = 30
		do.DNIS = number
		do.ANI = ANI
		do.WelcomeMessage = ""
		do.Announce = false

		s.Make_Outbound_Call(do)
	}
}

func (s *TranslationServer) SIP_ACK(trunk string, req *sip.Request, tx sip.ServerTransaction) {
	//if err := tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil)); err != nil {
	//	panic(err)
	//}
}

func (s *TranslationServer) SIP_OPTIONS(trunk string, req *sip.Request, tx sip.ServerTransaction) {
	if err := tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil)); err != nil {
		log.Error().Str("error", err.Error()).Msg("SIP OPTIONS")
	} else {
		log.Info().Str("trunk", trunk).Msg("SIP OPTIONS Received / OK")
	}
}

func (s *TranslationServer) SIP_BYE(trunk string, req *sip.Request, tx sip.ServerTransaction) {
	CallId := req.CallID().Value()
	log.Info().Str("callid", CallId).Msg("BYE Received")
	if err := tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil)); err != nil {
		panic(err)
	}

	XS := s.Calls[CallId]
	if XS != nil {
		if XS.BridgeID != "" {
			err := s.Bridge_Call_Exit(CallId, XS.BridgeID, XS)
			if err != nil {
				log.Error().Str("error", err.Error()).Msg("Bridge Call Exit")
			}
		}

		if s.metricsCollector != nil {
			trunkName := getTrunkNameFromID(XS.OrigSIPTrunk)
			s.metricsCollector.RecordCallEnd(XS.SubClientID, XS.OrigSIPTrunk, trunkName, XS.Profile_Directory.PhoneNumber, "inbound", "true", true)

		}
		XS.Close()
	}

	s.Calls[CallId] = nil
	delete(s.Calls, CallId)
	log.Info().Str("callid", CallId).Msg("Call terminated")

	var xx TOOLS.XScript
	xx = &TOOLS.SampleEndScript{}
	xx.SetInfo("CallInformation", &CONFIG.CallInfo{CallID: CallId, From: req.From().Address.User, To: req.To().Address.User, Length: 0, Source: req.From().Address.User, Target: req.To().Address.User})
	xx.Init()
}

func (s *TranslationServer) ReqHandler(trunk string, req *sip.Request, tx sip.ServerTransaction) {

	newTrunk := trunk
	trunkDetail := Tables.SIPTrunks[newTrunk]

	if trunkDetail == nil {
		log.Error().Str("trunk", newTrunk).Msg("Trunk not found")
		res := sip.NewResponseFromRequest(req, 500, "SIP Trunk Detail is empty", nil)
		tx.Respond(res)
		tx.Terminate()
		return
	}

	if !trunkDetail.IsDirect && req.Method == "INVITE" {
		newTrunk = s.SIP_DetermineTrunk(req, tx)
	}

	if newTrunk == "" {
		log.Error().Str("trunk", trunk).Msg("New SIP Trunk not found")
		res := sip.NewResponseFromRequest(req, 404, "Unable to determine SIP Trunk/Tenant", nil)
		tx.Respond(res)
		tx.Terminate()
		return
	}

	switch req.Method {
	case sip.INVITE:
		s.SIP_INVITE(newTrunk, req, tx)
	case sip.ACK:
		s.SIP_ACK(newTrunk, req, tx)
	case sip.BYE:
		s.SIP_BYE(newTrunk, req, tx)
	case sip.CANCEL:
	case sip.REGISTER:
	case sip.INFO:
	case sip.OPTIONS:
		s.SIP_OPTIONS(newTrunk, req, tx)
	case sip.UPDATE:
	case sip.NOTIFY:
	default:
		log.Info().Msg("Unhandled request")

	}
}

func (s *TranslationServer) Bridge_Call_Join(CallID string, BridgeCode string, XS *XServerDialog) (*Bridge, error) {
	log.Info().Str("callid", CallID).Str("code", BridgeCode).Msg("Joining Bridge")

	if Bridges[BridgeCode] == nil {
		Bridges[BridgeCode] = &Bridge{
			BridgeCode: BridgeCode,
			Bridge:     XS.SessionBridge,
		}
		XS.SessionBridge.SetBridgeCode(BridgeCode)
		log.Info().Str("callid", CallID).Str("code", BridgeCode).Msg("Joined Bridge")
		return Bridges[BridgeCode], nil

	} else {
		bb := Bridges[BridgeCode]
		assigned := false
		rtn := bb.Bridge.BridgeJoin(CallID, XS)
		if rtn == nil {
			// Failed to Connect to Bridge
			log.Error().Str("callid", CallID).Str("code", BridgeCode).Msg("Failed to join Bridge")

		} else {
			assigned = true
			XS.SessionConn = rtn
			XS.SessionBridge = bb.Bridge
		}

		if !assigned {
			log.Error().Str("code", BridgeCode).Msg("Bridge is full")
			return nil, fmt.Errorf("Bridge %s is full", BridgeCode)
		}
		log.Info().Str("callid", CallID).Str("code", BridgeCode).Msg("Joined Bridge")
		return bb, nil
	}
}

func (s *TranslationServer) Bridge_Call_Exit(CallID string, BridgeID string, XS *XServerDialog) error {
	log.Info().Msgf("Call %s exiting Bridge [%s]  ", CallID, BridgeID)
	if Bridges[BridgeID] == nil {
		log.Error().Msgf("Bridge %s does not exist", BridgeID)
		return fmt.Errorf("Bridge %s does not exist", BridgeID)
	}
	bb := Bridges[BridgeID]
	removed := false
	if bb != nil {
		bb.Bridge.BridgeLeave(XS.SessionConn)
		removed = true
	}

	if !removed {
		log.Error().Msgf("Call %s is not in Bridge %s", CallID, BridgeID)
		return fmt.Errorf("Call %s is not in Bridge %s", CallID, BridgeID)
	}
	log.Info().Msgf("Call %s exited Bridge [%s]  ", CallID, BridgeID)
	return nil
}

func (s *TranslationServer) DoTranslation(tid string, text string) {
	transaction := Transactions[tid]
	if transaction != nil {
		callid, call := s.Get_Caller_Leg(transaction)
		if call != nil {
			log.Info().Str("tid", tid).Str("callid", callid).Str("text", text).Msg("Text received for Caller via webSocket")
			resp := text
			var err error

			source_Dialect := call.PipelineB.LocalLanguage.Dialect_Id
			target_Dialect := call.PipelineA.TargetLanguage.Dialect_Id
			source_Country := Tables.Dialects[source_Dialect].CountryCode
			target_Country := Tables.Dialects[target_Dialect].CountryCode

			if call.PipelineA.SessionTRANSLATE.Enabled() && source_Country != target_Country {
				err, resp = call.PipelineA.SessionTRANSLATE.Translate(text)
			}
			if err != nil {
				log.Error().Err(err).Msg("Failed to translate")
			} else {
				resp, err := call.PipelineA.SessionTTS.Speak(resp)
				if err != nil {
					log.Error().Err(err).Msg("Failed to synthesize")
				} else {
					if resp != nil {
						call.PipelineA._dialog.SessionBridge.PlayRemote(call.PipelineA._dialog.SessionConn, resp[WAVHeaderSize:], false, true)
					}
				}
			}
		}
	}
}
