package TOOLS

type XAction interface {
	Init(id string, match string, output string)

	Id() string
	Match() string
	Required() []string
	Output() string
}

type XActionBase struct {
	_Id       string
	_Match    string
	_Required []string
	_Output   string
}

func (x *XActionBase) Id() string {
	return x._Id
}

func (x *XActionBase) Match() string {
	return x._Match
}

func (x *XActionBase) Required() []string {
	return x._Required
}

func (x *XActionBase) Output() string {
	return x._Output
}

func (x *XActionBase) Id_Set(val string) {
	x._Id = val
}

func (x *XActionBase) Match_Set(val string) {
	x._Match = val
}

func (x *XActionBase) Required_Set(val []string) {
	x._Required = val
}

func (x *XActionBase) Output_Set(val string) {
	x._Output = val
}
