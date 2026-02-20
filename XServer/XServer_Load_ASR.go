package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/rs/zerolog/log"
)

func (s *TranslationServer) Load_ASRProfiles() {

	// ASRProfile Id will be GUID
	// MAP will be GUID
	// DIALECT CODE = UPPER CODE

	// ENGLISH - Nova 3
	Tables.ASRProfiles["EN_dgram3"] = &CONFIG.ASRProfile{
		ID:          "EN_dgram3",
		VendorID:    "dgram",
		DialectCode: "EN-US",
		MLModel:     "nova-3",
	}

	// ENGLISH - Nova 3
	Tables.ASRProfiles["EN_MEDICAL"] = &CONFIG.ASRProfile{
		ID:          "EN_MEDICAL",
		VendorID:    "dgram",
		DialectCode: "EN-US",
		MLModel:     "nova-3-medical",
	}

	// DUTCH
	Tables.ASRProfiles["NL-NL_dgram"] = &CONFIG.ASRProfile{
		ID:          "NL-NL_dgram",
		VendorID:    "dgram",
		DialectCode: "NL-NL",
		MLModel:     "nova-2",
	}

	// ARABIC
	Tables.ASRProfiles["AR-EG_google"] = &CONFIG.ASRProfile{
		ID:          "AR-EG_google",
		VendorID:    "google",
		DialectCode: "AR-EG",
		MLModel:     "latest-short",
	}

	// ENGLISH
	Tables.ASRProfiles["EN-US_microsoft"] = &CONFIG.ASRProfile{
		ID:          "EN-US_microsoft",
		VendorID:    "microsoft",
		DialectCode: "EN-US",
		MLModel:     "detailed",
	}

	// ENGLISH
	Tables.ASRProfiles["EN-US_google"] = &CONFIG.ASRProfile{
		ID:          "EN-US_google",
		VendorID:    "google",
		DialectCode: "EN-US",
		MLModel:     "telephony",
	}

	// ENGLISH
	Tables.ASRProfiles["EN-US_dgram"] = &CONFIG.ASRProfile{
		ID:          "EN-US_dgram",
		VendorID:    "dgram",
		DialectCode: "EN-US",
		MLModel:     "nova-2",
	}

	// ENGLISH
	Tables.ASRProfiles["EN-GB_dgram"] = &CONFIG.ASRProfile{
		ID:          "EN-GB_dgram",
		VendorID:    "dgram",
		DialectCode: "EN-GB",
		MLModel:     "nova-2",
	}

	// GERMAN
	Tables.ASRProfiles["DE-DE_google"] = &CONFIG.ASRProfile{
		ID:          "DE-DE_google",
		VendorID:    "google",
		DialectCode: "DE-DE",
		MLModel:     "telephony",
	}

	Tables.ASRProfiles["DE-DE_dgram"] = &CONFIG.ASRProfile{
		ID:          "DE-DE_dgram",
		VendorID:    "dgram",
		DialectCode: "DE-DE",
		MLModel:     "nova-2",
	}

	// SPANISH
	Tables.ASRProfiles["ES-ES_google"] = &CONFIG.ASRProfile{
		ID:          "ES-ES_google",
		VendorID:    "google",
		DialectCode: "ES-ES",
		MLModel:     "telephony",
	}

	Tables.ASRProfiles["ES-ES_dgram"] = &CONFIG.ASRProfile{
		ID:          "ES-ES_dgram",
		VendorID:    "dgram",
		DialectCode: "ES-ES",
		MLModel:     "nova-2",
	}

	Tables.ASRProfiles["ES-ES_microsoft"] = &CONFIG.ASRProfile{
		ID:          "ES-ES_microsoft",
		VendorID:    "microsoft",
		DialectCode: "ES-ES",
		MLModel:     "detailed",
	}

	Tables.ASRProfiles["ES-CO_dgram"] = &CONFIG.ASRProfile{
		ID:          "ES-CO_dgram",
		VendorID:    "dgram",
		DialectCode: "ES-CO",
		MLModel:     "nova-2",
	}

	// CHINESE
	Tables.ASRProfiles["ZH-CN_google"] = &CONFIG.ASRProfile{
		ID:          "ZH-CN_google",
		VendorID:    "google",
		DialectCode: "ZH-CN",
	}

	// FRENCH CANADIAN
	Tables.ASRProfiles["FR-CA_google"] = &CONFIG.ASRProfile{
		ID:          "FR-CA_google",
		VendorID:    "google",
		DialectCode: "FR-CA",
		MLModel:     "telephony",
	}

	Tables.ASRProfiles["FR-CA_dgram"] = &CONFIG.ASRProfile{
		ID:          "FR-CA_dgram",
		VendorID:    "dgram",
		DialectCode: "FR-CA",
		MLModel:     "nova-2",
	}

	Tables.ASRProfiles["FR-CA_microsoft"] = &CONFIG.ASRProfile{
		ID:          "FR-CA_microsoft",
		VendorID:    "microsoft",
		DialectCode: "FR-CA",
		MLModel:     "detailed",
	}

	// FRENCH
	Tables.ASRProfiles["FR-FR_google"] = &CONFIG.ASRProfile{
		ID:          "FR-FR_google",
		VendorID:    "google",
		DialectCode: "FR-FR",
		MLModel:     "telephony",
	}

	// FRENCH
	Tables.ASRProfiles["FR-FR_dgram"] = &CONFIG.ASRProfile{
		ID:          "FR-FR_dgram",
		VendorID:    "dgram",
		DialectCode: "FR-FR",
		MLModel:     "nova-2",
	}

	// HINDI
	Tables.ASRProfiles["HI-IN_google"] = &CONFIG.ASRProfile{
		ID:          "HI_IN_google",
		VendorID:    "google",
		DialectCode: "HI-IN",
		MLModel:     "telephony",
	}

	// TAGALOG
	Tables.ASRProfiles["FIL-PH_google"] = &CONFIG.ASRProfile{
		ID:          "FIL-PH_google",
		VendorID:    "google",
		DialectCode: "FIL-PH",
	}

	// PORTUGESE
	Tables.ASRProfiles["PT-BR_google"] = &CONFIG.ASRProfile{
		ID:          "PT-BR_google",
		VendorID:    "google",
		DialectCode: "PT-BR",
		MLModel:     "telephony",
	}

	Tables.ASRProfiles["PT-BR_dgram"] = &CONFIG.ASRProfile{
		ID:          "pt-BR_dgram",
		VendorID:    "dgram",
		DialectCode: "PT-BR",
		MLModel:     "nova-2",
	}

	// POLISH
	Tables.ASRProfiles["PL-PL_google"] = &CONFIG.ASRProfile{
		ID:          "PL-PL_google",
		VendorID:    "google",
		DialectCode: "PL-PL",
	}

	Tables.ASRProfiles["PL-PL_dgram"] = &CONFIG.ASRProfile{
		ID:          "PL-PL_dgram",
		VendorID:    "dgram",
		DialectCode: "PL-PL",
		MLModel:     "nova-2",
	}

	Tables.ASRProfiles["SK-SK_google"] = &CONFIG.ASRProfile{
		ID:          "SK-SK_google",
		VendorID:    "google",
		DialectCode: "SK-SK",
	}

	// KOREAN
	Tables.ASRProfiles["KO-KR_google"] = &CONFIG.ASRProfile{
		ID:          "KO-KR_google",
		VendorID:    "google",
		DialectCode: "KO-KR",
	}

	Tables.ASRProfiles["KO-KR_dgram"] = &CONFIG.ASRProfile{
		ID:          "KO-KR_dgram",
		VendorID:    "dgram",
		DialectCode: "KO-KR",
	}

	// Cantonese
	Tables.ASRProfiles["YUE-HK_google"] = &CONFIG.ASRProfile{
		ID:          "YUE-HK_google",
		VendorID:    "google",
		DialectCode: "YUE-HK",
	}

	// Finnish
	Tables.ASRProfiles["FI-FI_google"] = &CONFIG.ASRProfile{
		ID:          "FI-FI_google",
		VendorID:    "google",
		DialectCode: "FI-FI",
	}

	Tables.ASRProfiles["JA-JP_google"] = &CONFIG.ASRProfile{
		ID:          "JA-JP_google",
		VendorID:    "google",
		DialectCode: "JA-JP",
	}

	Tables.ASRProfiles["FI-FI_dgram"] = &CONFIG.ASRProfile{
		ID:          "FI-FI_dgram",
		VendorID:    "dgram",
		DialectCode: "FI-FI",
	}

	log.Info().Msgf("%d ASR Profiles loaded", len(Tables.ASRProfiles))
}
