package XServer

import (
	CONFIG "Translator/XSERVICE/CONFIG"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/icholy/digest"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type XTrunkHandler struct {
	Profile *CONFIG.SIPTrunk
	XServer *TranslationServer

	LocalIP string
	MaskIP  string

	RequiresReg  bool
	UnRegistered bool

	Registered bool

	Timeout        int
	OptionInterval int
	OptionCount    int

	UA     *sipgo.UserAgent
	Client *sipgo.Client

	AliasContact string
	CSEQ         int

	TrunkAlive bool

	OptionTimerCounter   int
	RegisterTimerCounter int
}

func (x *XTrunkHandler) GetCSeq() int {

	now := time.Now()

	// Get the start of today (midnight)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Calculate the duration since the start of today
	elapsed := now.Sub(today)

	// Convert the duration to seconds
	secondsToday := int(elapsed.Milliseconds()) / 100
	return secondsToday
}

func (x *XTrunkHandler) Init(trunk *CONFIG.SIPTrunk, localIP string, maskIP string) error {

	x.CSEQ = x.GetCSeq()

	x.Timeout = 4
	x.OptionInterval = 0
	x.OptionCount = 0

	x.Profile = trunk
	x.LocalIP = localIP
	x.MaskIP = maskIP

	if !trunk.Enabled {
		return nil
	}

	// TODO we need to handle failed initialization

	if trunk.RequireRegistration {
		if len(trunk.User) == 0 {
			log.Error().Str("trunk", trunk.ID).
				Msg("Trunk Marked RequireRegistration but USER == NULL")
			return errors.New("Trunk Marked RequireRegistration but USER == NULL")
		}

		x.RequiresReg = true
	}

	x.OptionInterval = trunk.OptionInterval

	x.updateTrunkStatus(false)

	if x.RequiresReg || x.OptionInterval > 0 {
		var err error

		x.UA, err = sipgo.NewUA(
			sipgo.WithUserAgent(x.Profile.User),
		)
		if err != nil {
			log.Error().Str("error", err.Error()).Str("trunk", trunk.ID).Msg("TrunkHandler Fail to setup user agent")
			x.Registered = false
			return errors.New("TrunkHandler Fail to setup user agent")
		}

		if x.Profile.TrunkPort > 0 {
			x.Client, err = sipgo.NewClient(x.UA, sipgo.WithClientHostname(x.LocalIP), sipgo.WithClientPort(x.Profile.TrunkPort))
		} else {
			x.Client, err = sipgo.NewClient(x.UA, sipgo.WithClientHostname(x.LocalIP))
		}
		if err != nil {
			log.Error().Str("error", err.Error()).Str("trunk", trunk.ID).Msg("TrunkHandler Fail to setup client handle")
			x.Registered = false
			return errors.New("Trunkhandler Fail to setup client handle")
		}
		// defer x.Client.Close()

		x.Client.TransactionLayer().OnRequest(x.ReqHandler)
	}

	if x.RequiresReg {
		x.UnRegistered = false
		x.UnRegister()
	}

	return nil
}

func (x *XTrunkHandler) ReqHandler(req *sip.Request, tx sip.ServerTransaction) {
	x.XServer.ReqHandler(x.Profile.ID, req, tx)
}

func (x *XTrunkHandler) BumpTimer(increment int) {

	if x.OptionTimerCounter >= 0 {
		x.OptionTimerCounter += increment
	}

	if x.OptionTimerCounter >= x.OptionInterval && x.RequiresReg {
		x.OptionTimerCounter = -1 // Disables while sending
		go func() {
			x.SendOPTION()
		}()
	}

	if x.RegisterTimerCounter >= 0 {
		x.RegisterTimerCounter += increment
	}

	if x.RegisterTimerCounter >= 60 && x.RequiresReg {
		x.RegisterTimerCounter = -1 // Disables while sending
		go func() {
			x.RegisterOnce()
		}()
	}
}

func (x *XTrunkHandler) UnRegister() {
	if !x.Profile.Enabled {
		return
	}

	if x.RequiresReg {
		// Create basic REGISTER request structure
		recipient := sip.Uri{}
		sip.ParseUri(fmt.Sprintf("sip:%s@%s", x.Profile.User, x.Profile.RemoteIP), &recipient)
		//sip.ParseUri(fmt.Sprintf("sip:%s", x.Profile.RemoteIP), &recipient)

		req := sip.NewRequest(sip.REGISTER, recipient)
		req.AppendHeader(
			sip.NewHeader("Contact", fmt.Sprintf("<sip:%s@%s>", x.Profile.User, x.LocalIP)),
		)
		req.AppendHeader(
			sip.NewHeader("Expires", "0"),
		)

		req.AppendHeader(
			sip.NewHeader("User-Agent", "ADDI"),
		)

		req.SetTransport(strings.ToUpper("udp"))

		cseq := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.REGISTER}
		x.CSEQ++
		req.AppendHeader(cseq)

		// Send request and parse response
		// req.SetDestination(*dst)

		// Use centralized trunk name resolution
		resolvedTrunkName := ResolveTrunkName(x.Profile, x.XServer.db, "UnRegister")

		log.Info().Str("trunk", resolvedTrunkName).Msg("Sending REGISTER (UNREGISTER)")

		ctx := context.Background()
		tx, err := x.Client.TransactionRequest(ctx, req)
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("UNREGISTER: Fail to create transaction")
			x.Registered = false
			return
		}
		defer tx.Terminate()

		res, err := x.GetResponse(tx)
		if err != nil {
			log.Error().Str("Error", err.Error()).Msg("UNREGISTER: Fail to get response")
			x.Registered = false
			x.RegisterTimerCounter = 0
			return
		}

		log.Info().Int("status", int(res.StatusCode)).Msg("UNREGISTER: REGISTER 0 Received status")

		if res.StatusCode == 401 {
			// Get WwW-Authenticate
			log.Info().Msg("Attempting UnRegistration")
			wwwAuth := res.GetHeader("WWW-Authenticate")
			chal, err := digest.ParseChallenge(wwwAuth.Value())
			if err != nil {
				log.Error().Str("wwwauth", wwwAuth.Value()).Err(err).Msg("UNREGISTER: Fail to parse challenge")
				x.Registered = false
			}

			// Reply with digest
			cred, _ := digest.Digest(chal, digest.Options{
				Method:   req.Method.String(),
				URI:      recipient.Host,
				Username: x.Profile.User,
				Password: x.Profile.Password,
			})

			newReq := req.Clone()
			newReq.RemoveHeader("Via") // Must be regenerated by tranport layer
			newReq.AppendHeader(sip.NewHeader("Authorization", cred.String()))

			//newReq.AppendHeader(
			//	sip.NewHeader("Expires", strconv.Itoa(x.Timeout)),
			//)

			cseq := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.REGISTER}
			x.CSEQ++
			req.RemoveHeader("CSeq")
			req.AppendHeader(cseq)

			ctx := context.Background()
			tx, err := x.Client.TransactionRequest(ctx, newReq, sipgo.ClientRequestAddVia)
			if err != nil {
				log.Error().Str("error", err.Error()).Msg("UNREGISTER: Fail to create transaction")
				x.Registered = false
				x.RegisterTimerCounter = 0
				return
			}
			defer tx.Terminate()

			res, err = x.GetResponse(tx)
			if err != nil {
				log.Error().Str("error", err.Error()).Msg("UNREGISTER: Fail to get response")
				x.Registered = false
				x.RegisterTimerCounter = 0
				return
			}
		}

		if res.StatusCode != 200 {
			log.Error().Msg("UNREGISTER: Fail to Unregister")
			x.Registered = false
			x.RegisterTimerCounter = 0
			x.UnRegistered = true
			return
		}

		x.Registered = false
		x.UnRegistered = true
		x.RegisterTimerCounter = 999
		log.Warn().Msg("UNREGISTER: Client Unregister Sent")
	}
}

func (x *XTrunkHandler) OptionResponse(status bool) {

	x.OptionTimerCounter = 0

	if status != x.TrunkAlive {
		// Use centralized trunk name resolution
		resolvedTrunkName := ResolveTrunkName(x.Profile, x.XServer.db, "OptionResponse")

		if status == false {
			x.OptionCount++
			if x.OptionCount >= 3 {
				x.Registered = false
				x.TrunkAlive = false
				log.Warn().Str("trunk", x.Profile.ID).
					Str("trunkName", resolvedTrunkName).
					Msg("Trunk Option Failed - Trunk Marked Down")

				x.updateTrunkStatus(x.Registered)
			}
		} else {
			x.TrunkAlive = true
			log.Warn().Str("trunk", x.Profile.ID).
				Str("trunkName", resolvedTrunkName).
				Int("fails", x.OptionCount).
				Msg("Trunk Option Passed - Trunk Marked Up")
			x.OptionCount = 0
		}
	}
}

// func (x *XTrunkHandler) SendOPTION() {
// 	if !x.Profile.Enabled {
// 		return
// 	}

// 	start := time.Now()
// 	defer func() {
// 		x.recordOPTIONSLatency(start)
// 		if !x.Registered {
// 			x.updateTrunkStatus(x.Registered)
// 		}
// 	}()

// 	log.Info().Str("trunk", x.Profile.TrunkName).Msg("Sending OPTIONS")

// 	recipient := sip.Uri{}
// 	sip.ParseUri(fmt.Sprintf("sip:%s@%s", x.Profile.User, x.Profile.RemoteIP), &recipient)
// 	//sip.ParseUri(fmt.Sprintf("sip:%s", x.Profile.RemoteIP), &recipient)

// 	req := sip.NewRequest(sip.OPTIONS, recipient)
// 	req.AppendHeader(
// 		sip.NewHeader("Contact", fmt.Sprintf("<sip:%s@%s>", x.Profile.User, x.LocalIP)),
// 	)

// 	req.AppendHeader(
// 		sip.NewHeader("User-Agent", "ADDI"),
// 	)

// 	req.SetTransport(strings.ToUpper("udp"))

// 	x.CSEQ++
// 	cseq1 := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.REGISTER}
// 	req.AppendHeader(cseq1)

// 	// Send request and parse response
// 	// req.SetDestination(*dst)

// 	ctx := context.Background()
// 	tx, err := x.Client.TransactionRequest(ctx, req)
// 	if err != nil {
// 		log.Error().Str("error", err.Error()).Msg("OPTIONS: Fail to create transaction")
// 		x.Registered = false
// 		x.OptionResponse(false)
// 		return
// 	}
// 	defer tx.Terminate()

// 	res, err := x.GetResponse(tx)
// 	if err != nil {
// 		log.Error().Str("error", err.Error()).Msg("OPTIONS: Fail to get response")
// 		x.Registered = false
// 		x.OptionResponse(false)
// 		return
// 	}

// 	log.Info().Int("status", int(res.StatusCode)).Msg("OPTIONS: Received status")
// 	x.OptionResponse(true)

// }

// Updated SendOPTION to handle response recording
func (x *XTrunkHandler) SendOPTION() {
	if !x.Profile.Enabled {
		return
	}

	log.Info().Str("trunk", x.Profile.TrunkName).Msg("Sending OPTIONS")

	// Start timing for latency measurement
	startTime := time.Now()

	recipient := sip.Uri{}
	sip.ParseUri(fmt.Sprintf("sip:%s@%s", x.Profile.User, x.Profile.RemoteIP), &recipient)
	//sip.ParseUri(fmt.Sprintf("sip:%s", x.Profile.RemoteIP), &recipient)

	req := sip.NewRequest(sip.OPTIONS, recipient)
	req.AppendHeader(
		sip.NewHeader("Contact", fmt.Sprintf("<sip:%s@%s>", x.Profile.User, x.LocalIP)),
	)

	req.AppendHeader(
		sip.NewHeader("User-Agent", "ADDI"),
	)

	req.SetTransport(strings.ToUpper("udp"))

	x.CSEQ++
	cseq1 := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.OPTIONS} // ****CODE CHANGE **** Fixed: Changed from REGISTER to OPTIONS
	req.AppendHeader(cseq1)

	// Send request and parse response
	// req.SetDestination(*dst)

	ctx := context.Background()
	tx, err := x.Client.TransactionRequest(ctx, req)
	if err != nil {
		log.Error().Str("error", err.Error()).Msg("OPTIONS: Fail to create transaction")
		x.Registered = false
		x.OptionResponse(false)
		return
	}
	defer tx.Terminate()

	res, err := x.GetResponse(tx)
	if err != nil {
		log.Error().Str("error", err.Error()).Msg("OPTIONS: Fail to get response")
		x.Registered = false
		x.OptionResponse(false)
		return
	}

	log.Info().Int("status", int(res.StatusCode)).Msg("OPTIONS: Received status")
	x.OptionResponse(true)

	// Record OPTIONS latency with proper trunk name resolution
	latency := time.Since(startTime).Seconds()

	// Use centralized trunk name resolution
	resolvedTrunkName := ResolveTrunkName(x.Profile, x.XServer.db, "SendOPTION")

	x.XServer.metricsCollector.RecordOPTIONSLatency(x.Profile.SubClientID, x.Profile.ID, resolvedTrunkName, latency)
}

func (x *XTrunkHandler) RegisterOnce() {
	if !x.Profile.Enabled {
		return
	}

	defer x.updateTrunkStatus(x.Registered)

	if x.RequiresReg {
		start := time.Now()

		// Create basic REGISTER request structure
		recipient := sip.Uri{}

		if len(x.Profile.Realm) == 0 {
			sip.ParseUri(fmt.Sprintf("sip:%s@%s", x.Profile.User, x.Profile.RemoteIP), &recipient)
		} else {
			sip.ParseUri(fmt.Sprintf("sip:%s", x.Profile.Realm), &recipient)
		}
		//sip.ParseUri(fmt.Sprintf("sip:%s", x.Profile.RemoteIP), &recipient)

		req := sip.NewRequest(sip.REGISTER, recipient)
		req.AppendHeader(
			sip.NewHeader("Contact", fmt.Sprintf("<sip:%s@%s>", x.Profile.User, x.MaskIP)),
		)
		req.AppendHeader(
			sip.NewHeader("Expires", strconv.Itoa(x.Timeout*x.OptionInterval)),
		)

		req.RemoveHeader("From")
		req.AppendHeader(sip.NewHeader("From", fmt.Sprintf("<sip:%s@%s>", x.Profile.User, x.Profile.Domain)))

		req.AppendHeader(
			sip.NewHeader("User-Agent", "ADDI"),
		)

		req.SetTransport(strings.ToUpper("udp"))

		// Use centralized trunk name resolution
		trunkName := ResolveTrunkName(x.Profile, x.XServer.db, "RegisterOnce")
		log.Info().Str("trunk", trunkName).Msg("Sending REGISTER")

		x.CSEQ++
		cseq1 := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.REGISTER}
		req.AppendHeader(cseq1)

		// Send request and parse response
		// req.SetDestination(*dst)

		ctx := context.Background()

		tx, err := x.Client.TransactionRequest(ctx, req)
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("REGISTER: Fail to create transaction")
			x.Registered = false
			return
		}
		defer tx.Terminate()

		res, err := x.GetResponse(tx)
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("REGISTER: Fail to get response")
			x.Registered = false
			return
		}

		log.Info().Int("status", int(res.StatusCode)).Msg("REGISTER: Received status")
		if res.StatusCode == 401 {
			// Get WwW-Authenticate
			log.Info().Msg("Attempting Registration")
			wwwAuth := res.GetHeader("WWW-Authenticate")
			chal, err := digest.ParseChallenge(wwwAuth.Value())
			if err != nil {
				log.Error().Str("wwwauth", wwwAuth.Value()).Err(err).Msg("REGISTER: Fail to parse challenge")
				x.Registered = false
			}

			// Reply with digest
			cred, _ := digest.Digest(chal, digest.Options{
				Method:   req.Method.String(),
				URI:      recipient.Host,
				Username: x.Profile.User,
				Password: x.Profile.Password,
			})

			newReq := req.Clone()
			newReq.RemoveHeader("Via") // Must be regenerated by tranport layer
			newReq.AppendHeader(sip.NewHeader("Authorization", cred.String()))

			//newReq.AppendHeader(
			//	sip.NewHeader("Expires", strconv.Itoa(x.Timeout)),
			//)

			x.CSEQ++

			cseq2 := &sip.CSeqHeader{SeqNo: uint32(x.CSEQ), MethodName: sip.REGISTER}
			//newReq.RemoveHeader("CSeq")
			newReq.ReplaceHeader(cseq2)

			ctx := context.Background()
			tx, err := x.Client.TransactionRequest(ctx, newReq, sipgo.ClientRequestAddVia)
			if err != nil {
				log.Error().Str("error", err.Error()).Msg("REGISTER: Fail to create transaction")
				x.Registered = false
				return
			}
			defer tx.Terminate()

			res, err = x.GetResponse(tx)
			if err != nil {
				log.Error().Str("error", err.Error()).Msg("REGISTER: Fail to get response")
				x.Registered = false
				return
			}
		}

		if res.StatusCode != 200 {
			log.Error().Msg("REGISTER: Fail to register")
			x.Registered = false
			return
		}

		log.Warn().Msg("REGISTER: Client registered")
		x.Registered = true
		x.OptionResponse(true)

		x.recordOPTIONSLatency(start)
		// Register the trunk

		ct := res.Contact()
		if ct != nil {
			alias := ct.Address.UriParams["alias"]
			if alias != "" {
				log.Info().Msg("Alias: " + alias)
				hh := strings.Split(alias, "~")
				if len(hh) >= 2 {
					newContact := hh[0] + ":" + hh[1]
					log.Info().Msg("New Contact: " + newContact)
					//x.AliasContact = newContact
				}
			}
		}
	}

}

// Updated GetResponse function to record SIP response codes
func (x *XTrunkHandler) GetResponse(tx sip.ClientTransaction) (*sip.Response, error) {
	select {
	case <-tx.Done():
		return nil, fmt.Errorf("transaction died")
	case res := <-tx.Responses():
		// ****CODE CHANGE ****
		// Record SIP response code metric
		if res != nil && x.XServer != nil && x.XServer.metricsCollector != nil {
			go x.recordSIPResponseMetric(res, tx)
		}
		return res, nil
	}
}

// New function to record SIP response metric
func (x *XTrunkHandler) recordSIPResponseMetric(res *sip.Response, tx sip.ClientTransaction) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Panic in recordSIPResponseMetric")
		}
	}()

	// Extract SIP code
	sipCode := strconv.Itoa(int(res.StatusCode))

	// Extract method from CSeq header
	method := "UNKNOWN"
	if cseq := res.GetHeader("CSeq"); cseq != nil {
		// CSeq format is "sequence_number METHOD"
		parts := strings.Fields(cseq.Value())
		if len(parts) >= 2 {
			method = parts[1]
		}
	}

	// Get subclient name
	subClientName := "unknown"
	if x.Profile != nil && x.Profile.SubClientID != "" {
		if subClient := Tables.SubClients[x.Profile.SubClientID]; subClient != nil {
			subClientName = subClient.SubClientName
			if subClientName == "" {
				subClientName = x.Profile.SubClientID
			}
		} else {
			// If subclient not found in table, query database
			if x.XServer.Config.UseDB && x.XServer.db != nil {
				subClientName = x.getSubClientNameFromDB(x.Profile.SubClientID)
			}
		}
	}

	// Get trunk ID using consistent trunk name resolution
	trunkID := "unknown"
	if x.Profile != nil {
		// Use the GetTrunkName helper with fallback logic
		resolvedTrunkName := GetTrunkName(x.Profile, nil)
		if !ValidateTrunkNameNotEmpty(resolvedTrunkName, x.Profile.ID) {
			resolvedTrunkName = HandleTrunkNameFailure(x.Profile.ID, "recordSIPResponseMetric")
		}
		trunkID = resolvedTrunkName
	}

	// Record the metric
	x.XServer.metricsCollector.RecordSIPResponseCode(subClientName, trunkID, sipCode, method)

	log.Debug().
		Str("subclient", subClientName).
		Str("trunk_id", trunkID).
		Str("sip_code", sipCode).
		Str("method", method).
		Msg("SIP response code recorded")
}

func (x *XTrunkHandler) getSubClientNameFromDB(subClientID string) string {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Str("subclient_id", subClientID).Msg("Panic in getSubClientNameFromDB")
		}
	}()

	if x.XServer.db == nil {
		return subClientID
	}

	var subClientName string
	query := "SELECT sub_client_name FROM subclient WHERE id = ?"

	err := x.XServer.db.(*gorm.DB).Raw(query, subClientID).Row().Scan(&subClientName)
	if err != nil {
		log.Warn().Err(err).Str("subclient_id", subClientID).Msg("Failed to get subclient name from DB")
		return subClientID
	}

	if subClientName == "" {
		return subClientID
	}

	return subClientName
}

func (x *XTrunkHandler) updateTrunkStatus(status bool) {
	strStatus := "registered"
	if !status {
		strStatus = "unregistered"
	}

	// Use centralized trunk name resolution
	resolvedTrunkName := ResolveTrunkName(x.Profile, x.XServer.db, "UpdateSIPTrunkStatus")

	if x.XServer.metricsCollector != nil {
		x.XServer.metricsCollector.UpdateSIPTrunkStatus(
			x.Profile.SubClientID,
			x.Profile.ID,
			resolvedTrunkName,
			strStatus,
			x.Profile.SBCGroupID,
		)
	}
}

func (x *XTrunkHandler) recordOPTIONSLatency(start time.Time) {
	if x.XServer.metricsCollector != nil {
		latency := time.Since(start)

		// Use centralized trunk name resolution
		resolvedTrunkName := ResolveTrunkName(x.Profile, x.XServer.db, "RecordOPTIONSLatency")

		x.XServer.metricsCollector.RecordOPTIONSLatency(
			x.Profile.SubClientID,
			x.Profile.ID,
			resolvedTrunkName,
			latency.Seconds(),
		)
	}
}
