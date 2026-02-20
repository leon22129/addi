package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/GCPSecretManager"
	"context"
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
)

var secretKeys = []string{
	"GCP_PROJECT_ID",
	"DEEPL_ACCOUNT_KEY",
	"MODERNMT_API_KEY",
	"AWS_ACCESS_KEY_ID",
	"AWS_REGION",
	"AWS_SECRET_ACCESS_KEY",
	"MS_SPEECH_KEY",
	"MS_SPEECH_REGION",
}

func (s *TranslationServer) Load_Secrets_Into_Env() {
	var err error
	if s.IsSecretManager {
		err = s.Load_GCP_Secrets_Into_Env()
	} else {
		err = s.Load_Local_Secrets_Into_Env()
	}

	if err != nil {
		log.Error().Err(err).Msg("Failed to set secret env variables")
		log.Fatal().Msg("Terminating server startup due to critical secret loading failure")
	}
}

func (s *TranslationServer) Load_Local_Secrets_Into_Env() error {
	for _, key := range secretKeys {
		val := os.Getenv(key)
		if val == "" {
			log.Error().
				Str("key", key).
				Msg("Missing required environment variable")
			return fmt.Errorf("missing required environment variable: %s", key)
		}

		log.Info().
			Str("key", key).
			Msg("Successfully loaded environment variable")
	}

	return nil
}

func (s *TranslationServer) Load_GCP_Secrets_Into_Env() error {
	if s.Config.UseSecretMgr {
		return nil
	}

	ctx := context.Background()
	client, err := GCPSecretManager.NewSecret(ctx)
	if err != nil {
		s.Secret_Manager_Admin_Log("FAILED", err.Error())
		return fmt.Errorf("Failed to init GCPSecretManager Client: %w", err)
	}
	defer client.Close()

	if err := client.LoadSecretToEnv(ctx); err != nil {
		s.Secret_Manager_Admin_Log("FAILED", err.Error())
		return fmt.Errorf("Failed to Load Secret to Env: %w", err)
	}

	s.Secret_Manager_Admin_Log("Success", "")
	return nil
}

func (s *TranslationServer) Secret_Manager_Admin_Log(actionResult string, actionError string) {
	if s.Config.UseDB && s.db != nil {
		jsonStr := fmt.Sprintf(`{"GCP_PROJECT_ID":"%s", "SECRET_NAME":"%s"}`, s.Config.GCPProjectID, s.Config.SecretName)
		adminLog := &CONFIG.AdminLogs{
			ActionType:   "GET",
			ActionSource: "GCP Secret Manager",
			ActionData:   datatypes.JSON([]byte(jsonStr)),
			ActionResult: actionResult,
			ActionError:  actionError,
		}

		if err := s.db.Create(adminLog).Error; err != nil {
			log.Error().Err(err).Msg("Failed to add AdminLog")
		}
	} else {
		// Log to console instead since database is not available
		log.Info().
			Str("action", "Secret Manager").
			Str("result", actionResult).
			Str("error", actionError).
			Msg("Secret Manager operation log")
	}
}
