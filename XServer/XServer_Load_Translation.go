package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"os"

	"github.com/rs/zerolog/log"
)

func (s *TranslationServer) Load_XProfiles() {

	googleAccount := os.Getenv("GCP_PROJECT_ID")
	if googleAccount == "" {
		log.Warn().Msg("GCP_PROJECT_ID environment variable is not set")
	}

	deepLAccount := os.Getenv("DEEPL_ACCOUNT_KEY")
	if deepLAccount == "" {
		log.Warn().Msg("DEEPL_ACCOUNT_KEY environment variable is not set")
	}

	modernmtAccount := os.Getenv("MODERNMT_API_KEY")
	if modernmtAccount == "" {
		log.Warn().Msg("MODERNMT_API_KEY environment variable is not set")
	}

	awsAccessKeyID := os.Getenv("AWS_ACCESS_KEY_ID")
	awsSecretAccessKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	if awsAccessKeyID == "" || awsSecretAccessKey == "" {
		log.Warn().Msg("AWS_ACCESS_KEY_ID or AWS_SECRET_ACCESS_KEY environment variable is not set")
	}
	awsAccount := awsAccessKeyID + ":" + awsSecretAccessKey

	Tables.TranslateProfiles["EN-NL_deepl"] = &CONFIG.XEngine{
		ID:             "EN-NL_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "EN-US",
		TargetDialect:  "NL-NL",
		SourceOverride: "EN",
		TargetOverride: "NL",
		VendorModel:    "",
	}

	Tables.TranslateProfiles["NL-EN_deepl"] = &CONFIG.XEngine{
		ID:             "NL-EN_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "NL-NL",
		SourceOverride: "NL",
		TargetDialect:  "EN-US",
		TargetOverride: "NL",
		VendorModel:    "",
	}

	// ARABIC
	Tables.TranslateProfiles["EN-AR-EG_google"] = &CONFIG.XEngine{
		ID:            "EN-AR-EG_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "AR-EG",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["AR-EG-EN_google"] = &CONFIG.XEngine{
		ID:            "AR-EG-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "AR-EG",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-FR_google"] = &CONFIG.XEngine{
		ID:            "EN-FR_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "FR-CA",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-FR_modernmt"] = &CONFIG.XEngine{
		ID:            "EN-FR_modernmt",
		VendorId:      "modernmt",
		VendorAccount: modernmtAccount,
		SourceDialect: "EN-US",
		TargetDialect: "FR-CA",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-EN_google"] = &CONFIG.XEngine{
		ID:            "EN-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "EN-GB",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["FR-EN_google"] = &CONFIG.XEngine{
		ID:            "FR-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "FR-CA",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["FR-EN_modernmt"] = &CONFIG.XEngine{
		ID:            "FR-EN_modernmt",
		VendorId:      "modernmt",
		VendorAccount: modernmtAccount,
		SourceDialect: "FR-CA",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-HI_google"] = &CONFIG.XEngine{
		ID:            "EN-HI_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "HI-IN",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["HI-EN_google"] = &CONFIG.XEngine{
		ID:            "HI-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "HI-IN",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-FIL_google"] = &CONFIG.XEngine{
		ID:            "EN-FILE_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "FIL-PH",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["FIL-EN_google"] = &CONFIG.XEngine{
		ID:            "FIL-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "FIL-PH",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-DE_google"] = &CONFIG.XEngine{
		ID:            "EN-DE_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "DE-DE",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["DE-EN_google"] = &CONFIG.XEngine{
		ID:            "DE-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "DE-DE",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-DE_deepl"] = &CONFIG.XEngine{
		ID:             "EN-DE_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "EN-US",
		SourceOverride: "EN",
		TargetDialect:  "DE-DE",
		TargetOverride: "DE",
		VendorModel:    "",
	}

	Tables.TranslateProfiles["DE-EN_deepl"] = &CONFIG.XEngine{
		ID:             "DE-EN_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "DE-DE",
		SourceOverride: "DE",
		TargetDialect:  "EN-US",
		TargetOverride: "EN",
		VendorModel:    "",
	}

	Tables.TranslateProfiles["EN-JA_google"] = &CONFIG.XEngine{
		ID:            "EN-JA_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "JA-JP",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["JA-EN_google"] = &CONFIG.XEngine{
		ID:            "JA-EN",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "JA-JP",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-CN_google"] = &CONFIG.XEngine{
		ID:            "EN-CN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "ZH-CN",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["CN-EN_google"] = &CONFIG.XEngine{
		ID:            "CN-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "ZH-CN",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//KOREAN
	Tables.TranslateProfiles["EN-KO_google"] = &CONFIG.XEngine{
		ID:            "EN-KO_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "KO-KR",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["KO-EN_google"] = &CONFIG.XEngine{
		ID:            "KO-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "KO-KR",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//PORTUGUESE
	Tables.TranslateProfiles["EN-PT_google"] = &CONFIG.XEngine{
		ID:            "EN-PT_gooqle",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "PT-BR",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["PT-EN_google"] = &CONFIG.XEngine{
		ID:            "PT-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "PT-BR",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//PORTUGUESE DEEPL
	Tables.TranslateProfiles["EN-PT_deepl"] = &CONFIG.XEngine{
		ID:             "EN-PT_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "EN-US",
		SourceOverride: "EN",
		TargetDialect:  "PT-BR",
		TargetOverride: "PT",
		VendorModel:    "",
	}

	Tables.TranslateProfiles["PT-EN_deepl"] = &CONFIG.XEngine{
		ID:             "PT-EN_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "PT-BR",
		SourceOverride: "PT",
		TargetDialect:  "EN-US",
		TargetOverride: "EN",
		VendorModel:    "",
	}

	//FINISH
	Tables.TranslateProfiles["EN-FI_google"] = &CONFIG.XEngine{
		ID:            "EN-FI_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "FI-FI",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["FI-EN_google"] = &CONFIG.XEngine{
		ID:            "FI-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "FI-FI",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//POLISH
	Tables.TranslateProfiles["EN-PL_google"] = &CONFIG.XEngine{
		ID:            "EN-PL_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "PL-PL",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["PL-EN_google"] = &CONFIG.XEngine{
		ID:            "pl-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "PL-PL",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//SPANISH
	Tables.TranslateProfiles["EN-ES_google"] = &CONFIG.XEngine{
		ID:            "EN-ES_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "ES-ES",
		VendorModel:   "",
	}

	//SPANISH
	Tables.TranslateProfiles["EN-ES_deepl"] = &CONFIG.XEngine{
		ID:             "EN-ES_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "EN-US",
		SourceOverride: "EN",
		TargetDialect:  "ES-ES",
		TargetOverride: "ES",
		VendorModel:    "",
	}

	Tables.TranslateProfiles["ES-EN_google"] = &CONFIG.XEngine{
		ID:            "ES-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "ES-ES",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["ES-EN_deepl"] = &CONFIG.XEngine{
		ID:             "ES-EN_deepl",
		VendorId:       "deepl",
		VendorAccount:  deepLAccount,
		SourceDialect:  "ES-ES",
		SourceOverride: "ES",
		TargetDialect:  "EN-US",
		TargetOverride: "EN",
		VendorModel:    "",
	}

	// COLUMBIAN
	Tables.TranslateProfiles["EN-ES-CO_google"] = &CONFIG.XEngine{
		ID:            "EN-ES-CO_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "ES-ES",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["ES-CO-EN_google"] = &CONFIG.XEngine{
		ID:            "ES-CO-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "ES-ES",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	//SLOVAKIAN
	Tables.TranslateProfiles["EN-SK_google"] = &CONFIG.XEngine{
		ID:            "EN-SK_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "EN-US",
		TargetDialect: "SK-SK",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["SK-EN_google"] = &CONFIG.XEngine{
		ID:            "SK-EN_google",
		VendorId:      "google",
		VendorAccount: googleAccount,
		SourceDialect: "SK-SK",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["EN-ES_aws"] = &CONFIG.XEngine{
		ID:            "EN-ES_aws",
		VendorId:      "aws",
		VendorAccount: awsAccount,
		SourceDialect: "EN-US",
		TargetDialect: "ES-ES",
		VendorModel:   "",
	}

	Tables.TranslateProfiles["ES-EN_aws"] = &CONFIG.XEngine{
		ID:            "ES-EN_aws",
		VendorId:      "aws",
		VendorAccount: awsAccount,
		SourceDialect: "ES-ES",
		TargetDialect: "EN-US",
		VendorModel:   "",
	}

	log.Info().Msgf("%d Translate Profiles loaded", len(Tables.TranslateProfiles))
}
