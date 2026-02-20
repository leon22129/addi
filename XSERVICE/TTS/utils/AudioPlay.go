package utils

import (
	"os"

	"github.com/rs/zerolog/log"
)

func SaveAudio(audioData []byte) {
	fileName := "aws_output.raw"
	err := os.WriteFile(fileName, audioData, 0644)
	if err != nil {
		log.Fatal().Err(err)
	}
}
