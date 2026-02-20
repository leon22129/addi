package CONFIG

type SIPDialOut struct {
	Trunk            string
	ANI              string
	DNIS             string
	XS               interface{}
	IsAgent          bool
	Timeout          int
	Language_Dialect string
	Language_Key     string
	SubClient        string
	WelcomeMessage   string
	Announce         bool
}
