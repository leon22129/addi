package API

type APISpeak struct {
	TransactionId string `json:"transaction_id"`
	Party         string `json:"party"`
	Text          string `json:"text"`
	CancelPlaying bool   `json:"cancel_playing"`
	Translate     bool   `json:"translate"`
}
