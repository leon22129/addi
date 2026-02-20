package CONFIG

import (
	"github.com/rs/zerolog/log"
	"time"
)

type Transaction struct {
	TransactionId string               `json:"transaction_id"`
	ActiveCalls   map[string]*CallInfo `json:"active_calls"`
	ClosedCalls   map[string]*CallInfo `json:"closed_calls"`
	CallStart     time.Time            `json:"call_start"`
	CallEnd       time.Time            `json:"call_end"`
	Length        int                  `json:"length"`
	Source        string               `json:"source"`
	Target        string               `json:"target"`

	OriginationTrunk string `json:"origination_trunk"`
	ClientID         string `json:"client_id"`
	SubClientID      string `json:"sub_client_id"`
	SubClientBucket  string `json:"sub_client_bucket"`
}

func (t *Transaction) setCalls() {
	if t.ActiveCalls == nil {
		t.ActiveCalls = make(map[string]*CallInfo)
	}
	if t.ClosedCalls == nil {
		t.ClosedCalls = make(map[string]*CallInfo)
	}
}

func (t *Transaction) AddLeg(c *CallInfo) {
	t.setCalls()
	t.ActiveCalls[c.CallID] = c
	log.Info().Str("tid", t.TransactionId).Str("callid", c.CallID).Msg("Adding Call Leg to Transaction")
}

func (t *Transaction) RemoveLeg(cid string) {
	t.setCalls()
	if t.ActiveCalls[cid] != nil {
		t.ClosedCalls[cid] = t.ActiveCalls[cid]
		t.ClosedCalls[cid].CallEnd = time.Now()
		delete(t.ActiveCalls, cid)
		log.Info().Str("tid", t.TransactionId).Str("callid", cid).Int("active", len(t.ActiveCalls)).Msg("Closing Call Leg on Transaction")

	}
}

func (t *Transaction) GetAgentLeg() string {
	t.setCalls()
	for _, v := range t.ActiveCalls {
		if v.IsAgent {
			return v.CallID
		}
	}

	for _, v := range t.ClosedCalls {
		if v.IsAgent {
			return v.CallID
		}
	}

	return ""
}

func (t *Transaction) GetCallerLeg() string {
	t.setCalls()
	for _, v := range t.ActiveCalls {
		if !v.IsAgent {
			return v.CallID
		}
	}

	for _, v := range t.ClosedCalls {
		if !v.IsAgent {
			return v.CallID
		}
	}

	return ""
}

type CallInfo struct {
	CallID          string    `json:"call_id"`
	From            string    `json:"from"`
	To              string    `json:"to"`
	CallStart       time.Time `json:"call_start"`
	CallEnd         time.Time `json:"call_end"`
	Length          int       `json:"length"`
	Source          string    `json:"source"`
	Target          string    `json:"target"`
	IsAgent         bool      `json:"is_agent"`
	TranscriptionId string    `json:"transcription_id"`
}
