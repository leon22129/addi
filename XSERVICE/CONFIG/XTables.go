package CONFIG

var PtrTables *XTables

type XTables struct {
	Clients          map[string]*Client
	SubClients       map[string]*SubClient
	Vendors          map[string]*Vendor
	VendorModels     map[string]*VendorModel
	SIPTrunks        map[string]*SIPTrunk
	ClientTelMapping map[string]*DirectoryMap

	//SpeakerProfiles       = map[string]*CONFIG.SpeakerProfile{}
	ASRProfiles           map[string]*ASRProfile
	TTSProfiles           map[string]*TTSProfile
	TranslateProfiles     map[string]*XEngine
	TranscriptionProfiles map[string]*TranscriptionProfile

	Countries map[string]*Country
	Dialects  map[string]*Dialect

	LanguageMaps    map[string]*LanguageMap
	TranslationMaps map[string]*TranslationMap
}

func (x *XTables) Init() {
	x.Clients = map[string]*Client{}
	x.SubClients = map[string]*SubClient{}
	x.Vendors = map[string]*Vendor{}
	x.VendorModels = map[string]*VendorModel{}
	x.SIPTrunks = map[string]*SIPTrunk{}
	x.ClientTelMapping = map[string]*DirectoryMap{}

	//SpeakerProfiles       = map[string]*CONFIG.SpeakerProfile{}
	x.ASRProfiles = map[string]*ASRProfile{}
	x.TTSProfiles = map[string]*TTSProfile{}
	x.TranslateProfiles = map[string]*XEngine{}
	x.TranscriptionProfiles = map[string]*TranscriptionProfile{}

	x.Countries = map[string]*Country{}
	x.Dialects = map[string]*Dialect{}

	x.LanguageMaps = map[string]*LanguageMap{}
	x.TranslationMaps = map[string]*TranslationMap{}
}
