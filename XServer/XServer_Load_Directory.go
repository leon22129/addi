package XServer

import (
	"Translator/XSERVICE/CONFIG"

	"github.com/rs/zerolog/log"
)

func (s *TranslationServer) Load_Directory() {
	fr := "Bonjour, je m'appelle Addison et merci d'avoir appelé notre incroyable entreprise aujourd'hui. Je vous assisterai en traduisant votre appel avec notre spécialiste du support. Attendons que l'autre partie se joigne et nous pouvons commencer."
	hi := "shubh dopahar, mera naam edisan hai aur aaj hamaaree adbhut kampanee ko kol karane ke lie aapaka dhanyavaad. main hamaare sahaayata visheshagy ke saath aapakee kol ka anuvaad karake aapakee sahaayata karoonga. aaie doosare paksh ke shaamil hone ka intazaar karen aur ham shuroo kar sakate hain."

	subclient := "test_subclient"

	clientmap := &CONFIG.DirectoryMap{}
	clientmap.TelNumbers = make(map[string]*CONFIG.Directory)
	Tables.ClientTelMapping[subclient] = clientmap

	clientmap.TelNumbers["chasetest"] = &CONFIG.Directory{
		ID:            "aws_test",
		SipTrunkId:    "local",
		SubClientId:   subclient,
		DirectoryID:   "aws_test",
		PhoneNumber:   "aws_test",
		LanguageId:    "english_microsoft",
		TargetId:      "spanish_microsoft",
		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "en-US-JennyNeural",
	}

	clientmap.TelNumbers["aws_test"] = &CONFIG.Directory{
		ID:            "aws_test",
		SipTrunkId:    "local",
		SubClientId:   subclient,
		DirectoryID:   "aws_test",
		PhoneNumber:   "aws_test",
		LanguageId:    "english",
		TargetId:      "spanish_aws",
		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "Joanna",
	}

	clientmap.TelNumbers["microsoft_test"] = &CONFIG.Directory{
		ID:            "microsoft_test",
		SipTrunkId:    "local",
		SubClientId:   subclient,
		DirectoryID:   "microsoft_test",
		PhoneNumber:   "microsoft_test",
		LanguageId:    "english_microsoft",
		TargetId:      "french canadian_microsoft",
		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "en-US-AvaMultilingualNeural",
	}

	clientmap.TelNumbers["modernmt_test"] = &CONFIG.Directory{
		ID:            "modernmt_test",
		SipTrunkId:    "local",
		SubClientId:   subclient,
		DirectoryID:   "modernmt_test",
		PhoneNumber:   "modernmt_test",
		LanguageId:    "english",
		TargetId:      "french canadian_microsoft",
		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "en-US-AvaMultilingualNeural",
	}

	clientmap.TelNumbers["123"] = &CONFIG.Directory{
		ID:                  "123",
		SipTrunkId:          "local",
		SubClientId:         subclient,
		DirectoryID:         "123",
		PhoneNumber:         "123",
		LanguageId:          "english",
		TargetId:            "french canadian",
		Greeting:            "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:        "en",
		GreetingModel:       "en-US-Wavenet-H",
		SingleChannelBridge: true,
	}

	clientmap.TelNumbers["456"] = &CONFIG.Directory{
		ID:            "456",
		SipTrunkId:    "local",
		SubClientId:   subclient,
		DirectoryID:   "456",
		PhoneNumber:   "456",
		LanguageId:    "french canadian",
		TargetId:      "english",
		Greeting:      fr,
		GreetingCode:  "fr",
		GreetingModel: "fr-CA-Wavenet-C",
	}

	clientmap.TelNumbers["+17771009999"] = &CONFIG.Directory{
		ID:                  "+17771009999",
		SipTrunkId:          "GENESYS",
		SubClientId:         subclient,
		DirectoryID:         "+17771009999",
		PhoneNumber:         "+17771009999",
		LanguageId:          "english",
		TargetId:            "french canadian",
		Greeting:            "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:        "en",
		GreetingModel:       "en-US-Wavenet-H",
		SingleChannelBridge: true,
	}

	clientmap.TelNumbers["+17771000001"] = &CONFIG.Directory{
		ID:          "+17771000001",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000001",
		PhoneNumber: "+17771000001",
		LanguageId:  "spanish",
		TargetId:    "english",

		Greeting: "Buenas tardes, mi nombre es Addison. Gracias por llamar a nuestra increíble compañía hoy.  Te estaré ayudando traduciendo tu llamada con nuestro especialista de soporte.  Esperemos a que la otra parte se una y podremos comenzar.",
		//Greeting:      "Good Afternoon, my name is Addison. Thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "es-ES",
		GreetingModel: "es-ES-Neural2-E",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
	}

	clientmap.TelNumbers["+17771000002"] = &CONFIG.Directory{
		ID:          "+17771000002",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000002",
		PhoneNumber: "+17771000002",
		LanguageId:  "portuguese",
		TargetId:    "english",
		Greeting:    "",
		//Greeting:    "Olá, meu nome é Addison e obrigado por ligar sobre nossos produtos incríveis.  Nós nos esforçamos para oferecer excelente atendimento ao cliente e satisfação em todas as nossas ligações.  Ajudarei você traduzindo sua chamada com nosso especialista de suporte.  Estou conectando-os agora.",
		//Greeting:      "Good Afternoon, my name is Addison. Thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "pt-BR",
		GreetingModel: "pt-BR-Neural2-C",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000003"] = &CONFIG.Directory{
		ID:          "+17771000003",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000003",
		PhoneNumber: "+17771000003",
		LanguageId:  "german",
		TargetId:    "english",
		Greeting:    "Um Ihr Erlebnis zu verbessern, nutzen wir während dieses Anrufs Übersetzungsdienste. Bitte rechnen Sie mit kurzen Pausen während unseres Gesprächs.",
		//Greeting:      "Hallo, mein Name ist Addison und vielen Dank, dass Sie wegen unserer fantastischen Produkte angerufen haben.  Wir sind bestrebt, bei allen unseren Anrufen einen hervorragenden Kundenservice und Zufriedenheit zu bieten.  Ich helfe Ihnen, indem ich Ihren Anruf mit unserem Support-Spezialisten übersetze.  Ich verbinde sie jetzt.",
		GreetingCode:  "de-DE",
		GreetingModel: "de-DE-Journey-F",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    false,
	}

	clientmap.TelNumbers["+17771000004"] = &CONFIG.Directory{
		ID:            "+17771000004",
		SipTrunkId:    "GENESYS",
		SubClientId:   subclient,
		DirectoryID:   "+17771000004",
		PhoneNumber:   "+17771000004",
		LanguageId:    "korean",
		TargetId:      "english",
		Greeting:      "annyeonghaseyo. je ileum-eun Addison-ibnida. dangsaui nollaun jepum-e daehae jeonhwahae jusyeoseo gamsahabnida.  ulineun modeun tonghwa-e daehae tag-wolhan gogaeg seobiseuwa manjog-eul jegonghagi wihae nolyeoghago issseubnida.  jiwon jeonmungawa gwihaui tonghwaleul beon-yeoghayeo dowadeuligessseubnida.  jigeum yeongyeol jung-ieyo.",
		GreetingCode:  "ko-KR",
		GreetingModel: "ko-KR-Neural2-B",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
	}

	clientmap.TelNumbers["+17771000005"] = &CONFIG.Directory{
		ID:            "+17771000005",
		SipTrunkId:    "GENESYS",
		SubClientId:   subclient,
		DirectoryID:   "+17771000005",
		PhoneNumber:   "+17771000005",
		LanguageId:    "mandarin",
		TargetId:      "english",
		Greeting:      "Nín hǎo, wǒ jiào ài díshēng, gǎnxiè nín zhìdiàn liǎojiě wǒmen yōuxiù de chǎnpǐn.  Wǒmen nǔlì wéi suǒyǒu diànhuà tígōng zhuóyuè de kèhù fúwù hé mǎnyì dù.  Wǒ jiāng tòuguò wǒmen de zhīyuán zhuānjiā fānyì nín de diànhuà lái wèi nín tígōng xiézhù.  Wǒ xiànzài zhèngzài liánjiē tāmen.",
		GreetingCode:  "cmn-TW",
		GreetingModel: "cmn-TW-Wavenet-A",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
	}

	clientmap.TelNumbers["+17771000006"] = &CONFIG.Directory{
		ID:            "+17771000006",
		SipTrunkId:    "GENESYS",
		SubClientId:   subclient,
		DirectoryID:   "+17771000006",
		PhoneNumber:   "+17771000006",
		LanguageId:    "cantonese",
		TargetId:      "english",
		Greeting:      "nei5 hou2，ngo5 giu3 Addison ，do1ze6 nei5 daa2 din6waa2 lai4 gong2 ngo5dei6 ge3 zing1coi2 caan2ban2。  ngo5dei6 nou5lik6 wai4 so2jau5 din6waa2 tai4gung1 jau1zat1 ge3 haak3wu6 fuk6mou6 tung4 mun5ji3。  ngo5 wui5 tau3gwo3 zoeng1 nei5 ge3 din6waa2 tung4 ngo5dei6 ge3 zi1wun4 zyun1gaa1 faan1jik6 lai4 hip3zo6 nei5。  ngo5 ji4gaa1 lin4zip3 gan2 keoi5dei6。",
		GreetingCode:  "yue-HK",
		GreetingModel: "yue-HK-Standard-A",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
	}

	clientmap.TelNumbers["+17771000007"] = &CONFIG.Directory{
		ID:            "+17771000007",
		SipTrunkId:    "GENESYS",
		SubClientId:   subclient,
		DirectoryID:   "+17771000007",
		PhoneNumber:   "+17771000007",
		LanguageId:    "finnish",
		TargetId:      "english",
		Greeting:      "Hei, nimeni on Addison ja kiitos, että soitit uskomattomista tuotteistamme.  Pyrimme tarjoamaan erinomaista asiakaspalvelua ja tyytyväisyyttä kaikissa puheluissamme.  Autan sinua kääntämällä puhelusi tukiasiantuntijamme kanssa.  Yhdistän ne nyt.",
		GreetingCode:  "fi-FI",
		GreetingModel: "fi-FI-Wavenet-A",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
	}

	clientmap.TelNumbers["+17771000008"] = &CONFIG.Directory{
		ID:          "+17771000008",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000008",
		PhoneNumber: "+17771000008",
		LanguageId:  "english",
		TargetId:    "spanish",

		//Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		Greeting:      "",
		GreetingCode:  "en",
		GreetingModel: "en-US-Wavenet-H",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000009"] = &CONFIG.Directory{
		ID:          "+17771000009",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000009",
		PhoneNumber: "+17771000009",

		LanguageId: "french canadian",
		TargetId:   "english",
		//Greeting:      fr,
		Greeting:      "",
		GreetingCode:  "fr",
		GreetingModel: "fr-CA-Wavenet-C",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000010"] = &CONFIG.Directory{
		ID:          "+17771000010",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000010",
		PhoneNumber: "+177710000010",

		LanguageId:    "polish",
		TargetId:      "english",
		Greeting:      "",
		GreetingCode:  "pl",
		GreetingModel: "pl-PL-Wavenet-C",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000011"] = &CONFIG.Directory{
		ID:          "+17771000011",
		SipTrunkId:  "GENESYS",
		SubClientId: subclient,
		DirectoryID: "+17771000011",
		PhoneNumber: "+17771000011",
		LanguageId:  "brit",
		TargetId:    "english",

		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en",
		GreetingModel: "en-US-Wavenet-H",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000012"] = &CONFIG.Directory{
		DirectoryID: "+17771000012",
		PhoneNumber: "+177710000012",

		LanguageId:    "arabic",
		TargetId:      "english",
		Greeting:      "",
		GreetingCode:  "ar",
		GreetingModel: "ar-XA-Chirp3-HD-Charon",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	clientmap.TelNumbers["+17771000013"] = &CONFIG.Directory{
		DirectoryID: "+17771000013",
		PhoneNumber: "+177710000013",

		LanguageId:    "dutch",
		TargetId:      "english",
		Greeting:      "",
		GreetingCode:  "nl",
		GreetingModel: "nl-NL-Chirp3-HD-Leda",

		Outbound:       "+17772000000",
		OutboundTrunk:  "GENESYS",
		OutboundClose:  true,
		OutboundAgent:  true,
		TransactionKey: "x-inin-cnv",
		Transcription:  "standard",
		ComfortTone:    true,
	}

	// 19015870101

	clientmap.TelNumbers["19015870101"] = &CONFIG.Directory{
		DirectoryID: "19015870101",
		PhoneNumber: "19015870101",
		LanguageId:  "english",
		TargetId:    "french canadian",

		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "en-US-Neural2-H",
	}

	clientmap.TelNumbers["18658551001"] = &CONFIG.Directory{
		ID:          "+18658551001",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,
		DirectoryID: "18658551001",
		PhoneNumber: "18658551001",
		LanguageId:  "english",
		TargetId:    "french canadian",

		Greeting:      "Good Afternoon, my name is Addison and thank you for calling our amazing company today.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en-US",
		GreetingModel: "en-US-Neural2-H",
	}

	clientmap.TelNumbers["18658551002"] = &CONFIG.Directory{
		ID:          "18658551002",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,

		DirectoryID:   "18658551002",
		PhoneNumber:   "18658551002",
		LanguageId:    "french canadian",
		TargetId:      "english",
		Greeting:      fr,
		GreetingCode:  "fr",
		GreetingModel: "fr-CA-Wavenet-C",
	}

	clientmap.TelNumbers["18658551003"] = &CONFIG.Directory{
		ID:          "18658551003",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,

		DirectoryID:   "18658551003",
		PhoneNumber:   "18658551003",
		LanguageId:    "english",
		TargetId:      "hindi",
		Greeting:      "Good Afternoon, my name is Addison and thank you for calling about our amazing Products.  We strive to provide excellent customer service and satisfaction on all of our calls.  I will be assisting you by translating your call with our support specialist.  Let's wait for the other party to join and we can begin.",
		GreetingCode:  "en",
		GreetingModel: "en-US-Wavenet-H",
	}

	clientmap.TelNumbers["18652901004"] = &CONFIG.Directory{
		ID:          "18652901004",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,

		DirectoryID:   "18652901004",
		PhoneNumber:   "18652901004",
		LanguageId:    "hindi",
		TargetId:      "english",
		Greeting:      hi,
		GreetingCode:  "hi",
		GreetingModel: "hi-IN-Wavenet-E",
	}

	clientmap.TelNumbers["18652901005"] = &CONFIG.Directory{
		ID:          "18652901005",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,

		DirectoryID:   "18652901005",
		PhoneNumber:   "18652901005",
		LanguageId:    "english",
		TargetId:      "japanese",
		Greeting:      "Kon'nichiwa. Adison tomōshimasu. Heisha no subarashī seihin ni tsuite o denwa itadaki arigatōgozaimasu. Heisha wa, subete no o denwa de sugureta kasutamā sābisu to go manzoku o o todoke dekiru yō tsutomete orimasu. Heisha no sapōto supesharisuto ga okyakusama no tsūwa o hon'yaku shite otetsudai itashimasu. Aite ga sanka suru no o matte kara kaishi shimashou.",
		GreetingCode:  "ja_JP",
		GreetingModel: "ja-JP-Wavenet-B",
	}

	clientmap.TelNumbers["13322410335"] = &CONFIG.Directory{
		ID:          "13322410335",
		SipTrunkId:  "TELNYX",
		SubClientId: subclient,

		DirectoryID:         "13322410335",
		PhoneNumber:         "13322410335",
		LanguageId:          "english",
		TargetId:            "german",
		Greeting:            "Guten Tag, mein Name ist Addison und ich danke Ihnen für Ihren Anruf bezüglich unserer fantastischen Produkte. Wir bemühen uns, bei all unseren Anrufen einen hervorragenden Kundenservice und Zufriedenheit zu bieten. Ich werde Ihnen helfen, indem ich Ihren Anruf mit unserem Support-Spezialisten dolmetsche. Warten wir, bis die andere Partei dazukommt, und dann können wir beginnen.",
		GreetingCode:        "de_DE",
		GreetingModel:       "de-DE-Wavenet-F",
		SingleChannelBridge: true,
	}

	log.Info().Msgf("%d Directory entries loaded for SubClientID: %s", len(clientmap.TelNumbers), subclient)
}
