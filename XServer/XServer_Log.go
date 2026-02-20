package XServer

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

func (s *TranslationServer) Set_Logger() {
	if s.IsLog {
		if err := s.LogFile.Init(); err != nil {
			log.Fatal().Err(err).Msg("Failed to initialize log file rotation")
		}

		s.LogFile.Validation()
		s.LogFile.FormatFilenameFromPattern()

		maxParseSize, _ := s.LogFile.ParseSize(s.LogFile.LogMaxFileSize)

		logWriter := &lumberjack.Logger{
			Filename: s.LogFile.LogFilePath,
			MaxSize:  int(maxParseSize),
			MaxAge:   s.LogFile.LogRetentionDays,
		}

		log.Logger = zerolog.New(logWriter).With().Timestamp().Logger().Level(s.LogFile.GetLogLevel())
	} else {
		log.Logger = zerolog.New(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.StampMicro,
		}).With().Timestamp().Logger().Level(zerolog.InfoLevel)
	}
}
