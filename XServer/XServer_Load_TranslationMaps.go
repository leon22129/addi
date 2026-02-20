package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/google/uuid"
)

func (s *TranslationServer) Load_Translation_Maps() {

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[NL-NL]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[NL-NL]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "NL-NL",
		Profile:         "EN-NL_deepl",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[NL-NL]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[NL-NL]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[NL-NL]-[EN-US]"].Profile = "NL-EN_deepl"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[AR-EG]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[AR-EG]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "AR-EG",
		Profile:         "EN-AR-EG_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[AR-EG]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[AR-EG]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[AR-EG]-[EN-US]"].Profile = "AR-EG-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[ES-ES]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[ES-ES]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "ES-ES",
		Profile:         "EN-ES_aws",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[ES-ES]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[ES-ES]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[ES-ES]-[EN-US]"].Profile = "ES-EN_deepl"

	Tables.TranslationMaps["[test_subclient]-[EN-GB]-[ES-ES]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-GB]-[ES-ES]",
		SourceLanguage:  "EN-GB",
		TargetLanguage:  "ES-ES",
		Profile:         "EN-ES_deepl",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[ES-ES]-[EN-GB]"] = Tables.TranslationMaps["[test_subclient]-[EN-GB]-[ES-ES]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[ES-ES]-[EN-GB]"].Profile = "ES-EN_deepl"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[ES-CO]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[ES-CO]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "ES-CO",
		Profile:         "EN-ES-CO_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[ES-CO]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[ES-CO]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[ES-CO]-[EN-US]"].Profile = "ES-CO-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-GB]-[ES-CO]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-GB]-[ES-CO]",
		SourceLanguage:  "EN-GB",
		TargetLanguage:  "ES-CO",
		Profile:         "EN-ES-CO_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[ES-CO]-[EN-GB]"] = Tables.TranslationMaps["[test_subclient]-[EN-GB]-[ES-CO]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[ES-CO]-[EN-GB]"].Profile = "ES-CO-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[HI-IN]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[HI-IN]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "HI-IN",
		Profile:         "EN-HI_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[HI-IN]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[HI-IN]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[HI-IN]-[EN-US]"].Profile = "HI-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[FIL-PH]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[FIL-PH]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "FIL-PH",
		Profile:         "EN-FIL_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[FIL-PH]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[FIL-PH]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[FIL-PH]-[EN-US]"].Profile = "FIL-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[DE-DE]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[DE-DE]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "DE-DE",
		Profile:         "EN-DE_deepl",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[DE-DE]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[DE-DE]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[DE-DE]-[EN-US]"].Profile = "DE-EN_deepl"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[JA-JP]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[JA-JP]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "JA-JP",
		Profile:         "EN-JA_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[JA-JP]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[JA-JP]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[JA-JP]-[EN-US]"].Profile = "JA-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-FR]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[FR-FR]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "FR-FR",
		Profile:         "EN-FR_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[FR-FR]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-FR]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[FR-FR]-[EN-US]"].Profile = "FR-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-CA]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[FR-CA]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "FR-CA",
		Profile:         "EN-FR_modernmt",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[FR-CA]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-CA]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[FR-CA]-[EN-US]"].Profile = "FR-EN_modernmt"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-CA]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[FR-CA]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "FR-CA",
		Profile:         "EN-FR_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[FR-CA]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[FR-CA]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[FR-CA]-[EN-US]"].Profile = "FR-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[ZH-CN]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[ZH-CN]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "ZH-CN",
		Profile:         "EN-CN_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[ZH-CN]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[ZH-CN]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[ZH-CN]-[EN-US]"].Profile = "CN-EN_google"

	Tables.TranslationMaps["[test_subclient]-[EN-US]-[EN-GB]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[EN-GB]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "EN-GB",
		Profile:         "EN-EN_google",
		SkipTranslation: true,
	}
	Tables.TranslationMaps["[test_subclient]-[EN-GB]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[EN-GB]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[EN-GB]-[EN-US]"].Profile = "EN-EN_google"

	// PORTUGUESE
	Tables.TranslationMaps["[test_subclient]-[EN-US]-[PT-BR]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[PT-BR]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "PT-BR",
		Profile:         "EN-PT_deepl",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[PT-BR]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[PT-BR]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[PT-BR]-[EN-US]"].Profile = "PT-EN_deepl"

	// KOREAN
	Tables.TranslationMaps["[test_subclient]-[EN-US]-[KO-KR]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[KO-KR]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "KO-KR",
		Profile:         "EN-KO_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[KO-KR]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[KO-KR]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[KO-KR]-[EN-US]"].Profile = "KO-EN_google"

	// FINNISH
	Tables.TranslationMaps["[test_subclient]-[EN-US]-[FI-FI]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[FI-FI]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "FI-FI",
		Profile:         "EN-FI_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[FI-FI]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[FI-FI]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[FI-FI]-[EN-US]"].Profile = "FI-EN_google"

	// POLISH
	Tables.TranslationMaps["[test_subclient]-[EN-US]-[PL-PL]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[PL-PL]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "PL-PL",
		Profile:         "EN-PL_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[PL-PL]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[PL-PL]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[PL-PL]-[EN-US]"].Profile = "PL-EN_google"

	// SLOVAKIAN
	Tables.TranslationMaps["[test_subclient]-[EN-US]-[SK-SK]"] = &CONFIG.TranslationMap{
		ID:              uuid.New().String(),
		MapIndex:        "[EN-US]-[SK-SK]",
		SourceLanguage:  "EN-US",
		TargetLanguage:  "SK-SK",
		Profile:         "EN-SK_google",
		SkipTranslation: false,
	}
	Tables.TranslationMaps["[test_subclient]-[SK-SK]-[EN-US]"] = Tables.TranslationMaps["[test_subclient]-[EN-US]-[SK-SK]"].Swap()
	Tables.TranslationMaps["[test_subclient]-[SK-SK]-[EN-US]"].Profile = "SK-EN_google"

}
