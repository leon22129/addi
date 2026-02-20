package LLM

import "Translator/XSERVICE/TOOLS"

type XAL struct {
	TOOLS.XActionBase
}

func (x *XAL) Init(id string, match string, output string) {
	x.Id_Set(id)
	x.Match_Set(match)
	x.Output_Set(output)
}
