package XServer

import "Translator/XSERVICE/CONFIG"

func (s *TranslationServer) Load_Country_Maps() {

	Tables.Countries["EN"] = &CONFIG.Country{
		ID:          "US",
		CountryName: "USA",
	}

	Tables.Countries["ES"] = &CONFIG.Country{
		ID:          "ES",
		CountryName: "SPAIN",
	}

	Tables.Countries["FR"] = &CONFIG.Country{
		ID:          "FR",
		CountryName: "FRANCE",
	}

	Tables.Countries["DE"] = &CONFIG.Country{
		ID:          "DE",
		CountryName: "GERMANY",
	}

	Tables.Countries["IT"] = &CONFIG.Country{
		ID:          "IT",
		CountryName: "ITALY",
	}

	Tables.Countries["PT"] = &CONFIG.Country{
		ID:          "PT",
		CountryName: "PORTUGAL",
	}

}

func (s *TranslationServer) Load_Dialect_Maps() {

	Tables.Dialects["EN-US"] = &CONFIG.Dialect{
		ID:          "EN-US",
		DialectName: "English (US)",
		CountryCode: "US",
		DialectCode: "en-US",
		DisplayCode: "en-US",
	}

	Tables.Dialects["EN-GB"] = &CONFIG.Dialect{
		ID:          "EN-GB",
		DialectName: "English (UK)",
		CountryCode: "GB",
		DialectCode: "en-GB",
		DisplayCode: "en-GB",
	}

	Tables.Dialects["ES-ES"] = &CONFIG.Dialect{
		ID:          "ES-ES",
		DialectName: "Spanish (Spain)",
		CountryCode: "ES",
		DialectCode: "es-ES",
		DisplayCode: "es-ES",
	}

	Tables.Dialects["ES-CO"] = &CONFIG.Dialect{
		ID:          "ES-CO",
		DialectName: "Spanish (Columbia)",
		CountryCode: "CO",
		DialectCode: "es-CO",
		DisplayCode: "es-CO",
	}

	Tables.Dialects["FR-FR"] = &CONFIG.Dialect{
		ID:          "FR-FR",
		DialectName: "French (France)",
		CountryCode: "FR",
		DialectCode: "fr-FR",
		DisplayCode: "fr-FR",
	}

	Tables.Dialects["FR-CA"] = &CONFIG.Dialect{
		ID:          "FR-CA",
		DialectName: "French (Canada)",
		CountryCode: "CA",
		DialectCode: "fr-CA",
		DisplayCode: "fr-CA",
	}

	Tables.Dialects["DE-DE"] = &CONFIG.Dialect{
		ID:          "DE-DE",
		DialectName: "German (Germany)",
		CountryCode: "DE",
		DialectCode: "de-DE",
		DisplayCode: "de-DE",
	}

	Tables.Dialects["AR-EG"] = &CONFIG.Dialect{
		ID:          "AR-EG",
		DialectName: "Arabic (Egypt)",
		CountryCode: "EG",
		DialectCode: "ar-EG",
		DisplayCode: "ar-EG",
	}

	Tables.Dialects["HI-IN"] = &CONFIG.Dialect{
		ID:          "HI-IN",
		DialectName: "Hindi (India)",
		CountryCode: "IN",
		DialectCode: "hi-IN",
		DisplayCode: "hi-IN",
	}

	Tables.Dialects["FIL-PH"] = &CONFIG.Dialect{
		ID:          "FIL-PH",
		DialectName: "Filipino (Philippines)",
		CountryCode: "PH",
		DialectCode: "fil-PH",
		DisplayCode: "fil-PH",
	}

	Tables.Dialects["JA-JP"] = &CONFIG.Dialect{
		ID:          "JA-JP",
		DialectName: "Japanese (Japan)",
		CountryCode: "JP",
		DialectCode: "ja-JP",
		DisplayCode: "ja-JP",
	}

	Tables.Dialects["PT-BR"] = &CONFIG.Dialect{
		ID:          "PT-BR",
		DialectName: "Portuguese (Brazil)",
		CountryCode: "BR",
		DialectCode: "pt-BR",
		DisplayCode: "pt-BR",
	}

	Tables.Dialects["FI-FI"] = &CONFIG.Dialect{
		ID:          "FI-FI",
		DialectName: "Finnish (Finaland)",
		CountryCode: "FI",
		DialectCode: "fi-FI",
		DisplayCode: "fi-FI",
	}

	Tables.Dialects["PL-PL"] = &CONFIG.Dialect{
		ID:          "PL-PL",
		DialectName: "Polish (Poland)",
		CountryCode: "PL",
		DialectCode: "pl-PL",
		DisplayCode: "pl-PL",
	}

	Tables.Dialects["SK-SK"] = &CONFIG.Dialect{
		ID:          "SK-SK",
		DialectName: "Slovak (Slovakia)",
		CountryCode: "SK",
		DialectCode: "sk-SK",
		DisplayCode: "sk-SK",
	}

	Tables.Dialects["NL-NL"] = &CONFIG.Dialect{
		ID:          "NL-NL",
		DialectName: "Dutch (Netherlands)",
		CountryCode: "NL",
		DialectCode: "nl-NL",
		DisplayCode: "nl-NL",
	}

	// Mandarin
	Tables.Dialects["ZH-CN"] = &CONFIG.Dialect{
		ID:          "ZH-CN",
		DialectName: "Simplified (Chinese)",
		CountryCode: "CN",
		DialectCode: "zh",
		DisplayCode: "zh-CN",
	}

	// Contonese
	Tables.Dialects["YUE-HK"] = &CONFIG.Dialect{
		ID:          "YUE-HK",
		DialectName: "Cantonese (Hong Kong)",
		CountryCode: "CN",
		DialectCode: "yue",
		DisplayCode: "YUE-HK",
	}

	Tables.Dialects["KO-KR"] = &CONFIG.Dialect{
		ID:          "KO-KR",
		DialectName: "Korean (Korea)",
		CountryCode: "KR",
		DialectCode: "ko",
		DisplayCode: "KO-KR",
	}
}
