package XServer

import "Translator/XSERVICE/CONFIG"

func (s *TranslationServer) Load_Language_Maps() {
	subclient := "test_subclient"

	Tables.LanguageMaps["english_google"] = &CONFIG.LanguageMap{
		ID:          "english",
		MapName:     "English",
		SubClientId: subclient,
		Dialect_Id:  "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN-US_google",
		TTS_Id: "EN-US_google",
	}

	Tables.LanguageMaps["english_3"] = &CONFIG.LanguageMap{

		ID:         "english_3",
		MapName:    "English3",
		Dialect_Id: "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN_dgram3",
		TTS_Id: "EN-US_google",
	}

	Tables.LanguageMaps["english_medical"] = &CONFIG.LanguageMap{
		ID:         "english_medical",
		MapName:    "English",
		Dialect_Id: "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN_MEDICAL",
		TTS_Id: "EN-US_google",
	}

	Tables.LanguageMaps["dutch"] = &CONFIG.LanguageMap{
		ID:          "dutch",
		MapName:     "Dutch",
		SubClientId: subclient,
		Dialect_Id:  "NL-NL",
		//IdRegion: "nl",
		ASR_Id: "NL-NL_dgram",
		TTS_Id: "NL-NL_google",
	}

	Tables.LanguageMaps["arabic"] = &CONFIG.LanguageMap{
		ID:          "arabic",
		MapName:     "Arabic",
		SubClientId: subclient,
		Dialect_Id:  "AR-EG",
		//IdRegion: "ar",
		ASR_Id: "AR-EG_google",
		TTS_Id: "AR-XA_google",
	}

	Tables.LanguageMaps["english_aws"] = &CONFIG.LanguageMap{
		ID:          "english",
		MapName:     "English",
		SubClientId: subclient,
		Dialect_Id:  "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN-US_dgram",
		TTS_Id: "EN-US_aws",
	}

	Tables.LanguageMaps["english_microsoft"] = &CONFIG.LanguageMap{
		ID:          "english",
		MapName:     "English",
		SubClientId: subclient,
		Dialect_Id:  "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN-US_microsoft",
		TTS_Id: "EN-US_microsoft",
	}

	Tables.LanguageMaps["english"] = &CONFIG.LanguageMap{
		ID:          "english",
		MapName:     "English",
		SubClientId: subclient,
		Dialect_Id:  "EN-US",
		//IdRegion: "en",
		ASR_Id: "EN-US_dgram",
		TTS_Id: "EN-US_google",
	}

	Tables.LanguageMaps["columbian"] = &CONFIG.LanguageMap{
		ID:          "columbian",
		MapName:     "Columbian",
		SubClientId: subclient,
		Dialect_Id:  "ES-CO",
		//IdRegion: "es",
		ASR_Id: "ES-CO_dgram",
		TTS_Id: "ES-CO_google",
	}

	Tables.LanguageMaps["brit"] = &CONFIG.LanguageMap{
		ID:          "brit",
		MapName:     "British",
		SubClientId: subclient,
		Dialect_Id:  "EN-GB",
		//IdRegion: "en",
		ASR_Id: "EN-GB_dgram",
		TTS_Id: "EN-GB_google",
	}

	Tables.LanguageMaps["bloke"] = &CONFIG.LanguageMap{
		ID:          "bloke",
		MapName:     "Australian",
		SubClientId: subclient,
		Dialect_Id:  "EN-GB",
		//IdRegion: "en",
		ASR_Id: "EN-GB_dgram",
		TTS_Id: "EN-GB_google",
	}

	Tables.LanguageMaps["french"] = &CONFIG.LanguageMap{
		ID:          "french",
		MapName:     "French",
		SubClientId: subclient,
		Dialect_Id:  "FR-FR",
		//IdRegion: "fr",
		ASR_Id: "FR-FR_dgram",
		TTS_Id: "FR-FR_google",
	}

	Tables.LanguageMaps["french canadian"] = &CONFIG.LanguageMap{
		ID:          "french canadian",
		MapName:     "French_Canadian",
		SubClientId: subclient,
		Dialect_Id:  "FR-CA",
		//IdRegion: "fr",
		ASR_Id: "FR-CA_dgram",
		TTS_Id: "FR-CA_google",
	}

	Tables.LanguageMaps["french canadian_aws"] = &CONFIG.LanguageMap{
		ID:          "french canadian_aws",
		MapName:     "French_Canadian",
		SubClientId: subclient,
		Dialect_Id:  "FR-CA",
		//IdRegion: "fr",
		ASR_Id: "FR-CA_dgram",
		TTS_Id: "FR-CA_aws",
	}

	Tables.LanguageMaps["french canadian_microsoft"] = &CONFIG.LanguageMap{
		ID:          "french canadian_microsoft",
		MapName:     "French_Canadian",
		SubClientId: subclient,
		Dialect_Id:  "FR-CA",
		//IdRegion: "fr",
		ASR_Id: "FR-CA_microsoft",
		TTS_Id: "FR-CA_microsoft",
	}

	Tables.LanguageMaps["mandarin"] = &CONFIG.LanguageMap{
		ID:          "mandarin",
		MapName:     "Mandarin",
		SubClientId: subclient,
		Dialect_Id:  "ZH-CN",
		//IdRegion: "cmn",
		ASR_Id: "ZH-CN_google",
		TTS_Id: "ZH-CN_google",
	}

	Tables.LanguageMaps["cantonese"] = &CONFIG.LanguageMap{
		ID:          "cantonese",
		MapName:     "Cantonese",
		SubClientId: subclient,
		Dialect_Id:  "YUE-HK",
		//IdRegion: "yue",
		ASR_Id: "YUE-HK_google",
		TTS_Id: "YUE-HK_google",
	}

	Tables.LanguageMaps["spanish"] = &CONFIG.LanguageMap{
		ID:          "spanish",
		MapName:     "Spanish",
		SubClientId: subclient,
		Dialect_Id:  "ES-ES",
		//IdRegion: "es",
		ASR_Id: "ES-ES_dgram",
		TTS_Id: "ES-ES_google",
	}

	Tables.LanguageMaps["spanish_google"] = &CONFIG.LanguageMap{
		ID:          "spanish",
		MapName:     "Spanish",
		SubClientId: subclient,
		Dialect_Id:  "ES-ES",
		//IdRegion: "es",
		ASR_Id: "ES-ES_google",
		TTS_Id: "ES-ES_google",
	}

	Tables.LanguageMaps["spanish_aws"] = &CONFIG.LanguageMap{
		ID:          "spanish",
		MapName:     "Spanish",
		SubClientId: subclient,
		Dialect_Id:  "ES-ES",
		//IdRegion: "es",
		ASR_Id: "ES-ES_dgram",
		TTS_Id: "ES-ES_aws",
	}

	Tables.LanguageMaps["spanish_microsoft"] = &CONFIG.LanguageMap{
		ID:          "spanish",
		MapName:     "Spanish",
		SubClientId: subclient,
		Dialect_Id:  "ES-ES",
		//IdRegion: "es",
		ASR_Id: "ES-ES_microsoft",
		TTS_Id: "ES-ES_microsoft",
	}

	Tables.LanguageMaps["finnish"] = &CONFIG.LanguageMap{
		ID:          "finnish",
		MapName:     "Finnish",
		SubClientId: subclient,
		Dialect_Id:  "FI-FI",
		//IdRegion: "fi",
		ASR_Id: "FI-FI_dgram",
		TTS_Id: "FI-FI_google",
	}

	Tables.LanguageMaps["german"] = &CONFIG.LanguageMap{
		ID:          "german",
		MapName:     "german",
		SubClientId: subclient,
		Dialect_Id:  "DE-DE",
		//IdRegion: "de",
		ASR_Id: "DE-DE_dgram",
		TTS_Id: "DE-DE_google",
	}

	Tables.LanguageMaps["hindi"] = &CONFIG.LanguageMap{
		ID:          "hindi",
		MapName:     "Hindi",
		SubClientId: subclient,
		Dialect_Id:  "HI-IN",
		//IdRegion: "hi",
		ASR_Id: "HI-IN_google",
		TTS_Id: "HI-IN_google",
	}

	Tables.LanguageMaps["tagalog"] = &CONFIG.LanguageMap{
		ID:          "tagalog",
		MapName:     "Tagalog",
		SubClientId: subclient,
		Dialect_Id:  "FIL-PH",
		//IdRegion: "fil",
		ASR_Id: "FIL-PH_google",
		TTS_Id: "FIL-PH_google",
	}

	Tables.LanguageMaps["japanese"] = &CONFIG.LanguageMap{
		ID:          "japanese",
		MapName:     "Japanese",
		SubClientId: subclient,
		Dialect_Id:  "JA-JP",
		//IdRegion: "ja",
		ASR_Id: "JA-JP_google",
		TTS_Id: "JA-JP_google",
	}

	Tables.LanguageMaps["portuguese"] = &CONFIG.LanguageMap{
		ID:          "portuguese",
		MapName:     "Portuguese",
		SubClientId: subclient,
		Dialect_Id:  "PT-BR",
		//IdRegion: "pt",
		ASR_Id: "PT-BR_dgram",
		TTS_Id: "PT-BR_google",
	}

	Tables.LanguageMaps["korean"] = &CONFIG.LanguageMap{
		ID:          "korean",
		MapName:     "korean",
		SubClientId: subclient,
		Dialect_Id:  "KO-KR",
		//IdRegion: "ko",
		ASR_Id: "KO-KR_dgram",
		TTS_Id: "KO-KR_google",
	}

	Tables.LanguageMaps["polish"] = &CONFIG.LanguageMap{
		ID:          "polish",
		MapName:     "Polish",
		SubClientId: subclient,
		Dialect_Id:  "PL-PL",
		//IdRegion: "pl",
		ASR_Id: "PL-PL_dgram",
		TTS_Id: "PL-PL_google",
	}

	Tables.LanguageMaps["slovakian"] = &CONFIG.LanguageMap{
		ID:          "slovakian",
		MapName:     "Slovakian",
		SubClientId: subclient,
		Dialect_Id:  "SK-SK",
		//IdRegion: "sk",
		ASR_Id: "SK-SK_google",
		TTS_Id: "SK-SK_google",
	}
}
