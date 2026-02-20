package main

import (
	"Translator/XServer"
	"embed"
	"flag"
	"io/ioutil"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/rs/zerolog/log"
)

var (
	//go:embed resources
	res        embed.FS
	MainServer *XServer.TranslationServer
)

func main() {

	var configPath string
	var isDebug bool
	var isSecretManager bool
	var isLog bool
	var isRBAC bool

	// Define command-line flag for config path
	flag.StringVar(&configPath, "config", "", "Path to the configuration file (optional)")
	flag.BoolVar(&isDebug, "debug", false, "Flag to run DEBUG/Hard Coded (optional)")
	flag.BoolVar(&isSecretManager, "secret", true, "Flag to fetch secrets from GCP Secret Manager (optional)")
	flag.BoolVar(&isLog, "nolog", true, "Flat to enable file logging (optional)")
	flag.BoolVar(&isRBAC, "rbac", true, "Flag to enable RBAC (optional)")
	flag.Parse()

	// Determine config path.  Default to current directory + config.json
	if configPath == "" {
		currentDir, err := os.Getwd()
		if err != nil {
			log.Fatal().Msgf("Error getting current directory: %v", err)
		}
		configPath = filepath.Join(currentDir, "config.json")
		log.Info().Msgf("Using default config path: %s", configPath) // Informative message
	} else {
		log.Info().Msgf("Using specified config path: %s", configPath) // Informative message
	}

	// Check if the file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatal().Msgf("Config file not found: %v", configPath)
	}

	// Read and parse the config file
	_, err := ioutil.ReadFile(configPath)
	if err != nil {
		log.Fatal().Msgf("Error reading config file: %v", err)
	}

	X := &XServer.TranslationServer{}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info().Msg("Received shutdown signal")
		if X != nil {
			X.GracefulShutdownWithMetrics()
		}
		os.Exit(0)
	}()

	MainServer = X
	MainServer.IsDebug = isDebug
	MainServer.IsSecretManager = isSecretManager
	MainServer.IsLog = isLog
	MainServer.IsRBAC = isRBAC

	MainServer.RES = &res

	X.ConfigAddress = configPath

	beep, _ := res.ReadFile("resources/censor-beep-ulaw.wav")
	log.Info().Int("size", len(beep)).Str("name", "censor-beep-ulaw").Msg("Read Embedded File")
	X.BEEP = beep

	X.Setup()

}
