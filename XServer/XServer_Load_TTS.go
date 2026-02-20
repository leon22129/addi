package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/rs/zerolog/log"
)

func (s *TranslationServer) Load_TTSProfiles() {

	Tables.TTSProfiles["NL-NL_google"] = &CONFIG.TTSProfile{
		Id:          "NL-NL_google",
		Description: "Google TTS NL-NL",
		VendorId:    "google",
		DialectCode: "NL-NL",
		VendorModel: "nl-NL-Chirp3-HD-Leda",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["AR-XA_google"] = &CONFIG.TTSProfile{
		Id:          "AR-XA_google",
		Description: "Google TTS AR-XA",
		VendorId:    "google",
		DialectCode: "AR-XA",
		VendorModel: "ar-XA-Chirp3-HD-Charon",
		Gender:      "MALE",
	}

	Tables.TTSProfiles["EN-US_google"] = &CONFIG.TTSProfile{
		Id:          "EN-US_google",
		Description: "Google TTS EN-US",
		VendorId:    "google",
		DialectCode: "EN-US",
		VendorModel: "en-US-Journey-F",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-FR_google"] = &CONFIG.TTSProfile{
		Id:          "FR-FR_google",
		Description: "Google TTS FR",
		VendorId:    "google",
		DialectCode: "FR-FR",
		VendorModel: "fr-FR-Wavenet-C",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-CA_google"] = &CONFIG.TTSProfile{
		Id:          "FR-CA_google",
		Description: "Google TTS FR-CA",
		VendorId:    "google",
		DialectCode: "FR-CA",
		VendorModel: "fr-CA-Wavenet-C",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["HI-IN_google"] = &CONFIG.TTSProfile{
		Id:          "HI-IN_google",
		Description: "Google TTS HI-IN",
		VendorId:    "google",
		DialectCode: "HI-IN",
		VendorModel: "hi-IN-Wavenet-E",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["DE-DE_google"] = &CONFIG.TTSProfile{
		Id:          "DE-DE_google",
		Description: "Google TTS DE",
		VendorId:    "google",
		DialectCode: "DE-DE",
		VendorModel: "de-DE-Journey-F",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["JA-JP_google"] = &CONFIG.TTSProfile{
		Id:          "JA-JP_google",
		Description: "Google TTS JP",
		VendorId:    "google",
		DialectCode: "JA-JP",
		VendorModel: "ja-JP-Wavenet-B",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ZH-CN_google"] = &CONFIG.TTSProfile{
		Id:          "ZH-CN_google",
		Description: "Google TTS CN",
		VendorId:    "google",
		DialectCode: "ZH-CN",
		VendorModel: "cmn-TW-Wavenet-A",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["YUE-HK_google"] = &CONFIG.TTSProfile{
		Id:          "YUE-HK_google",
		Description: "Google TTS YUE",
		VendorId:    "google",
		DialectCode: "YUE-HK",
		VendorModel: "yue-HK-Standard-A",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FI-FI_google"] = &CONFIG.TTSProfile{
		Id:          "FI-FI_google",
		Description: "Google TTS FI",
		VendorId:    "google",
		DialectCode: "FI-FI",
		VendorModel: "fi-FI-Wavenet-A",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ES-ES_google"] = &CONFIG.TTSProfile{
		Id:          "ES-ES_google",
		Description: "Google TTS ES",
		VendorId:    "google",
		DialectCode: "ES-ES",
		VendorModel: "es-ES-Neural2-E",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ES-CO_google"] = &CONFIG.TTSProfile{
		Id:          "ES-CO_google",
		Description: "Google TTS ES",
		VendorId:    "google",
		DialectCode: "ES-ES",
		VendorModel: "es-ES-Neural2-E",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FIL-PH_google"] = &CONFIG.TTSProfile{
		Id:          "FIL-PH_google",
		Description: "Google TTS FIL",
		VendorId:    "google",
		DialectCode: "FIL-PH",
		VendorModel: "fil-ph-Neural2-A",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["EN-GB_google"] = &CONFIG.TTSProfile{
		Id:          "EN-GB_google",
		Description: "Google TTS EN",
		VendorId:    "google",
		DialectCode: "EN-GB",
		VendorModel: "en-GB-Neural2-F",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["EN-AU_google"] = &CONFIG.TTSProfile{
		Id:          "EN-AU_google",
		Description: "Google TTS EN",
		VendorId:    "google",
		DialectCode: "EN-AU",
		VendorModel: "en-AU-News-E",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PT-BR_google"] = &CONFIG.TTSProfile{
		Id:          "PT-BR_google",
		Description: "Google TTS PT",
		VendorId:    "google",
		DialectCode: "PT-BR",
		VendorModel: "pt-BR-Neural2-C",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["KO-KR_google"] = &CONFIG.TTSProfile{
		Id:          "KO-KR_google",
		Description: "Google TTS KR",
		VendorId:    "google",
		DialectCode: "KO-KR",
		VendorModel: "ko-KR-Neural2-B",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PL-PL_google"] = &CONFIG.TTSProfile{
		Id:          "PL-PL_google",
		Description: "Google TTS PL",
		VendorId:    "google",
		DialectCode: "PL-PL",
		VendorModel: "pl-PL-Wavenet-D",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["SK-SK_google"] = &CONFIG.TTSProfile{
		Id:          "SK-SK_google",
		Description: "Google TTS SK",
		VendorId:    "google",
		DialectCode: "SK-SK",
		VendorModel: "sk-SK-Wavenet-A",
		Gender:      "FEMALE",
	}

	// AWS

	Tables.TTSProfiles["EN-US_aws"] = &CONFIG.TTSProfile{
		Id:          "EN-US_aws",
		Description: "AWS TTS EN",
		VendorId:    "aws",
		DialectCode: "EN-US",
		VendorModel: "Joanna",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-FR_aws"] = &CONFIG.TTSProfile{
		Id:          "FR-FR_aws",
		Description: "AWS TTS FR-FR",
		VendorId:    "aws",
		DialectCode: "FR-FR",
		VendorModel: "Lea",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-CA_aws"] = &CONFIG.TTSProfile{
		Id:          "FR-CA_aws",
		Description: "AWS TTS FR-CA",
		VendorId:    "aws",
		DialectCode: "FR-CA",
		VendorModel: "Chantal",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["HI-IN_aws"] = &CONFIG.TTSProfile{
		Id:          "HI-IN_aws",
		Description: "AWS TTS HI-IN",
		VendorId:    "aws",
		DialectCode: "HI-IN",
		VendorModel: "Aditi",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["DE-DE_aws"] = &CONFIG.TTSProfile{
		Id:          "DE-DE_aws",
		Description: "AWS TTS DE-DE",
		VendorId:    "aws",
		DialectCode: "DE-DE",
		VendorModel: "Vicki",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["JA-JP_aws"] = &CONFIG.TTSProfile{
		Id:          "JA-JP_aws",
		Description: "AWS TTS JP",
		VendorId:    "aws",
		DialectCode: "JA-JP",
		VendorModel: "Takumi",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FI-FI_aws"] = &CONFIG.TTSProfile{
		Id:          "FI-FI_aws",
		Description: "AWS TTS FI-FI",
		VendorId:    "aws",
		DialectCode: "FI-FI",
		VendorModel: "Suvi",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ES-ES_aws"] = &CONFIG.TTSProfile{
		Id:          "ES-ES_aws",
		Description: "AWS TTS ES-ES",
		VendorId:    "aws",
		DialectCode: "ES-ES",
		VendorModel: "Lucia",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["EN-GB_aws"] = &CONFIG.TTSProfile{
		Id:                  "EN-GB_aws",
		Description:         "AWS TTS EN-GB",
		VendorId:            "aws",
		DialectCode:         "EN-GB",
		AlternateIdentifier: "en-GB-WLS",
		VendorModel:         "Geraint",
		Gender:              "FEMALE",
	}

	Tables.TTSProfiles["EN-AU_aws"] = &CONFIG.TTSProfile{
		Id:          "EN-AU_aws",
		Description: "AWS TTS EN-AU",
		VendorId:    "aws",
		DialectCode: "EN-AU",
		VendorModel: "Nicole",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PT-BR_aws"] = &CONFIG.TTSProfile{
		Id:          "PT-BR_aws",
		Description: "AWS TTS PT-BR",
		VendorId:    "aws",
		DialectCode: "PT-BR",
		VendorModel: "Vitoria",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["KO-KR_aws"] = &CONFIG.TTSProfile{
		Id:          "KO-KR_aws",
		Description: "AWS TTS KO-KR",
		VendorId:    "aws",
		DialectCode: "KO-KR",
		VendorModel: "Seoyeon",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PL-PL_aws"] = &CONFIG.TTSProfile{
		Id:          "PL-PL_aws",
		Description: "AWS TTS PL-PL",
		VendorId:    "aws",
		DialectCode: "PL-PL",
		VendorModel: "Maja",
	}

	Tables.TTSProfiles["EN-US_microsoft"] = &CONFIG.TTSProfile{
		Id:          "EN-US_microsoft",
		Description: "Microsoft TTS EN-US",
		VendorId:    "microsoft",
		DialectCode: "EN-US",
		VendorModel: "en-US-AvaMultilingualNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-FR_microsoft"] = &CONFIG.TTSProfile{
		Id:          "FR-FR_microsoft",
		Description: "Microsoft TTS FR-FR",
		VendorId:    "microsoft",
		DialectCode: "FR-FR",
		VendorModel: "fr-FR-DeniseNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FR-CA_microsoft"] = &CONFIG.TTSProfile{
		Id:          "FR-CA_microsoft",
		Description: "Microsoft TTS FR-CA",
		VendorId:    "microsoft",
		DialectCode: "FR-CA",
		VendorModel: "fr-CA-SylvieNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["HI-IN_microsoft"] = &CONFIG.TTSProfile{
		Id:          "HI-IN_microsoft",
		Description: "Microsoft TTS HI-IN",
		VendorId:    "microsoft",
		DialectCode: "HI-IN",
		VendorModel: "hi-IN-AaravNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["DE-DE_microsoft"] = &CONFIG.TTSProfile{
		Id:          "DE-DE_microsoft",
		Description: "Microsoft TTS DE-DE",
		VendorId:    "microsoft",
		DialectCode: "DE-DE",
		VendorModel: "de-DE-KatjaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["JA-JP_microsoft"] = &CONFIG.TTSProfile{
		Id:          "JA-JP_microsoft",
		Description: "Microsoft TTS JA-JP",
		VendorId:    "microsoft",
		DialectCode: "JA-JP",
		VendorModel: "ja-JP-NanamiNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["CMN-TW_microsoft"] = &CONFIG.TTSProfile{
		Id:          "CMN-TW_microsoft",
		Description: "Microsoft TTS CMN-TW",
		VendorId:    "microsoft",
		DialectCode: "ZH-TW",
		VendorModel: "zh-TW-HsiaoChenNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["YUE-HK_microsoft"] = &CONFIG.TTSProfile{
		Id:          "YUE-CN_microsoft",
		Description: "Microsoft TTS YUE-CN",
		VendorId:    "microsoft",
		DialectCode: "YUE-CN",
		VendorModel: "yue-CN-XiaoMinNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FI-FI_microsoft"] = &CONFIG.TTSProfile{
		Id:          "FI-FI_microsoft",
		Description: "Microsoft TTS FI-FI",
		VendorId:    "microsoft",
		DialectCode: "FI-FI",
		VendorModel: "fi-FI-SelmaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ES-ES_microsoft"] = &CONFIG.TTSProfile{
		Id:          "ES-ES_microsoft",
		Description: "Microsoft TTS ES-ES",
		VendorId:    "microsoft",
		DialectCode: "ES-ES",
		VendorModel: "es-ES-ElviraNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["ES-CO_microsoft"] = &CONFIG.TTSProfile{
		Id:          "ES-CO_microsoft",
		Description: "Microsoft TTS ES-CO",
		VendorId:    "microsoft",
		DialectCode: "ES-CO",
		VendorModel: "es-CO-SalomeNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["FIL-PH_microsoft"] = &CONFIG.TTSProfile{
		Id:          "FIL-PH_microsoft",
		Description: "Microsoft TTS FIL-PH",
		VendorId:    "microsoft",
		DialectCode: "FIL-PH",
		VendorModel: "fil-PH-BlessicaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["EN-GB_microsoft"] = &CONFIG.TTSProfile{
		Id:          "EN-GB_microsoft",
		Description: "Microsoft TTS EN-GB",
		VendorId:    "microsoft",
		DialectCode: "EN-GB",
		VendorModel: "en-GB-SoniaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["EN-AU_microsoft"] = &CONFIG.TTSProfile{
		Id:          "EN-AU_microsoft",
		Description: "Microsoft TTS EN-AU",
		VendorId:    "microsoft",
		DialectCode: "EN-AU",
		VendorModel: "en-AU-NatashaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PT-BR_microsoft"] = &CONFIG.TTSProfile{
		Id:          "PT-BR_microsoft",
		Description: "Microsoft TTS PT-BR",
		VendorId:    "microsoft",
		DialectCode: "PT-BR",
		VendorModel: "pt-BR-FranciscaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["KO-KR_microsoft"] = &CONFIG.TTSProfile{
		Id:          "KO-KR_microsoft",
		Description: "Microsoft TTS KO-KR",
		VendorId:    "microsoft",
		DialectCode: "KO-KR",
		VendorModel: "ko-KR-SunHiNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["PL-PL_microsoft"] = &CONFIG.TTSProfile{
		Id:          "PL-PL_microsoft",
		Description: "Microsoft TTS PL-PL",
		VendorId:    "microsoft",
		DialectCode: "PL-PL",
		VendorModel: "pl-PL-AgnieszkaNeural",
		Gender:      "FEMALE",
	}

	Tables.TTSProfiles["SK-SK_microsoft"] = &CONFIG.TTSProfile{
		Id:          "SK-SK_microsoft",
		Description: "Microsoft TTS SK",
		VendorId:    "microsoft",
		DialectCode: "SK-SK",
		VendorModel: "sk-SK-ViktoriaNeural",
		Gender:      "FEMALE",
	}

	log.Info().Msgf("%d TTS Profiles loaded", len(Tables.TTSProfiles))
}
