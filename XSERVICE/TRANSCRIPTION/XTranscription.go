package TRANSCRIPTION

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/SMS"
	"Translator/XSERVICE/TOOLS"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"github.com/jszwec/csvutil"
	"github.com/rs/zerolog/log"
	"time"
)

func NewTranscript(tid string, sourceL string, targetL string, bucket string, profile *CONFIG.TranscriptionProfile) *XTranscript {
	trx := &XTranscript{}
	trx.TransactionID = tid
	trx.Init(tid, sourceL, targetL, bucket, profile)
	return trx
}

type XTranscriptionElement struct {
	Participant string    `json:"participant"`
	Timestamp   time.Time `json:"timestamp"`
	Text        string    `json:"text"`
	Translated  string    `json:"translated"`
	Source      string    `json:"source"`
	Target      string    `json:"target"`
}

type XTranscript struct {
	TransactionID string `json:"callid"`

	Timestamp time.Time `json:"timestamp"`
	StartTS   time.Time `json:"startts"`
	EndTS     time.Time `json:"endts"`

	Elements []XTranscriptionElement `json:"elements"`

	SourceLanguage string `json:"source"`
	TargetLanguage string `json:"target"`

	CustomerANI string `json:"ani"`

	TotalLines int `json:"lines"`

	Bucket string `json:"-"`

	Profile *CONFIG.TranscriptionProfile `json:"_"`
}

func (x *XTranscript) Init(tid string, sourceL string, targetL string, bucket string, profile *CONFIG.TranscriptionProfile) {
	x.TransactionID = tid
	x.StartTS = time.Now().UTC()
	x.SourceLanguage = sourceL
	x.TargetLanguage = targetL
	x.Profile = profile
	x.Bucket = bucket

	x.Elements = make([]XTranscriptionElement, 0)
}

func (x *XTranscript) AddAgent(ts time.Time, text string, translated string) *XTranscriptionElement {
	msg := x.Add("agent", ts, text, translated)
	x.LightPublish()
	return msg
}

func (x *XTranscript) AddCustomer(ts time.Time, text string, translated string) *XTranscriptionElement {
	msg := x.Add("caller", ts, text, translated)
	x.LightPublish()
	return msg
}

func (x *XTranscript) AddComment(ts time.Time, text string) *XTranscriptionElement {
	msg := x.Add("comment", ts, text, "")
	x.LightPublish()
	return msg
}

func (x *XTranscript) Add(participant string, ts time.Time, text string, translated string) *XTranscriptionElement {
	element := &XTranscriptionElement{
		Participant: participant,
		Timestamp:   ts.UTC(),
		Text:        text,
		Translated:  translated,
	}
	x.Elements = append(x.Elements, *element)
	x.TotalLines++
	return element
}

func (x *XTranscript) End() {
	x.EndTS = time.Now().UTC()
}

func (x *XTranscript) Close() {

}

func (x *XTranscript) ToJSON() ([]byte, error) {
	data, err := json.MarshalIndent(x, "", "  ")
	return data, err
}

func (x *XTranscript) ToCSVbytes() ([]byte, error) {
	var buf bytes.Buffer

	w := csv.NewWriter(&buf)
	w.Comma = '\t'
	enc := csvutil.NewEncoder(w)

	for _, u := range x.Elements {
		if err := enc.Encode(u); err != nil {
			log.Error().Err(err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		log.Error().Err(err)
		return nil, err
	}

	return buf.Bytes(), nil
}

func (x *XTranscript) ToCSV() (string, error) {
	buf, err := x.ToCSVbytes()
	if err != nil {
		return "", err
	}
	resp := string(buf)
	return resp, nil
}

func (x *XTranscript) LightPublish() error {
	if x.TotalLines < 1 {
		return nil
	}

	log.Info().Msg("Publishing transcript")

	buf, err := x.ToJSON()
	if err != nil {
		log.Error().Err(err)
		return err
	}

	// Publish to bucket
	err = TOOLS.PublishToBucket_Google(x.Bucket, x.TransactionID+".json", buf)

	if err != nil {
		log.Error().Str("bucket", x.Bucket).
			Str("error", err.Error()).
			Msg("Failed pushing transcript")
		return err
	}

	return nil
}

func (x *XTranscript) Publish() error {
	log.Info().Msg("Publishing transcript")

	if x.TotalLines < 1 {
		return nil
	}

	buf, err := x.ToJSON()
	if err != nil {
		log.Error().Err(err)
		return err
	}

	// Publish to bucket
	err = TOOLS.PublishToBucket_Google(x.Bucket, x.TransactionID+".json", buf)
	if err != nil {
		log.Error().Str("bucket", x.Bucket).
			Str("error", err.Error()).
			Msg("Failed pushing transcript")
		return err
	}

	nurl := TOOLS.CreateBucketProxy_URL("34.121.76.130:9000", x.Bucket, x.TransactionID+".json")

	doSMS := true
	if doSMS && x.CustomerANI != "" {
		var sms SMS.XSMS
		sms = &SMS.XSMS_Telnyx{}
		err = sms.Init()
		if err != nil {
			log.Error().Err(err)
			return err
		}
		msg := "To view your transcript click on the link: " + nurl

		err = sms.QuickSend(x.CustomerANI, msg)
		if err != nil {
			log.Error().Err(err)
		} else {
			log.Info().Str("tid", x.TransactionID).Str("tel", x.CustomerANI).Msg("SMS Message sent Transcript Review")
		}
	}

	return nil
}
