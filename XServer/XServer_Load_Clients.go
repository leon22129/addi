package XServer

import (
	"Translator/XSERVICE/CONFIG"
)

func (s *TranslationServer) Load_Clients() {
	Tables.Clients["test_client"] = &CONFIG.Client{
		ID:         "test_client",
		ClientName: "Test Client",
	}
}

func (s *TranslationServer) Load_SubClients() {
	Tables.SubClients["test_subclient"] = &CONFIG.SubClient{
		ID:            "test_subclient",
		SubClientName: "Sub Client Test",
		MasterKey:     "test_client",
		LOB:           "test_lob",
		Bucket:        "addi-dev",
	}
}
