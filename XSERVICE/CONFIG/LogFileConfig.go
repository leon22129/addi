package CONFIG

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type LogFileConfig struct {
	LogToFile          bool
	LogMaxTotalSize    string
	LogMaxFileSize     string
	LogDirectory       string
	LogFilenamePattern string
	LogFilePath        string
	LogRetentionDays   int
	LogLevel           string
}

func (l *LogFileConfig) Init() error {
	if logMaxTotalSize := os.Getenv("Log_Max_Total_Size"); logMaxTotalSize != "" {
		l.LogMaxTotalSize = logMaxTotalSize
	}
	if logMaxFileSize := os.Getenv("Log_Max_File_Size"); logMaxFileSize != "" {
		l.LogMaxFileSize = logMaxFileSize
	}
	if logDirectory := os.Getenv("Log_Directory"); logDirectory != "" {
		l.LogDirectory = logDirectory
	}
	if logFilenamePattern := os.Getenv("Log_Filename_Pattern"); logFilenamePattern != "" {
		l.LogFilenamePattern = logFilenamePattern
	}
	if logRetentionDays := os.Getenv("Log_Retention_Days"); logRetentionDays != "" {
		value, err := strconv.Atoi(logRetentionDays)
		if err != nil {
			return errors.New("log_retention_days is required")
		}

		l.LogRetentionDays = value
	}
	if logLevel := os.Getenv("Log_Level"); logLevel != "" {
		l.LogLevel = logLevel
	}

	return nil
}

func (l *LogFileConfig) Validation() error {
	// Parse sizes
	totalSize, err := l.ParseSize(l.LogMaxTotalSize)
	if err != nil {
		return fmt.Errorf("invalid LogMaxTotalSize: %w", err)
	}

	maxSize, err := l.ParseSize(l.LogMaxFileSize)
	if err != nil {
		return fmt.Errorf("invalid LogMaxFileSize: %w", err)
	}

	if totalSize < maxSize {
		return errors.New("LogMaxTotalSize must be greater than LogMaxFileSize")
	}

	// Validate LogRetentionDays
	if l.LogRetentionDays <= 0 {
		return errors.New("LogRetentionDays must be a positive integer")
	}

	// Validate LogLevel
	validLogLevels := []string{"debug", "info", "warn", "error", "fatal"}
	isValidLogLevel := false
	for _, level := range validLogLevels {
		if l.LogLevel == level {
			isValidLogLevel = true
			break
		}
	}
	if !isValidLogLevel {
		return fmt.Errorf("invalid LogLevel: %s. Valid values are: debug, info, warn, error, fatal", l.LogLevel)
	}

	// Validate LogFilenamePattern
	if l.LogFilenamePattern == "" || !strings.Contains(l.LogFilenamePattern, "%") {
		return errors.New("LogFilenamePattern must contain placeholders like '%Y', '%m', '%d', etc")
	}

	return nil
}

func (l *LogFileConfig) ParseSize(sizeStr string) (int64, error) {
	sizeStr = strings.ToUpper(strings.TrimSpace(sizeStr))
	re := regexp.MustCompile(`^(\d+)(KB|MB|GB)$`)
	matches := re.FindStringSubmatch(sizeStr)
	if len(matches) != 3 {
		return 0, fmt.Errorf("invalid size format: %s", sizeStr)
	}

	value, _ := strconv.Atoi(matches[1])
	unit := matches[2]

	multiplier := map[string]int64{"KB": 1024, "MB": 1024 * 1024, "GB": 1024 * 1024 * 1024}
	return int64(value) * multiplier[unit], nil
}

func (l *LogFileConfig) GetLogLevel() zerolog.Level {
	switch l.LogLevel {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}

func (l *LogFileConfig) GetLogFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (l *LogFileConfig) FormatFilenameFromPattern() {
	t := time.Now().UTC()
	replacer := strings.NewReplacer(
		"%Y", t.Format("2006"),
		"%m", t.Format("01"),
		"%d", t.Format("02"),
		"%H", t.Format("15"),
		"%M", t.Format("04"),
		"%S", t.Format("05"),
	)
	l.LogFilePath = l.LogDirectory + "/" + replacer.Replace(l.LogFilenamePattern)
}
