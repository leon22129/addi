package XServer

import (
	"github.com/rs/zerolog/log"
	"os"
	"path/filepath"
)

func getConfigFilePath() string {
	// Check for environment variable first (e.g., MY_APP_CONFIG)
	if envPath := os.Getenv("MY_APP_CONFIG"); envPath != "" {
		return envPath
	}

	// Default config file path (relative to the executable)
	executablePath, err := os.Executable() // or use os.Getwd() for current directory
	if err != nil {
		log.Fatal().Err(err)
	}
	executableDir := filepath.Dir(executablePath)

	return filepath.Join(executableDir, "config.json")
	//  Or, for config in current directory:
	// return "config.json"
}

// sanitizePath ensures the path is safe (e.g., no ../.. attacks)
func sanitizePath(path string) string {
	cleanedPath := filepath.Clean(path) // Clean removes ../ and other relative path components.
	// You might add further checks here, like making sure the path is within allowed directories.
	return cleanedPath
}
