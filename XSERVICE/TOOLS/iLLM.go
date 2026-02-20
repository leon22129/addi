package TOOLS

import (
	"Translator/XSERVICE/TTS"
	"time"
)

type XLLM interface {
	Init(id string, project string, model string, engine string, token string, window int64)
	InitPrivate()
	Predict(prompt string) (string, time.Duration, error)

	Project() string
	Model() string
	ID() string
	EngineName() string
	Token() string
	Window64() int64
	Window() int

	Speak(text string) ([]byte, error)
}

type XLLMBase struct {
	project    string
	model      string
	id         string
	engineName string
	token      string
	window     int64

	tts TTS.XTTS
}

func (x *XLLMBase) Init(id string, project string, model string, engine string, token string, window int64) {
	x.project = project
	x.model = model
	x.id = id
	x.engineName = engine
	x.token = token
	x.window = window

	x.tts = &TTS.XTTS_Google{}
	x.tts.Enabled_Set(true)
	x.tts.ProjectID_Set(x.project)
	x.tts.Target_Set("en-US")
	x.tts.Model_Set("en-US-Journey-F")
	x.tts.Init()
}

func (x *XLLMBase) Speak(text string) ([]byte, error) {
	return x.tts.Speak(text)
}

func (x *XLLMBase) Project() string {
	return x.project
}

func (x *XLLMBase) Model() string {
	return x.model
}

func (x *XLLMBase) ID() string {
	return x.id
}

func (x *XLLMBase) EngineName() string {
	return x.engineName
}

func (x *XLLMBase) Token() string {
	return x.token
}

func (x *XLLMBase) Window64() int64 {
	return x.window
}

func (x *XLLMBase) Window() int {
	return int(x.window)
}
