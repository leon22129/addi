package API

type APITranslateReq struct {
	TransactionId string `json:"transaction_id"`
	Party         string `json:"party"`
	Text          string `json:"text"`
	Profile       string `json:"profile"`
}

type APITranslateResp struct {
	TransactionId string `json:"transaction_id,omitempty"`
	Party         string `json:"party,omitempty"`
	OriginalText  string `json:"original_text"`
	Text          string `json:"text"`
	Profile       string `json:"profile"`
}

type APITransactionCreate struct {
	TransactionId string `json:"transaction_id"`
	ClientID      string `json:"client_id"`
	SubClientID   string `json:"sub_client_id"`
	Source        string `json:"source"`
	Target        string `json:"target"`
}
