package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/LLM"
	"errors"
	"regexp"
	"strings"

	"github.com/rs/zerolog/log"
)

func MakeTel164(number string) (string, error) {

	number = strings.Replace(number, " ", "", -1)
	number = strings.Replace(number, "-", "", -1)
	number = strings.TrimSpace(number)

	if number != "" {
		if number[0:1] != "+" {
			if len(number) == 10 {
				if number[0:1] != "1" {
					number = "1" + number
				}
			}
			number = "+" + number
		}
	} else {
		return number, errors.New("Empty Number")
	}
	return number, nil
}

func (x *XServerDialog) processRULE_SET(item LLM.XLMResponseItem) {
}

func (x *XServerDialog) processRULE_LANG(item LLM.XLMResponseItem) {
	lg := item.Params["language"]
	x.AddisonSpeak("Attempting to switch language translation to " + lg)
	log.Info().Msgf("Attempting Switch Language Translator to %s", lg)

	requested := strings.TrimSpace(strings.ToLower(lg))
	language_key := x.Find_LanguageMapKey(requested)

	validated := x.PipelineA.Set_Target_bykey(language_key)
	if !validated {
		log.Error().Msgf("Unknown language [%s]", requested)
		x.AddisonSpeak("Sorry, I do not have that language enabled")
	} else {
		xxxLangRequest.WithLabelValues(requested, vm_host).Add(1)

		if x.PipelineA.SingleChannel {
			// Also now need to switch singlechannel source language
			x.PipelineB.Set_Local_bykey(language_key, "")
		} else {
			if x.SessionConn.Mode == Partnered {
				// We need to change the source language of the second channel
				x.SessionBridge.Partner(x.SessionConn).PipelineA.Set_Local_bykey(language_key, "")
			}
		}
		x.AddisonSpeak("Language switch complete")
	}
}

func (x *XServerDialog) processRULE_DIALOUT(item LLM.XLMResponseItem) {
	number := item.GetValue("number", "")
	dialect := item.GetValue("language", "")

	var re = regexp.MustCompile(`^[0-9]+$`)
	if !re.MatchString(number) {
		number = ""
	}

	if number == "" {
		number = x.PipelineA.XLM.GetVariable("number").Value
	}

	if dialect == "" {
		dialect = x.PipelineA.XLM.GetVariable("language").Value
	}

	language_key := x.Find_LanguageMapKey(dialect)

	number, _ = MakeTel164(number)

	do := &CONFIG.SIPDialOut{}
	do.XS = x
	do.Language_Dialect = dialect
	do.Language_Key = language_key
	do.Trunk = "TELNYX"
	do.Timeout = 30
	do.DNIS = number
	do.WelcomeMessage = "Hello I am Addision an AI assisted translator."
	do.Announce = true

	x.Server.Make_Outbound_Call(do)
}

func (x *XServerDialog) processRULE_HANGUP(item LLM.XLMResponseItem) {
	x.SendBye()
}

func (x *XServerDialog) processRULE_STOPSTART(item LLM.XLMResponseItem) {

	sEnabled := item.GetValue("enabled", "start")

	enabled := true
	if strings.ToLower(sEnabled) == "stop" {
		enabled = false
	}

	log.Info().Str("enabled", sEnabled).Bool("value", enabled).Msg("Addi Enable/Disable Translation")

	if x.PipelineA.hasTRANSLATION() {
		if enabled {
			x.AddisonSpeak("Translation Started")
		} else {
			x.AddisonSpeak("Translation Stopped")
		}
		x.PipelineA.SessionTRANSLATE.Enabled_Set(enabled)
	}

	if x.PipelineB != nil && x.PipelineB.hasTRANSLATION() {
		x.PipelineB.SessionTRANSLATE.Enabled_Set(enabled)
	}

	if x.SessionBridge.Partner(x.SessionConn) != nil {
		if x.SessionBridge.Partner(x.SessionConn).PipelineA.hasTRANSLATION() {
			x.SessionBridge.Partner(x.SessionConn).PipelineA.SessionTRANSLATE.Enabled_Set(enabled)
		}
	}
}

func (x *XServerDialog) processRULE_LISTLANGUAGES(item LLM.XLMResponseItem) {
	log.Info().Msg("Requesting a list of languages supported")
	var languages []string
	for _, v := range Tables.LanguageMaps {
		if v.SubClientId == x.SubClientID {
			languages = append(languages, v.MapName)
		}
	}
	response := "I can support the following languages: " + strings.Join(languages, ",")
	x.AddisonSpeak(response)
}
