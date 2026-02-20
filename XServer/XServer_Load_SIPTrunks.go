package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/rs/zerolog/log"
)

func (s *TranslationServer) Load_SIP_Trunks_Dev() {

	Tables.SIPTrunks["local"] = &CONFIG.SIPTrunk{
		ID:          "local",
		TrunkName:   "local",
		RemoteIP:    "0.0.0.0",
		RemotePort:  5060,
		User:        "",
		Password:    "",
		DefaultANI:  "1234567890",
		Handler:     &XTrunkHandler{},
		Enabled:     false,
		SubClientID: "test_subclient",
	}
	Tables.SIPTrunks["local"].Handler.(*XTrunkHandler).XServer = s
	Tables.SIPTrunks["local"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["local"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	Tables.SIPTrunks["OPENSIPS"] = &CONFIG.SIPTrunk{
		ID:                  "OPENSIPS",
		TrunkName:           "OpenSIPS",
		RemoteIP:            "10.140.0.6",
		Realm:               "",
		RemotePort:          5060,
		User:                "stsworker",
		Domain:              "sts.internal.ttec.com",
		Password:            "trustno1",
		Handler:             &XTrunkHandler{},
		Enabled:             true,
		TrunkPort:           5081,
		SubClientID:         "",
		RequireRegistration: true,
		OptionInterval:      60,
	}
	Tables.SIPTrunks["OPENSIPS"].Handler.(*XTrunkHandler).XServer = s
	//SIPTrunks["OPENSIPS"].Handler.(*XTrunkHandler).Init(SIPTrunks["OPENSIPS"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)
	Tables.SIPTrunks["OPENSIPS"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["OPENSIPS"], s.Config.LocalIPAddress, s.Config.LocalIPAddress)

	Tables.SIPTrunks["GENESYS"] = &CONFIG.SIPTrunk{
		ID:                "GENESYS",
		TrunkName:         "CCAIP-DEV",
		RemoteIP:          "",
		Realm:             "",
		RemotePort:        0,
		User:              "",
		Domain:            "",
		Password:          "",
		Handler:           &XTrunkHandler{},
		Enabled:           true,
		TrunkPort:         5081,
		SubClientID:       "test_subclient",
		SBCGroupID:        3,
		DefaultANI:        "+17771009999",
		ParentCode:        "OPENSIPS",
		TenantID:          "AC4943ebcc5590d5c8dd049cd1249ddfd4", // X-Twilio-AccountSid / User-to-User p3 / X-ADDI-Tenant
		TransactionHeader: "X-Twilio-CallSid",                   // Genesys: x-inin-cnv / User-to-User p1
	}
	Tables.SIPTrunks["GENESYS"].Handler.(*XTrunkHandler).XServer = s
	Tables.SIPTrunks["GENESYS"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["GENESYS"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	// xserver@sml-development-4c4adbe4dab6.sip.signalwire.com
	log.Info().Msgf("%d Trunks loaded", len(Tables.SIPTrunks))

}

func (s *TranslationServer) Load_SIP_Trunks() {
	Tables.SIPTrunks["local"] = &CONFIG.SIPTrunk{
		ID:          "local",
		TrunkName:   "local",
		RemoteIP:    "0.0.0.0",
		RemotePort:  5060,
		User:        "",
		Password:    "",
		DefaultANI:  "1234567890",
		Handler:     &XTrunkHandler{},
		Enabled:     false,
		SubClientID: "test_subclient",
	}
	Tables.SIPTrunks["local"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["local"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	Tables.SIPTrunks["TELNYX"] = &CONFIG.SIPTrunk{
		ID:         "TELNYX",
		TrunkName:  "Telnyx",
		RemoteIP:   "sip.telnyx.com",
		RemotePort: 5060,
		User:       "xserver",
		Password:   "trustno1",
		DefaultANI: "18658551001",
		Handler:    &XTrunkHandler{},
		Enabled:    false,
	}
	Tables.SIPTrunks["TELNYX"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["TELNYX"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	Tables.SIPTrunks["GENESYS"] = &CONFIG.SIPTrunk{
		ID:         "GENESYS",
		TrunkName:  "Genesys",
		RemoteIP:   "additieline.byoc.usw2.pure.cloud",
		RemotePort: 5060,
		DefaultANI: "17772009999",
		Handler:    &XTrunkHandler{},
		Enabled:    true,
	}
	Tables.SIPTrunks["GENESYS"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["GENESYS"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	Tables.SIPTrunks["signalwire"] = &CONFIG.SIPTrunk{
		ID:         "signalwire",
		TrunkName:  "SignalWire",
		RemoteIP:   "smlsr-d570301e07d9.sip.signalwire.com",
		RemotePort: 5060,
		User:       "xserver",
		Password:   "trustno1",
		Handler:    &XTrunkHandler{},
		Enabled:    false,
	}
	Tables.SIPTrunks["signalwire"].Handler.(*XTrunkHandler).Init(Tables.SIPTrunks["signalwire"], s.Config.LocalIPAddress, s.Config.MaskIPAddress)

	// xserver@sml-development-4c4adbe4dab6.sip.signalwire.com
	log.Info().Msgf("%d Trunks loaded", len(Tables.SIPTrunks))

}
