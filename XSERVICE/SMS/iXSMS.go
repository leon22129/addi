package SMS

type XSMS interface {
	Init() error
	QuickSend(to string, msg string) error
	Send(from string, to string, msg string, profile string) error
}

type XSMSBase struct {
	email string
	v1    string
	v2    string

	profileID  string
	profileTel string

	webHookPort    int
	webHookEnabled bool
}

func (x *XSMSBase) SetKeys(email string, v1 string, v2 string) {
	x.email = email
	x.v1 = v1
	x.v2 = v2
}

func (x *XSMSBase) SetProfile(profileID string, profileTel string) {
	x.profileID = profileID
	x.profileTel = profileTel
}

func (x *XSMSBase) SetWebhook(port int, enabled bool) {
	x.webHookPort = port
	x.webHookEnabled = enabled
}

func (x *XSMSBase) Email() string {
	return x.email
}

func (x *XSMSBase) V1() string {
	return x.v1
}

func (x *XSMSBase) V2() string {
	return x.v2
}

func (x *XSMSBase) ProfileID() string {
	return x.profileID
}

func (x *XSMSBase) ProfileTel() string {
	return x.profileTel
}

func (x *XSMSBase) WebHookPort() int {
	return x.webHookPort
}

func (x *XSMSBase) WebHookEnabled() bool {
	return x.webHookEnabled
}
