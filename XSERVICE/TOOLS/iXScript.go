package TOOLS

import (
	"Translator/XSERVICE/CONFIG"
)

type XScript interface {
	SetInfo(key string, data interface{})

	ScriptID() string
	ScriptName() string
	ScriptPurpose() string

	Init()
	Execute() error
}

type XScriptBase struct {
	Profile_Directory *CONFIG.Directory
	//Profile_Speaker       *CONFIG.SpeakerProfile
	Profile_ASR           *CONFIG.ASRProfile
	Profile_TTS           *CONFIG.TTSProfile
	Profile_Translate     *CONFIG.XEngine
	Profile_Transcription *CONFIG.TranscriptionProfile

	CallInformation *CONFIG.CallInfo

	CustomInfo map[string]interface{}
}

func (s *XScriptBase) SetInfo(key string, data interface{}) {
	if s.CustomInfo == nil {
		s.CustomInfo = make(map[string]interface{})
	}

	s.CustomInfo[key] = data
}

type SampleEndScript struct {
	XScriptBase
}

func (s *SampleEndScript) Init() {
	if s.CustomInfo == nil {
		s.CustomInfo = make(map[string]interface{})
	}

}

func (s *SampleEndScript) Execute() error {
	return nil
}

func (s *SampleEndScript) ScriptID() string {
	return ""
}

func (s *SampleEndScript) ScriptName() string {
	return ""
}

func (s *SampleEndScript) ScriptPurpose() string {
	return ""
}
