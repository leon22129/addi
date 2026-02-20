package SMS

import (
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	tyx "github.com/tgbv/telnyx-golang/pkg"
	"io/ioutil"
	"net/http"
)

type XSMS_Telnyx struct {
	XSMSBase

	stack *tyx.Telnyx
}

func (x *XSMS_Telnyx) Init() error {

	x.SetKeys("smlsr@me.com", "DL6RNRFvT_-BAl0bUfZ1tQ", "KEY0190DAECDB3D1296C885A84D9C479F49_jA8L0dQOvCAilIqIsy7AoT")
	//x.SetProfile("400190e6-34b9-4dde-ba28-0bc75408da2e", "+18445112332")
	x.SetProfile("400190e6-16f3-49d8-9f84-22477e1fc256", "+13322410335")
	x.SetWebhook(8080, false)

	x.stack = tyx.Init(
		map[string]string{
			// Telnyx V1 token
			// See https://portal.telnyx.com/#/app/api-tokens
			"v1": x.v1,

			// Telnyx V2 token
			// See https://portal.telnyx.com/#/app/api-keys
			"v2": x.v2,

			// Telnyx user account email
			// Get from https://portal.telnyx.com/#/app/account/general
			"user": x.email,
		})

	if x.webHookEnabled {
		// Initialize webhoock server with a host and a port
		wh, _ := x.stack.Messaging.InitWebhook(":8080")

		wh.PushCb(func(r *http.Request) {
			body, _ := ioutil.ReadAll(r.Body)

			data := map[string]interface{}{}
			_ = json.Unmarshal(body, &data)

			fmt.Println(r.RequestURI, data)
			// outputs request URI and response data from Telnyx
		})

		err := wh.StartServer()
		if err != nil {
			log.Error().Err(err)
			return err
		}
	}

	log.Info().Msg("Successfully initialized Telnyx SMS")
	return nil
}

func (x *XSMS_Telnyx) QuickSend(to string, msg string) error {
	return x.Send(x.ProfileTel(), to, msg, x.ProfileID())
}

func (x *XSMS_Telnyx) Send(from string, to string, msg string, profile string) error {
	res, err := x.stack.Messaging.Send(map[string]interface{}{

		// Max 13 characters, non numeric
		// OR the phone number assigned to the messaging profile (see below)
		"from": from,

		// In international format +12015551212
		"to": to,

		// Max 160 characters, preferably GSM-7 encoded
		"text": msg,

		// Can be any profile, as long as you own it and it's activated
		// See https://portal.telnyx.com/#/app/messaging
		"profile": profile,
	})

	if err != nil {
		log.Error().Msgf("Error: %v", err)
		return err
	}

	log.Debug().Msgf("SMS Telnyx Send Response: %v", res)
	// outputs map[string]interface{}, Telnyx API response

	return nil
}
