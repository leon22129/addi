package XServer

import (
	"Translator/XSERVICE/ASR"
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/LLM"
	"Translator/XSERVICE/SMS"
	"Translator/XSERVICE/TOOLS"
	XSCRIPT "Translator/XSERVICE/TRANSCRIPTION"
	"Translator/XSERVICE/TRANSLATION"
	"Translator/XSERVICE/TTS"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/zaf/g711"
)

type XPipeline struct {
	CallID string

	ANI  string
	DNIS string

	Closing bool

	SingleChannel    bool
	BChannel         bool
	ConfidenceMargin float32

	Profile_ASR           *CONFIG.ASRProfile
	Profile_TTS           *CONFIG.TTSProfile
	Profile_Translate     *CONFIG.XEngine
	Profile_Transcription *CONFIG.TranscriptionProfile

	SessionASR           ASR.XASR
	SessionTRANSLATE     TRANSLATION.XTRANSLATE
	SessionTTS           TTS.XTTS
	SessionSMS           SMS.XSMS
	SessionTranscription *XSCRIPT.XTranscript

	LocalLanguage  *CONFIG.LanguageMap
	TargetLanguage *CONFIG.LanguageMap
	TranslationMap *CONFIG.TranslationMap

	SLM TOOLS.XLLM
	XLM *LLM.XLM

	_xserver *TranslationServer
	_dialog  *XServerDialog
}

func (pipe *XPipeline) hasASR() bool {
	return pipe.SessionASR != nil
}

func (pipe *XPipeline) hasTTS() bool {
	return pipe.SessionTTS != nil
}

func (pipe *XPipeline) hasTRANSLATION() bool {
	return pipe.SessionTRANSLATE != nil
}

func (pipe *XPipeline) hasTRANSCRIPTION() bool {
	return pipe.SessionTranscription != nil
}

func (pipe *XPipeline) HasSLM() bool { return pipe.SLM != nil }

func (pipe *XPipeline) HasXLM() bool { return pipe.XLM != nil }

func (pipe *XPipeline) Close() {
	pipe.Closing = true

	if pipe.hasASR() {
		pipe.SessionASR.Close()
	}

	if pipe.hasTRANSLATION() {
		pipe.SessionTRANSLATE.Close()
	}

	if pipe.hasTTS() {
		pipe.SessionTTS.Close()
	}

	if pipe.hasTRANSCRIPTION() {
		pipe.SessionTranscription.End()
		pipe.SessionTranscription.Publish()
		pipe.SessionTranscription.Close()
		log.Info().Str("callid", pipe.CallID).Str("tid", pipe.SessionTranscription.TransactionID).Msg("Transcription Closed")
		pipe.SessionTranscription = nil
	}

}

func (pipe *XPipeline) Init(callid string, ani string, dnis string, server *TranslationServer, dialog *XServerDialog) {
	pipe.CallID = callid
	pipe.ANI = ani
	pipe.DNIS = dnis
	pipe._xserver = server
	pipe._dialog = dialog

	pipe.XLM = &LLM.XLM{}
	pipe.XLM.Init(os.Getenv("GCP_PROJECT_ID"))
	pipe.XLM.Build()
	pipe.ConfidenceMargin = 0.5
}

func (pipe *XPipeline) Init_SLM() {
	pipe.SLM = &LLM.GeminiPro{}
	//XS.SLM.Init("pro", "addi-dev-2cf1", "gemini-1.5-pro-001", "Google", "", 1000000)
	pipe.SLM.Init("flash", os.Getenv("GCP_PROJECT_ID"), "gemini-1.5-flash-001", "Google", "", 1000000)
	pipe.SLM.InitPrivate()
}

func (pipe *XPipeline) get_asr_key(dialect string) string {
	return pipe._dialog.Find_LanguageMapKey(dialect)
}

func (pipe *XPipeline) get_tts_key(dialect string) string {
	return pipe._dialog.Find_TTSKey(dialect)
}

func (pipe *XPipeline) validate_asr_bydialect(language_key string) bool {
	key := pipe.get_asr_key(language_key)
	if key == "" {
		log.Error().Str("dialect", language_key).Msg("Failed ASR Dialect_Id Key")
		return false
	}
	return pipe.validate_asr_bykey(key)
}

func (pipe *XPipeline) validate_asr_bykey(language_key string) bool {
	validated := false
	lmap := Tables.LanguageMaps[language_key]
	if lmap == nil {
		log.Error().Str("language", language_key).
			Msg("Failed ASR Language Map Validation")
		return false
	}
	_, validated = Tables.ASRProfiles[lmap.ASR_Id]
	if !validated {
		log.Error().Str("language", language_key).
			Str("dialect", lmap.Dialect_Id).
			Str("id", lmap.ASR_Id).
			Msg("Failed ASR Profile Validation")
	}
	return validated
}

func (pipe *XPipeline) validate_tts_bydialect(language_key string) bool {
	key := pipe.get_tts_key(language_key)
	if key == "" {
		log.Error().Str("dialect", language_key).Msg("Failed TTS Dialect_Id Key")
		return false
	}
	return pipe.validate_tts_bykey(key)
}

func (pipe *XPipeline) validate_tts_bykey(language_key string) bool {
	validated := false
	lmap := Tables.LanguageMaps[language_key]
	if lmap == nil {
		log.Error().Str("language", language_key).Msg("Failed TTS Language Map Validation")
		return false
	}
	_, validated = Tables.TTSProfiles[lmap.TTS_Id]
	if !validated {
		log.Error().Str("language", language_key).
			Str("id", lmap.TTS_Id).
			Str("dialect", lmap.Dialect_Id).
			Msg("Failed TTS Profile Validation")
	}
	return validated
}

func (pipe *XPipeline) validate_language(id string) bool {
	validated := false
	lmap := Tables.LanguageMaps[id]
	if lmap == nil {
		log.Error().Str("profile", id).Msg("Failed Language Map Validation")
		return false
	}
	validated = true
	return validated
}

func (pipe *XPipeline) validate_translation(id string) bool {
	validated := false
	lmap := Tables.TranslationMaps[id]
	if lmap == nil {
		log.Error().Str("profile", id).Msg("Failed Translation Map Validation")
		return false
	}
	_, validated = Tables.TranslateProfiles[lmap.Profile]
	if !validated {
		log.Error().Str("profile", id).Str("id", lmap.Profile).Msg("Failed Translation Profile Validation")
	}
	return validated
}

func (pipe *XPipeline) XSet_LiveTranscription_bykey(source string, alternate string) bool {
	passed := pipe.validate_asr_bykey(source)
	if !passed {
		return false
	}
	pipe.Set_ASR_byKey(source, alternate)
	return true
}

func (pipe *XPipeline) XSet_Translation_bykey(source string, target string, translation string) bool {
	return pipe.XSet_Full_bykey(source, target, translation, pipe.hasTRANSCRIPTION())
}

func (pipe *XPipeline) XSet_Full_bykey(source string, target string, translation string, enable_transcript bool) bool {
	if !pipe.validate_asr_bykey(source) {
		return false
	}

	if !pipe.validate_tts_bykey(target) {
		return false
	}

	if !pipe.validate_translation(translation) {
		return false
	}

	pipe.Set_ASR_byKey(source, "")
	pipe.Set_TTS_bykey(target)
	pipe.Set_TRANSLATION(translation)

	if enable_transcript {
		pipe.Set_TRANSCRIPTION(pipe.ANI)
	}

	return true
}

// Set Local Language - using direct code - NOT DIALECT
func (pipe *XPipeline) Set_Local_bykey(language string, alternate string) bool {
	if !pipe.validate_asr_bykey(language) {
		log.Error().Str("callid", pipe.CallID).Str("language", language).Msg("Failed ASR Validation")
		return false
	}
	if len(alternate) > 0 {
		if !pipe.validate_asr_bykey(alternate) {
			log.Error().Str("callid", pipe.CallID).Str("language", alternate).Msg("Failed ASR Alternate Validation")
			return false
		}
	}

	lmap := Tables.LanguageMaps[language]
	if pipe.TargetLanguage != nil {
		pair := pipe.Make_Pair(pipe._dialog.Profile_Directory, lmap, pipe.TargetLanguage)
		_, exists := Tables.TranslationMaps[pair]
		if !exists {
			log.Error().Str("pair", pair).Msg("Language Translation MAP does not exist")
			return false
		}
	}

	pipe.Set_ASR_byKey(language, alternate)

	if pipe.TargetLanguage != nil {
		pair := pipe.Pair()
		pipe.Set_TRANSLATION(pair)
	}
	return true
}

func (pipe *XPipeline) Set_Both_bykey(local string, target string) bool {
	if !pipe.validate_asr_bykey(local) {
		log.Error().Str("callid", pipe.CallID).Str("language", local).Msg("Failed ASR (local) Validation")
		return false
	}

	if !pipe.validate_tts_bykey(target) {
		log.Error().Str("callid", pipe.CallID).Str("language", local).Msg("Failed TTS (target) Validation")
		return false
	}

	lmap := Tables.LanguageMaps[local]
	tmap := Tables.LanguageMaps[target]

	if lmap != nil && tmap != nil {
		pair := pipe.Make_Pair(pipe._dialog.Profile_Directory, lmap, tmap)
		_, exists := Tables.TranslationMaps[pair]
		if !exists {
			log.Error().Str("pair", pair).Msg("Language Translation MAP does not exist")
			return false
		}
	} else {
		log.Error().Str("callid", pipe.CallID).Bool("local", lmap == nil).Bool("target", tmap == nil).Msg("Local Language Profile == nil")
		return false
	}

	pipe.Set_ASR_byKey(local, "")
	pipe.Set_TTS_bykey(target)

	newPair := pipe.Pair()
	pipe.Set_TRANSLATION(newPair)

	return true
}

func (pipe *XPipeline) Set_LocalLanguage(newLanguage *CONFIG.LanguageMap) {
	log.Info().Str("callid", pipe.CallID).
		Bool("isAgent", pipe._dialog.IsAgent).
		Str("language", newLanguage.Dialect_Id).
		Msg("Changing Local Language")
	pipe.LocalLanguage = newLanguage
}

func (pipe *XPipeline) Set_TargetLanguage(newLanguage *CONFIG.LanguageMap) {
	log.Info().Str("callid", pipe.CallID).
		Bool("isAgent", pipe._dialog.IsAgent).
		Str("language", newLanguage.Dialect_Id).
		Msg("Changing Target Language")
	pipe.TargetLanguage = newLanguage
}

func (pipe *XPipeline) Set_Target_bykey(language string) bool {
	if !pipe.validate_tts_bykey(language) {
		return false
	}

	lmap := Tables.LanguageMaps[language]
	if pipe.LocalLanguage != nil {
		pair := pipe.Make_Pair(pipe._dialog.Profile_Directory, pipe.LocalLanguage, lmap)
		_, exists := Tables.TranslationMaps[pair]
		if !exists {
			log.Error().Str("pair", pair).Msg("Language Translation MAP does not exist")
			return false
		}
	} else {
		log.Error().Str("callid", pipe.CallID).Str("target", language).Msg("Local Language Profile == nil")

	}

	pipe.Set_TTS_bykey(language)
	pair := pipe.Pair()
	pipe.Set_TRANSLATION(pair)

	return true
}

func (pipe XPipeline) Set_ASR_byDialect(language string, alternate string) bool {
	key := pipe.get_asr_key(language)
	if key == "" {
		log.Error().Str("dialect", language).Msg("Failed ASR Dialect_Id Key")
		return false
	}

	alt_key := ""
	if alternate != "" {
		alt_key = pipe.get_asr_key(alternate)
	}
	pipe.Set_ASR_byKey(key, alt_key)
	return true
}

func (pipe *XPipeline) Set_ASR_byKey(key string, alt_key string) bool {

	altCode := ""

	if pipe.LocalLanguage != nil {
		if pipe.LocalLanguage.ID == key {
			// no change
			return true
		}
	}

	var lmap, lmapAlt *CONFIG.LanguageMap
	var value, valueAlt *CONFIG.ASRProfile

	lmap = Tables.LanguageMaps[key]
	if lmap == nil {
		log.Error().Str("language", key).Msg("Failed ASR Language Map Set")
		return false
	}
	value, validated := Tables.ASRProfiles[lmap.ASR_Id]
	if !validated {
		log.Error().Str("language", lmap.Dialect_Id).Str("id", lmap.ASR_Id).Msg("Failed ASR Profile Set")
		return false
	}

	if len(alt_key) > 0 {
		lmapAlt = Tables.LanguageMaps[alt_key]

		valueAlt, validated = Tables.ASRProfiles[lmapAlt.ASR_Id]
		if !validated {
			log.Error().Str("language", lmapAlt.Dialect_Id).Str("id", lmapAlt.ASR_Id).Msg("Failed ASR Profile Set")
			return false
		}
		altCode = valueAlt.DialectCode
	}

	pipe.Set_LocalLanguage(lmap)

	if pipe.Profile_ASR != nil {
		log.Info().Str("callid", pipe.CallID).
			Str("profile", value.ID).
			Str("name", value.ASRName).
			Msg("Exising ASR Profile - Closing Setting New")
		pipe.SessionASR.Close()
		if pipe.Profile_ASR.VendorID != value.VendorID {
			log.Error().Str("callid", pipe.CallID).
				Str("profile", value.ID).
				Str("name", value.ASRName).
				Str("existing", pipe.Profile_ASR.VendorID).
				Str("new", value.VendorID).
				Msg("ASR: Switched ASR Profile - DIFFERING VENDOR")
		} else {
			pipe.Profile_ASR = value
			log.Info().Str("callid", pipe.CallID).
				Str("profile", value.ID).
				Str("name", value.ASRName).
				Str("language", value.DialectCode).
				Msg("ASR: Switched ASR Profile")
			if pipe.Profile_ASR.DialectOverride != "" {
				pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectOverride, altCode)
			} else {
				pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectCode, altCode)
			}
			pipe.SessionASR.Model_Set(pipe.Profile_ASR.MLModel)
		}

		err := pipe.SessionASR.Init()
		if err != nil {
			log.Error().Err(err).Msg("Fail to initialize ASR")
			return false
		}

		go pipe.SessionASR.ProcessResults()
	} else {

		pipe.Profile_ASR = value
		switch pipe.Profile_ASR.VendorID {
		case "google":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "google").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Google{}
		case "dgram":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "Deepgram").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Deepgram{}
		case "microsoft":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "Microsoft").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Microsoft{}
		case "":
			log.Error().Msg("ASR: No vendor specified")
			return false
		default:
			log.Error().Msgf("ASR: No or Unknown vendor specified: %s", pipe.Profile_ASR.VendorID)
			return false
		}

		if pipe.Profile_ASR.DialectOverride != "" {
			pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectOverride, altCode)
		} else {
			pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectCode, altCode)
		}
		pipe.SessionASR.SetMetricsCollector(pipe._xserver.metricsCollector)
		pipe.SessionASR.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)

		if err := pipe.SessionASR.Init(); err != nil {
			log.Error().Err(err).Msg("Fail to initialize ASR")
			return false
		}

	}

	pipe.SessionASR.SetOntext(pipe.GotText)
	pipe.SessionASR.SetOnError(pipe.GotError)

	return true
}

func (pipe XPipeline) Set_TTS_byDialect(language string) bool {
	key := pipe.get_asr_key(language)
	if key == "" {
		log.Error().Str("dialect", language).Msg("Failed ASR Dialect_Id Key")
		return false
	}

	pipe.Set_TTS_bykey(key)
	return true
}

func (pipe *XPipeline) Set_TTS_bykey(language string) bool {

	if pipe.TargetLanguage != nil {
		if pipe.TargetLanguage.ID == language {
			// no change
			return true
		}
	}

	lmap := Tables.LanguageMaps[language]
	if lmap == nil {
		log.Error().Str("language", language).Msg("Failed TTS Language Map Set")
		return false
	}
	value, validated := Tables.TTSProfiles[lmap.TTS_Id]
	if !validated {
		log.Error().Str("language", language).Str("id", lmap.ASR_Id).Msg("Failed TTS Profile Set")
		return false
	}

	pipe.TargetLanguage = lmap
	if value == nil {

	} else {
		if pipe.Profile_TTS != nil {
			if pipe.Profile_TTS.VendorId != value.VendorId {
				pipe.Profile_TTS = value
				switch pipe.Profile_TTS.VendorId {
				case "google":
					log.Info().Str("vendor", "google").
						Str("language", pipe.Profile_TTS.DialectCode).
						Str("model", pipe.Profile_TTS.VendorModel).
						Msg("TTS: Instantiating")
					pipe.SessionTTS = &TTS.XTTS_Google{}
					pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
					pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
					pipe.SessionTTS.SetMetricsCollector(pipe._xserver.metricsCollector)
					pipe.SessionTTS.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)
					pipe.SessionTTS.Init()
				case "aws":
					log.Info().Str("vendor", "aws").
						Str("language", pipe.Profile_TTS.DialectCode).
						Str("model", pipe.Profile_TTS.VendorModel).
						Msg("TTS: Instantiating")
					pipe.SessionTTS = &TTS.XTTS_AWS{}
					pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
					pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
					pipe.SessionTTS.SetMetricsCollector(pipe._xserver.metricsCollector)
					pipe.SessionTTS.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)
					pipe.SessionTTS.Init()
				case "microsoft":
					log.Info().Str("vendor", "microsoft").
						Str("language", pipe.Profile_TTS.DialectCode).
						Str("model", pipe.Profile_TTS.VendorModel).
						Msg("TTS: Instantiating")
					pipe.SessionTTS = &TTS.XTTS_Microsoft{}
					pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
					pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
					pipe.SessionTTS.Init()
				default:
					log.Error().Msgf("TTS: Unknown vendor specified %s", pipe.Profile_TTS.VendorId)
					return false
				}
			} else {
				pipe.Profile_TTS = value
				log.Info().Str("vendor", "google").
					Str("language", pipe.Profile_TTS.DialectCode).
					Str("model", pipe.Profile_TTS.VendorModel).
					Msg("TTS: Switch Profile")
				pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
				pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
			}
		} else {
			pipe.Profile_TTS = value
			switch pipe.Profile_TTS.VendorId {
			case "google":
				log.Info().Str("vendor", "google").
					Str("language", pipe.Profile_TTS.DialectCode).
					Str("model", pipe.Profile_TTS.VendorModel).
					Msg("TTS: Instantiating")
				pipe.SessionTTS = &TTS.XTTS_Google{}
				pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
				pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
				pipe.SessionTTS.SetMetricsCollector(pipe._xserver.metricsCollector)
				pipe.SessionTTS.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)
				pipe.SessionTTS.Init()
				//x.TTS.ListVoices("")
			case "aws":
				log.Info().Str("vendor", "aws").
					Str("language", pipe.Profile_TTS.DialectCode).
					Str("model", pipe.Profile_TTS.VendorModel).
					Msg("TTS: Instantiating")
				pipe.SessionTTS = &TTS.XTTS_AWS{}
				pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
				pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
				pipe.SessionTTS.SetMetricsCollector(pipe._xserver.metricsCollector)
				pipe.SessionTTS.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)
				pipe.SessionTTS.Init()
			case "microsoft":
				log.Info().Str("vendor", "microsoft").
					Str("language", pipe.Profile_TTS.DialectCode).
					Str("model", pipe.Profile_TTS.VendorModel).
					Msg("TTS: Instantiating")
				pipe.SessionTTS = &TTS.XTTS_Microsoft{}
				pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
				pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
				pipe.SessionTTS.Init()
			case "":
				log.Error().Msg("TTS: No vendor specified")
				return false
			default:
				log.Error().Msgf("TTS: Unknown vendor specified %s", pipe.Profile_TTS.VendorId)
				return false
			}
		}
	}

	pipe.SessionTTS.SetOnError(pipe.GotError)
	return true
}

func (pipe *XPipeline) Set_TRANSLATION_GUID(guid string) bool {

	profile, validated := Tables.TranslateProfiles[guid]
	if !validated {
		log.Error().Str("guid", guid).Msg("Failed Translation Profile Set by GUID")
		return false
	}

	if pipe.Profile_Translate != nil {
		if pipe.Profile_Translate.VendorId != profile.VendorId {
			sourceL := Tables.Dialects[profile.SourceDialect].DialectName
			targetL := Tables.Dialects[profile.TargetDialect].DialectName
			log.Info().Str("old", pipe.Profile_Translate.VendorId).
				Str("new", profile.VendorId).
				Str("profile", profile.ID).
				Str("source", sourceL).
				Str("target", targetL).
				Msg("TRANSLATE: (New Vendor) Switched Translation Profile")
			pipe.Profile_Translate = profile
			switch pipe.Profile_Translate.VendorId {
			case "modernmt":
				pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_ModernMT{}
			case "google":
				pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_Google{}
			case "deepl":
				pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_DeepL{}
			case "aws":
				pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_AWS{}
			default:
				log.Error().Msgf("Translate: Unknown vendor specified %s", profile.VendorId)
				return false
			}

			pipe.SessionTRANSLATE.ProjectID_Set(pipe.Profile_Translate.VendorAccount)
			pipe.SessionTRANSLATE.SetMetricsCollector(pipe._xserver.metricsCollector)
			pipe.SessionTRANSLATE.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)

			if pipe.Profile_Translate.SourceOverride != "" {
				log.Info().Str("tid", pipe._dialog.TransactionID).
					Str("override", pipe.Profile_Translate.SourceOverride).
					Str("profile", profile.ID).
					Msg("Set TRANSLATE: Set Profile Source Override")
				pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceOverride)
			} else {
				pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceDialect)
			}
			if pipe.Profile_Translate.TargetOverride != "" {
				log.Info().Str("tid", pipe._dialog.TransactionID).
					Str("override", pipe.Profile_Translate.TargetDialect).
					Str("profile", profile.ID).
					Msg("Set TRANSLATE: Set Profile Target Override")
				pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetOverride)
			} else {
				pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetDialect)
			}
			pipe.SessionTRANSLATE.Init()
		} else {
			pipe.Profile_Translate = profile
			log.Info().Str("id", profile.ID).
				Str("sourceDialect", profile.SourceDialect).
				Str("targetDialect", profile.TargetDialect).
				Msg("TRANSLATE: (New Vendor) Switched Translation Profile")

			if Tables.Dialects[profile.SourceDialect] == nil {
				log.Error().Str("id", profile.ID).
					Str("sourceDialect", profile.SourceDialect).
					Msg("TRANSLATE: (New Vendor) Dialects does not have this key")
				return false
			}

			if Tables.Dialects[profile.TargetDialect] == nil {
				log.Error().Str("id", profile.ID).
					Str("targetDialect", profile.TargetDialect).
					Msg("TRANSLATE: (New Vendor) Dialects does not have this key")
				return false
			}

			sourceL := Tables.Dialects[profile.SourceDialect].DialectName
			targetL := Tables.Dialects[profile.TargetDialect].DialectName

			log.Info().Str("profile", profile.ID).
				Str("sourceDialectName", sourceL).
				Str("targetDialectName", targetL).
				Msg("TRANSLATE: Switched Translation Profile")

			pipe.Profile_Translate = profile
			if pipe.Profile_Translate.SourceOverride != "" {
				log.Info().Str("tid", pipe._dialog.TransactionID).
					Str("override", pipe.Profile_Translate.SourceOverride).
					Str("profile", profile.ID).
					Msg("Set TRANSLATE: Set Profile Source Override")
				pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceOverride)
			} else {
				pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceDialect)
			}
			if pipe.Profile_Translate.TargetOverride != "" {
				log.Info().Str("tid", pipe._dialog.TransactionID).
					Str("override", pipe.Profile_Translate.TargetOverride).
					Str("profile", profile.ID).
					Msg("Set TRANSLATE: Set Profile Target Override")
				pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetOverride)
			} else {
				pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetDialect)
			}
		}
	} else {
		pipe.Profile_Translate = profile
		sourceL := Tables.Dialects[pipe.Profile_Translate.SourceDialect].DialectName
		targetL := Tables.Dialects[pipe.Profile_Translate.TargetDialect].DialectName

		switch pipe.Profile_Translate.VendorId {
		case "google":
			log.Info().Str("source", sourceL).
				Str("target", targetL).
				Str("vendor", "google").
				Msg("TRANSLATE: Instantiating")
			pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_Google{}
		case "deepl":
			log.Info().Str("source", sourceL).
				Str("target", targetL).
				Str("vendor", "deepL").
				Msg("TRANSLATE: Instantiating")
			pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_DeepL{}
		case "modernmt":
			log.Info().Str("source", sourceL).
				Str("target", targetL).
				Str("vendor", "modernMT").
				Msg("TRANSLATE: Instantiating")
			pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_ModernMT{}
		case "aws":
			log.Info().Str("source", sourceL).
				Str("target", targetL).
				Str("vendor", "AWS").
				Msg("TRANSLATE: Instantiating")
			pipe.SessionTRANSLATE = &TRANSLATION.XTRANSLATE_AWS{}
		case "":
			log.Error().Msg("Translate: No vendor specified")
			return false
		default:
			log.Error().Msgf("Translate: Unknown vendor specified %s", profile.VendorId)
			return false
		}

		pipe.SessionTRANSLATE.ProjectID_Set(pipe.Profile_Translate.VendorAccount)
		pipe.SessionTRANSLATE.SetMetricsCollector(pipe._xserver.metricsCollector)
		pipe.SessionTRANSLATE.SetClientInfo(pipe._dialog.ClientID, pipe._dialog.SubClientID)
		if pipe.Profile_Translate.SourceOverride != "" {
			log.Info().Str("tid", pipe._dialog.TransactionID).
				Str("override", pipe.Profile_Translate.SourceOverride).
				Str("profile", profile.ID).
				Msg("Set TRANSLATE: Set Profile Source Override")
			pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceOverride)
		} else {
			pipe.SessionTRANSLATE.SourceL_Set(pipe.Profile_Translate.SourceDialect)
		}
		if pipe.Profile_Translate.TargetOverride != "" {
			log.Info().Str("tid", pipe._dialog.TransactionID).
				Str("override", pipe.Profile_Translate.TargetOverride).
				Str("profile", profile.ID).
				Msg("Set TRANSLATE: Set Profile Target Override")
			pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetOverride)
		} else {
			pipe.SessionTRANSLATE.TargetL_Set(pipe.Profile_Translate.TargetDialect)
		}
		pipe.SessionTRANSLATE.Init()
	}
	pipe.SessionTRANSLATE.SetOnError(pipe.GotError)
	return true
}

func (pipe *XPipeline) Set_TRANSLATION(id string) bool {

	log.Info().Str("id", id).Msg("Set TRANSLATION Entry")

	// Coming is the translation map key - [Dialect_Id]-[Dialect_Id]

	if pipe.TranslationMap != nil {
		if pipe.TranslationMap.Profile == id {
			// no change
			return true
		}
	}

	lmap := Tables.TranslationMaps[id]
	if lmap == nil {
		log.Error().Str("id", id).Msg("Failed Translation Map Set")
		return false
	}

	_, validated := Tables.TranslateProfiles[lmap.Profile]
	if !validated {
		log.Error().Str("id", id).Str("profile", lmap.Profile).Msg("Failed Translation Profile Set")
		return false
	}

	pipe.TranslationMap = lmap

	return pipe.Set_TRANSLATION_GUID(lmap.Profile)

}

func (pipe *XPipeline) Set_TRANSCRIPTION(ANI string) {

	if pipe.SessionTranscription != nil {
		return
	}

	log.Info().Str("tid", pipe._dialog.TransactionID).
		Str("profileid", pipe.Profile_Transcription.ID).
		Msg("Enabling Transcription")

	pipe.SessionTranscription = XSCRIPT.NewTranscript(pipe._dialog.TransactionID,
		pipe.Profile_Translate.SourceDialect,
		pipe.Profile_Translate.TargetDialect,
		pipe._dialog.SubClientBucket,
		pipe.Profile_Transcription)
	if ANI != "" {
		if ANI[0:1] != "+" {
			if ANI[0:1] != "1" {
				ANI = "1" + ANI
			}
			ANI = "+" + ANI
		}
	}
	pipe.SessionTranscription.CustomerANI = ANI

}

func (pipe *XPipeline) Make_Pair(d *CONFIG.Directory, s *CONFIG.LanguageMap, t *CONFIG.LanguageMap) string {
	subclient_id := "["
	if d != nil {
		subclient_id += d.SubClientId
	}
	subclient_id += "]"

	source := "["
	if s != nil {
		source = source + s.Dialect_Id
	}
	source = source + "]"

	target := "["
	if t != nil {
		target = target + t.Dialect_Id
	}
	target = target + "]"

	response := subclient_id + "-" + source + "-" + target
	return response
}

func (pipe *XPipeline) Pair() string {
	return pipe.Make_Pair(pipe._dialog.Profile_Directory, pipe.LocalLanguage, pipe.TargetLanguage)
}

func (pipe *XPipeline) GotError(err error, statusCode int, vendor string, service string) {
	errorCode := ClassifyError(err, statusCode)
	pipe._xserver.metricsCollector.RecordVendorError(vendor, service, errorCode)
}

func (pipe *XPipeline) GotText(text string, confidence float32) {
	if pipe.Closing {
		return
	}

	pipe.recordASR(true, float64(confidence))

	if pipe._dialog.Profile_Directory.Moderation > 0 {
		flagged, response, err := TOOLS.ModerateText(text, pipe._dialog.Profile_Directory.Moderation)
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("Failed API Moderation Error")
		}

		if flagged {
			log.Warn().Str("moderation", response).Str("text", text).Msg("Failed API Translation for Moderation")
			// TODO: Need to play a tone here or something better
			pipe._dialog.AddisonSpeak("I am sorry i can not translate that, please try rephrasing.")
			return
		}
	}

	if pipe.SingleChannel && confidence < pipe.ConfidenceMargin {
		log.Warn().Float32("confidence", confidence).Str("text", text).Msg("Confidence Margin not met")
		return
	}

	//TODO:  Want to play a beep or something to let remote party know something is happening

	if pipe.HasSLM() {
		isHit := false
		ln := len(text)
		if ln > 10 {
			ln = 10
		}
		tLower := strings.ToLower(text[:ln])
		if strings.Contains(tLower, "hey,") || strings.Contains(tLower, "hey ") || strings.Contains(tLower, "hey. ") {
			if strings.Contains(tLower, " adi") ||
				strings.Contains(tLower, " addi") ||
				strings.Contains(tLower, " addie") ||
				strings.Contains(tLower, " eddie") {
				isHit = true
			}
		}
		if isHit {
			// This is a call to addison
			//text = "Please answer the follwing question keeping your answers very short and concise. " + text
			newtext := pipe.XLM.Prompt
			newtext = strings.Replace(newtext, "{CONTEXT}", text, 1)
			log.Info().Msgf("Querying SLM [%s]", text)
			response, duration, err := pipe.SLM.Predict(newtext)
			log.Info().Msgf("SLM Response time: %v", duration)
			if err != nil {
				log.Error().Err(err)
			} else {
				xr := &LLM.XLMResponse{}
				xr.Parse(response)
				pipe.XLM.UpdateVariables(xr)

				for _, items := range xr.Items {
					switch items.Action {
					case "NONE":
						log.Info().Msg("Invalid Request to LLM")
						pipe._dialog.AddisonSpeak("Sorry I do not know how to do that function or answer that question.")
					case "SPEAK":
						log.Info().Msgf("Spoken Response from LLM: %s", items.Words)
						pipe._dialog.AddisonSpeak(items.Words)
					case "ACTION":
						log.Info().Msgf("Rule Based Action: %s", items.Rule)
						doAction := strings.TrimSpace(strings.ToLower(items.Rule))
						switch doAction {
						case "lang":
							pipe._dialog.processRULE_LANG(items)
						case "dial", "dialout":
							pipe._dialog.processRULE_DIALOUT(items)
						case "list":
							pipe._dialog.processRULE_LISTLANGUAGES(items)
						case "enable":
							pipe._dialog.processRULE_STOPSTART(items)
						case "set":
							pipe._dialog.processRULE_SET(items)
						default:
							log.Warn().Msgf("Unknown ACTION type: %s", items.Rule)
						}
					default:
						log.Info().Msgf("Unknown Action type: %s", items.Action)
					}
				}

			}
			return
		}
	}

	translated := ""

	if pipe.SessionTRANSLATE != nil {
		resp := text
		var err error

		source_Dialect := pipe.LocalLanguage.Dialect_Id
		target_Dialect := pipe.TargetLanguage.Dialect_Id
		source_Country := Tables.Dialects[source_Dialect].CountryCode
		target_Country := Tables.Dialects[target_Dialect].CountryCode

		if pipe.SessionTRANSLATE.Enabled() && source_Country != target_Country {
			err, resp = pipe.SessionTRANSLATE.Translate(text)
		}
		if pipe.SessionTTS.Target() == "en-GB" {
			if !pipe.HasSLM() {
				// Must create one
				pipe.Init_SLM()
			}
			np := "Please rephrase the CONTEXT to be old Shakesperian English.  CONTEXT = {" + text + "}  Only respond with the new translation."
			rr, _, _ := pipe.SLM.Predict(np)
			resp = strings.TrimSpace(rr)
		}
		if err != nil {
			log.Error().Err(err).Msg("Fail to translate")
			pipe.recordTranslation(false, 0)
		} else {
			translated = resp
			pipe.recordTranslation(true, len(translated))

			// --- Content Volume Metric: Translation Characters ---
			if pipe._xserver.metricsCollector != nil {
				pipe._xserver.metricsCollector.RecordTranslationCharacters(
					pipe.Profile_Translate.VendorId,
					pipe._dialog.ClientName,
					pipe._dialog.SubClientName,
					pipe.Profile_Translate.SourceDialect,
					pipe.Profile_Translate.TargetDialect,
					pipe.Profile_Translate.VendorModel, // Use VendorModel as string
					text,
				)
			}

			log.Info().
				Str("tid", pipe._dialog.TransactionID).
				Str("callid", pipe.CallID).
				Bool("isAgent", pipe._dialog.IsAgent).
				Str("source", pipe.SessionTRANSLATE.SourceL()).
				Str("target", pipe.SessionTRANSLATE.TargetL()).
				Str("text", resp).
				Msg("Translation")

			if pipe.SessionTTS != nil && pipe.SessionTTS.Enabled() {
				start := time.Now()
				resp, err := pipe.SessionTTS.Speak(resp)
				if err != nil {
					log.Error().Err(err).Msg("Fail to synthesize")
					pipe.recordTTS(false, start)
				} else {
					if resp != nil {
						pipe.recordTTS(true, start)
						// --- Content Volume Metric: TTS Characters & Audio Seconds ---
						if pipe._xserver.metricsCollector != nil {
							pipe._xserver.metricsCollector.RecordTTSCharacters(
								pipe.Profile_TTS.VendorId,
								pipe._dialog.ClientName,
								pipe._dialog.SubClientName,
								pipe.Profile_TTS.DialectCode,
								pipe.Profile_TTS.VendorModel, // Use VendorModel as string
								translated,                   // Pass the text that was synthesized
							)
							// Calculate audio seconds (assuming 8000 Hz, 1 byte per sample for MULAW)
							audioSeconds := float64(len(resp)) / 8000.0
							pipe._xserver.metricsCollector.RecordTTSAudioSeconds(
								pipe.Profile_TTS.VendorId,
								pipe._dialog.ClientName,
								pipe._dialog.SubClientName,
								pipe.Profile_TTS.DialectCode,
								pipe.Profile_TTS.VendorModel, // Use VendorModel as string
								audioSeconds,
							)
						}
						pipe._dialog.SessionBridge.PlayRemote(pipe._dialog.SessionConn, resp[160:], false, true)
						cc := pipe._dialog
						if !cc.IsAgent && cc.PlayComfort && cc.ComfortIsAddi {
							addiSays := g711.DecodeUlaw(resp)
							addiSays = cc.reduceVolumeBytes(addiSays, .15)
							//cc.SessionBridge.PlayLocal(cc.SessionConn, addiSays, false, true)
							cc.SessionBridge.Connections[cc.SessionConn.LocalConnection].LocalBytes.Write(addiSays)
							log.Info().
								Str("tid", pipe._dialog.TransactionID).
								Str("callid", pipe.CallID).
								Bool("isAgent", pipe._dialog.IsAgent).
								Msg("Playing Addi as Comfort Noise")
						}
					}
				}
			}

		}
	}

	pipe.AddTranscription(text, translated)

}

func (pipe *XPipeline) AddTranscription(text string, translated string) {
	sendToLive := false

	origText := text
	origTranslated := translated
	// DLP Enabled
	if len(pipe._dialog.Profile_Directory.DLP) > 0 {
		// TODO: Will need to use different profile have only 1 written, need to make dynamic
		var errDLP error
		text, errDLP = TOOLS.RedactHIPAAData("vre-project-245203", origText)
		if errDLP != nil {
			log.Error().Str("error", errDLP.Error()).Msg("Error doing DLP Check")
			text = origText
		} else {
			if text != origText {
				log.Info().Str("tid", pipe._dialog.TransactionID).Msg("HIPAA DLP proicessed on text, changes made")
				translated, errDLP = TOOLS.RedactHIPAAData("vre-project-245203", origTranslated)
			} else {
				log.Info().Str("tid", pipe._dialog.TransactionID).Msg("HIPAA DLP proicessed on text, NO changes made")
			}
		}
	}

	var element *XSCRIPT.XTranscriptionElement
	isAgent := pipe._dialog.IsAgent
	if pipe.hasTRANSCRIPTION() {
		if isAgent {
			element = pipe.SessionTranscription.AddAgent(time.Now().UTC(), text, translated)
			element.Target = strings.ToUpper(pipe.LocalLanguage.Dialect_Id)
			element.Source = strings.ToUpper(pipe.TargetLanguage.Dialect_Id)
		} else {
			element = pipe.SessionTranscription.AddCustomer(time.Now().UTC(), text, translated)
			element.Source = strings.ToUpper(pipe.LocalLanguage.Dialect_Id)
			element.Target = strings.ToUpper(pipe.TargetLanguage.Dialect_Id)
		}
		sendToLive = true
	} else if pipe._dialog.SessionConn.Mode == Partnered && pipe._dialog.SessionBridge.Partner(pipe._dialog.SessionConn).PipelineA.hasTRANSCRIPTION() {
		//isAgent = !isAgent
		party := pipe._dialog.SessionBridge.Partner(pipe._dialog.SessionConn).PipelineA
		if isAgent {
			element = party.SessionTranscription.AddAgent(time.Now().UTC(), text, translated)
			element.Source = strings.ToUpper(pipe.LocalLanguage.Dialect_Id)
			element.Target = strings.ToUpper(pipe.TargetLanguage.Dialect_Id)
		} else {
			element = party.SessionTranscription.AddCustomer(time.Now().UTC(), text, translated)
			element.Target = strings.ToUpper(pipe.LocalLanguage.Dialect_Id)
			element.Source = strings.ToUpper(pipe.TargetLanguage.Dialect_Id)
		}
		sendToLive = true
	} else if pipe._dialog.SessionConn.Mode != Partnered {
		element = &XSCRIPT.XTranscriptionElement{
			Participant: "caller",
			Timestamp:   time.Now().UTC(),
			Text:        text,
			Translated:  translated,
			Target:      strings.ToUpper(pipe.LocalLanguage.Dialect_Id),
			Source:      strings.ToUpper(pipe.TargetLanguage.Dialect_Id),
		}
		sendToLive = true
	}

	if sendToLive && element != nil {
		if pipe._dialog.Profile_Directory.DLPRealtime == false {
			element.Text = origText
			element.Translated = origTranslated
		}
		pipe._dialog.Server.LiveServer.SendElement(pipe._dialog.TransactionID, element)
	}

}

func (pipe *XPipeline) GotAudio(audio []byte) {
	if pipe.hasASR() {
		pipe.SessionASR.Write_Audio(audio)
		pipe.SessionASR.ProcessBuffer()
	}
}

func (pipe *XPipeline) ProcessASRResults() {
	if pipe.hasASR() {
		if pipe.SessionASR != nil {
			go pipe.SessionASR.ProcessResults()
		}
	}
}

func (p *XPipeline) recordASR(success bool, confidence float64) {
	if p._xserver.metricsCollector != nil {
		p._xserver.metricsCollector.RecordASRRequest(
			p._dialog.SubClientID,
			p.Profile_ASR.VendorID,
			p.Profile_ASR.DialectCode,
			success,
			confidence,
		)
	}
}

func (p *XPipeline) recordTranslation(success bool, size int) {
	if p._xserver.metricsCollector != nil {
		p._xserver.metricsCollector.RecordTranslationRequest(
			p._dialog.SubClientID,
			p.Profile_Translate.VendorId,
			p.Profile_Translate.SourceDialect,
			p.Profile_Translate.TargetDialect,
			success,
			size,
		)
	}
}

func (p *XPipeline) recordTTS(success bool, start time.Time) {
	if p._xserver.metricsCollector != nil {
		latency := time.Since(start).Seconds()
		p._xserver.metricsCollector.RecordTTSRequest(
			p._dialog.SubClientID,
			p.Profile_TTS.VendorId,
			p.Profile_TTS.VendorId,
			p.Profile_TTS.Gender,
			success,
			latency,
		)
	}
}

func (pipe *XPipeline) Set_TTS_GUID(guid string) bool {

	if value, validated := Tables.TTSProfiles[guid]; !validated {
		log.Error().Str("guid", guid).Msg("Failed TTSProfile Set by GUID")
		return false
	} else {
		pipe.Profile_TTS = value
		switch pipe.Profile_TTS.VendorId {
		case "google":
			log.Info().Str("vendor", "google").
				Str("language", pipe.Profile_TTS.DialectCode).
				Str("model", pipe.Profile_TTS.VendorModel).
				Msg("TTS: Instantiating")
			pipe.SessionTTS = &TTS.XTTS_Google{}
			pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
			pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
			pipe.SessionTTS.Init()
		case "aws":
			log.Info().Str("vendor", "aws").
				Str("language", pipe.Profile_TTS.DialectCode).
				Str("model", pipe.Profile_TTS.VendorModel).
				Msg("TTS: Instantiating")
			pipe.SessionTTS = &TTS.XTTS_AWS{}
			pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
			pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
			pipe.SessionTTS.Init()
		case "microsoft":
			log.Info().Str("vendor", "microsoft").
				Str("language", pipe.Profile_TTS.DialectCode).
				Str("model", pipe.Profile_TTS.VendorModel).
				Msg("TTS: Instantiating")
			pipe.SessionTTS = &TTS.XTTS_Microsoft{}
			pipe.SessionTTS.Target_Set(pipe.Profile_TTS.DialectCode)
			pipe.SessionTTS.Model_Set(pipe.Profile_TTS.VendorModel)
			pipe.SessionTTS.Init()
		case "":
			log.Error().Msg("TTS: No vendor specified")
			return false
		default:
			log.Error().Msgf("TTS: Unknown vendor specified %s", pipe.Profile_TTS.VendorId)
			return false
		}
	}
	pipe.SessionTTS.SetOnError(pipe.GotError)
	return true
}

func (pipe *XPipeline) Set_ASR_GUID(guid string) bool {
	altCode := ""

	if value, validated := Tables.ASRProfiles[guid]; !validated {
		log.Error().Str("guid", guid).Msg("Failed ASRProfile Set by GUID")
		return false
	} else {
		pipe.Profile_ASR = value
		switch pipe.Profile_ASR.VendorID {
		case "google":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "google").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Google{}
		case "dgram":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "Deepgram").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Deepgram{}
		case "microsoft":
			log.Info().Str("Language", pipe.Profile_ASR.DialectCode).
				Str("vendor", "Microsoft").
				Msg("ASR: Instantiating")
			pipe.SessionASR = &ASR.XASR_Microsoft{}
		case "":
			log.Error().Msg("ASR: No vendor specified")
			return false
		default:
			log.Error().Msgf("ASR: No or Unknown vendor specified: %s", pipe.Profile_ASR.VendorID)
			return false
		}

		if pipe.Profile_ASR.DialectOverride != "" {
			pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectOverride, altCode)
		} else {
			pipe.SessionASR.LanguageCode_Set(pipe.Profile_ASR.DialectCode, altCode)
		}
		pipe.SessionASR.Model_Set(pipe.Profile_ASR.MLModel)
		err := pipe.SessionASR.Init()
		if err != nil {
			log.Error().Err(err).Msg("Fail to initialize ASR")
			return false
		}

		pipe.SessionASR.SetOntext(pipe.GotText)
		pipe.SessionASR.SetOnError(pipe.GotError)
		return true
	}
}
