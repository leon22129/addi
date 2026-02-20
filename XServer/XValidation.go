package XServer

import "github.com/rs/zerolog/log"

func DoValidate_Translation_Maps() bool {
	passed := true

	for k, v := range Tables.TranslationMaps {
		if Tables.Dialects[v.SourceLanguage] == nil {
			passed = false
			log.Warn().Str("key", k).Str("SourceLanguageDialect", v.SourceLanguage).Msg("TranslationMap Missing Dialect")
		}

		if Tables.Dialects[v.TargetLanguage] == nil {
			passed = false
			log.Warn().Str("key", k).Str("TargetLanguageDialect", v.TargetLanguage).Msg("TranslationMap Missing Dialect")
		}

		if Tables.TranslateProfiles[v.Profile] == nil {
			passed = false
			log.Warn().Str("key", k).Str("TranslationProfileKey", v.Profile).Msg("TranslationMap Missing TranslationProfile")
		}
	}
	return passed
}

func DoValidate_TranslationProfiles() bool {
	passed := true

	for k, v := range Tables.TranslateProfiles {
		if Tables.Dialects[v.SourceDialect] == nil {
			passed = false
			log.Warn().Str("key", k).Str("SourceLanguageDialect", v.SourceDialect).Msg("Translations Missing Dialect")
		}
		if Tables.Dialects[v.TargetDialect] == nil {
			passed = false
			log.Warn().Str("key", k).Str("TargetLanguageDialect", v.TargetDialect).Msg("Translations Missing Dialect")
		}
	}
	return passed
}

func DoValidate_Language_Maps() bool {
	passed := true

	for k, v := range Tables.LanguageMaps {
		if Tables.Dialects[v.Dialect_Id] == nil {
			passed = false
			log.Warn().Str("key", k).Str("Dialect_Id", v.Dialect_Id).Msg("LanguageMap Missing Dialect")
		}

		if Tables.TTSProfiles[v.TTS_Id] == nil {
			passed = false
			log.Warn().Str("key", k).Str("TTSProfileID", v.TTS_Id).Msg("LanguageMap Missing TTSProfile")
		}
		if Tables.ASRProfiles[v.ASR_Id] == nil {
			passed = false
			log.Warn().Str("key", k).Str("ASRProfileID", v.ASR_Id).Msg("LanguageMap Missing ASRProfile")
		}
	}
	return passed
}

func DoValidate_Directory() bool {
	passed := true

	for k, v := range Tables.ClientTelMapping {
		for k2, v2 := range v.TelNumbers {
			if Tables.LanguageMaps[v2.LanguageId] == nil {
				passed = false
				log.Warn().Str("subclient", k).
					Str("key", k2).
					Str("LanguageId", v2.LanguageId).Msg("Directory Missing Language TranslationMap")
			}
			if Tables.LanguageMaps[v2.TargetId] == nil {
				passed = false
				log.Warn().Str("subclient", k).
					Str("key", k2).
					Str("LanguageId", v2.TargetId).Msg("Directory Missing Target TranslationMap")
			}
		}
	}
	return passed
}
