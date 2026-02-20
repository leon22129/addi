package LLM

import (
	"Translator/XSERVICE/TOOLS"
	"Translator/XSERVICE/TTS"
	"github.com/rs/zerolog/log"
	"regexp"
	"strings"
)

type XLM struct {
	BasePrompt string

	Variables map[string]*XVariable
	Actions   []TOOLS.XAction

	Prompt string

	tts TTS.XTTS
}

type XVariable struct {
	Name        string
	Description string
	Value       string
}

type XLMResponse struct {
	Lines []string
	Items []XLMResponseItem
}

func (x *XLMResponse) Init() {
	x.Lines = make([]string, 0)
	x.Items = make([]XLMResponseItem, 0)
}

func (x *XLMResponse) Parse(response string) {
	if x.Lines == nil {
		x.Init()
	}

	x.Lines = strings.Split(response, "\n")
	for _, ln := range x.Lines {
		items := strings.Split(ln, "|")
		if items[0] == "ACTION" {
			nr := XLMResponseItem{}
			nr.Init()
			for _, item := range items {
				params := strings.Split(item, "=")
				switch params[0] {
				case "ACTION":
					nr.Action = "ACTION"
				case "SPEAK":
					nr.Action = "SPEAK"
					nr.Words = params[1]
				case "RULE":
					nr.Rule = params[1]
				default:
					if len(params) > 1 {
						nr.Params[strings.ToLower(params[0])] = params[1]
					}
				}

			}
			x.Items = append(x.Items, nr)
		} else {
			log.Info().Msgf("Not an ACTION [%s]", ln)
		}
	}
	if len(x.Items) == 0 {
		xr2 := XLMResponseItem{}
		xr2.Action = "NONE"
		x.Items = append(x.Items, xr2)
	}
}

type XLMResponseItem struct {
	Action string
	Rule   string
	Words  string
	Params map[string]string
}

func (x *XLMResponseItem) Init() {
	x.Params = make(map[string]string)
}

func (x *XLMResponseItem) GetValue(key string, def string) string {
	value, gotit := x.Params[strings.ToLower(key)]
	if !gotit {
		return def
	} else {
		return strings.TrimSpace(value)
	}
}

func (x *XLM) Init(project string) {
	x.Variables = make(map[string]*XVariable)
	x.Actions = make([]TOOLS.XAction, 0)

	x.AddVariable("MATCH", "If any actions are a match this will be TRUE", "false")
	x.AddVariable("LANGUAGE", "The language requested in the prompt context", "")
	x.AddVariable("NUMBER", "The telephone number specified in the prompt context", "")
	x.AddVariable("ENABLED", "If a user is setting TRANSLATION to a specific state this willne set", "")

	x.AddActions()

	x.tts = &TTS.XTTS_Google{}
	x.tts.Enabled_Set(true)
	x.tts.ProjectID_Set(project)
	x.tts.Target_Set("en-US")
	x.tts.Model_Set("en-US-Journey-F")
	x.tts.Init()

}

func (x *XLM) Speak(text string) ([]byte, error) {
	return x.tts.Speak(text)
}

func (x *XLM) UpdateVariables(res *XLMResponse) {
	var re = regexp.MustCompile(`^[0-9]+$`)

	for _, tt := range res.Items {
		for k, v := range tt.Params {
			log.Info().Str("key", k).Str("value", v).Msg("UpdateVariables")
			key := strings.ToLower(k)
			if key == "number" {
				if !re.MatchString(v) {
					v = ""
					log.Info().Msg("UpdateVariables  value != NUMBER")
				}
			}

			if v != "" {
				if x.Variables[key] != nil {
					x.Variables[key].Value = strings.TrimSpace(v)
				}
			}
		}
	}
}

func (x *XLM) AddActions() {
	var a1, a2, a3, a4, a5, a6, a7 TOOLS.XAction

	a1 = &XAL{}
	a1.Init("LANG",
		"If the context is asking to change or set or change the language, to be translated this rule is a match.  Set variable MATCH = TRUE. Set variable LANGUAGE = the requested language.",
		"ACTION|RULE=LANG|LANGUAGE={LANGUAGE}")

	a2 = &XAL{}
	a2.Init("TIME",
		"If the context is asking for the time or date this is a match.  Set variable MATCH = TRUE.",
		"ACTION|RULE=TIME|SPEAK=I do not have access to a clock, look at your phone.")

	a3 = &XAL{}
	a3.Init("DIALOUT",
		"If the context is asking to call another person or dial a number this is a match.  Set variable MATCH = TRUE. If they included a name or phone number set variable NUMBER = requested phone number.",
		"ACTION|RULE=DIALOUT|LANGUAGE={LANGUAGE}|NUMBER={NUMBER}")

	a4 = &XAL{}
	a4.Init("SET",
		"If the context is asking to specifically SET A VARIABLE (defined in this prompt) to a specific value, this rule is a match, set the variable to that value. Set variable MATCH = TRUE.",
		"ACTION|RULE=SET|NAME={VALUE}|NAME={VALUE}|NAME={VALUE}")

	a5 = &XAL{}
	a5.Init("LIST",
		"If the context is asking to LIST the languages that are supported or for translation. Set variable MATCH = TRUE.",
		"ACTION|RULE=LIST")

	a6 = &XAL{}
	a6.Init("HANGUP",
		"If the context is asking to disconnect or hangup the call or saying goodbye. Set variable MATCH = TRUE.",
		"ACTION|RULE=HANGUP")

	a7 = &XAL{}
	a7.Init("ENABLE",
		"If the context is asking to ENABLE, DISABLE, START, STOP translation this rule is a match.  Set the varable ENABLED to represnt START or STOP in your response. Set variable MATCH = TRUE. Include all variables that are set from this context",
		"ACTION|RULE=ENABLE|NAME={VALUE}|NAME={VALUE}|NAME={VALUE}")

	x.Actions = append(x.Actions, a1)
	x.Actions = append(x.Actions, a2)
	x.Actions = append(x.Actions, a3)
	x.Actions = append(x.Actions, a4)
	x.Actions = append(x.Actions, a5)
	x.Actions = append(x.Actions, a6)
	x.Actions = append(x.Actions, a7)
}

func (x *XLM) AddVariable(name string, desc string, value string) {
	name = strings.ToLower(name)
	v := &XVariable{Name: name, Description: desc, Value: value}
	x.Variables[strings.ToLower(name)] = v
}

func (x *XLM) SetVariable(name string, value string) {
	name = strings.ToLower(name)
	if x.Variables[name] == nil {
		x.Variables[name] = &XVariable{Name: name}
	}
	x.Variables[name].Value = value
}

func (x *XLM) GetVariable(name string) *XVariable {
	name = strings.ToLower(name)
	if x.Variables[name] == nil {
		return &XVariable{}
	}
	rtn := x.Variables[name]
	return rtn
}

func (x *XLM) Build() {
	pre := "Your name is Addi. You are automated assistant.vEvaluate the RULES provided against the CONTEXT provided and provide a RESPONSE as defined in the RULES OUTPUT for each matching RULE in the format provided.  You will also repeat back all the VARIABLES with the same VALUE or UPDATED if a RULE tells you to change it. \n "
	variables := ""
	for _, t := range x.Variables {
		ln := "Variable   NAME: " + t.Name + ",Description:" + t.Description + ",Value:" + t.Value + "\n"
		variables = variables + ln
	}

	rules := ""
	for _, t := range x.Actions {
		ln := "Rule   NAME: " + t.Id() + "," + t.Match() + ",OUTPUT:" + t.Output() + "\n"
		rules = rules + ln
	}

	final := "Sample Output Format:\n" + "if no RULES MATCH: I want you to say NO MATCHES\n" + "if any RULES do MATCH LIST EACH RULE Like follows:\n"
	final = final + "ACTION|RULE=RULE1|XYXYXY=SOME VALUE\n"
	final = final + "ACTION|RULE=RULE2|IUDHHDJS=SOME VALUE|CSJKHD=SOME VALUE\n"
	final = final + "ACTION|RULE=RULE3\n"
	final = final + "In any rule outputs if you see a VARIABLE NAME inside { } replace with the proper value\n"

	prompt := ""
	prompt = "CONTEXT: {CONTEXT}\n"
	prompt = prompt + pre + variables + rules + final + "\nWrite only the specified output from the RULES nothing else"

	x.Prompt = prompt
}
