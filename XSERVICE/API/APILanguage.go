package API

type APILanguage struct {
	TransactionId string `json:"transaction_id"`
	Agent         string `json:"agent"`
	Caller        string `json:"caller"`
}
