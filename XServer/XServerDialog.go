package XServer

import (
	CONFIG "Translator/XSERVICE/CONFIG"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/emiago/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/pion/rtp"
	"github.com/pion/sdp/v3"
	"github.com/rs/zerolog/log"

	//"github.com/zaf/g711"
	"net"
)

const (
	Idle      = 0
	Loopback  = 1
	Partnered = 2
)

type XServerDialog struct {
	MediaSession  *media.MediaSession
	CallID        string
	TransactionID string

	ClientID        string
	SubClientID     string
	ClientName      string
	SubClientName   string
	OrigSIPTrunk    string
	SubClientBucket string
	SIPDestination  string

	CallInfo *CONFIG.CallInfo

	Server *TranslationServer

	LocalSIPAddress      string
	LocalSIPPort         int
	LocalMediaAddress    string
	RTPLocalListenerPort int
	AliasContact         string
	MaskIP               string

	RemoteAddress         string
	RTPRemoteListenerPort int

	PipelineA *XPipeline
	PipelineB *XPipeline

	Profile_Directory *CONFIG.Directory

	SessionBridge *XBridge
	SessionConn   *XBridgeInfo

	Sequencer rtp.Sequencer

	RX_RTP  bool
	Closing bool

	Invite         *sip.Request
	InviteResponse *sip.Response
	Initiator      bool

	SIPDialogSession *sipgo.DialogClientSession
	SIPDialogClient  *sipgo.DialogClient

	LastDTMF      *media.DTMFEvent
	LastRTPPacket *rtp.Packet
	DTMFEntry     string
	BridgeID      string
	IsAgent       bool

	PlayingLocal       bool
	PlayingTranslation bool
	Speaking           bool

	Beep     []byte
	PlayBeep bool

	ComfortNoise   []byte
	PlayComfort    bool
	ComfortIsAddi  bool
	PlayingComfort bool
	ComfortBuffer  bytes.Buffer

	SpeechCount int
}

const WAVHeaderSize = 58
const SpeechDetectPackets = 3

func (x *XServerDialog) Find_LanguageMapKey(dialect string) string {
	for _, v := range Tables.LanguageMaps {
		if v.Dialect_Id == dialect {
			return v.ID
		}
	}
	return ""
}

func (x *XServerDialog) Find_TTSKey(dialect string) string {
	for _, v := range Tables.LanguageMaps {
		if v.Dialect_Id == dialect {
			return v.ID
		}
	}
	return ""
}

func (x *XServerDialog) IsLoopback() bool {
	if x.SessionConn == nil {
		return true
	}
	return x.SessionConn.Mode == Loopback
}

func (x *XServerDialog) Mode() int {
	if x.SessionConn == nil {
		return Idle
	}
	return x.SessionConn.Mode
}

func (x *XServerDialog) PreInit() {

	x.Sequencer = rtp.NewFixedSequencer(1)

	x.PipelineA = &XPipeline{}

	x.PlayBeep = true
	x.PlayComfort = true
	x.ComfortIsAddi = true

	x.ComfortBuffer = bytes.Buffer{}

	x.SessionBridge = NewXBridge()
	x.CallInfo = &CONFIG.CallInfo{}
}

func (x *XServerDialog) SetIsAgent(isAgent bool) {
	x.IsAgent = isAgent
	x.CallInfo.IsAgent = isAgent
	log.Info().Str("callid", x.CallID).Bool("isAgent", isAgent).Msg("Setting Agent Status for Call Leg")
}

func (x *XServerDialog) Init(ANI string, DNIS string) error {

	x.PipelineA.ANI = ANI
	x.PipelineA.DNIS = DNIS

	return nil
}

func (x *XServerDialog) JoinTransaction(TID string) {
	x.TransactionID = TID
	x.CallInfo.TranscriptionId = TID
	x.CallInfo.CallID = x.CallID
	x.CallInfo.To = x.PipelineA.DNIS
	x.CallInfo.From = x.PipelineA.ANI
	x.CallInfo.IsAgent = x.IsAgent

	if Transactions[TID] == nil {
		Transactions[TID] = x.Server.Make_Transaction(TID)
	}

	Transactions[TID].SubClientBucket = x.SubClientBucket
	Transactions[TID].ClientID = x.ClientID
	Transactions[TID].SubClientBucket = x.SubClientID
	Transactions[TID].OriginationTrunk = x.OrigSIPTrunk

	log.Info().Str("tid", TID).Str("callid", x.CallID).Msg("Call Attempting to Join Transaction")
	Transactions[TID].AddLeg(x.CallInfo)
}

func (x *XServerDialog) OnSIPMessage(res *sip.Response) error {
	log.Info().Msgf("[%s] SIP Response Received: %v", res.CallID().Value(), res.StatusCode)
	return nil
}

func GetCurrentNTPTimestamp() uint64 {
	var ntpEpochOffset int64 = 2208988800 // Offset from Unix epoch (January 1, 1970) to NTP epoch (January 1, 1900)
	currentTime := time.Now().Unix() + int64(ntpEpochOffset)

	return uint64(currentTime)
}

func NTPTimestamp(now time.Time) uint64 {
	var ntpEpochOffset int64 = 2208988800 // Offset from Unix epoch (January 1, 1970) to NTP epoch (January 1, 1900)
	currentTime := now.Unix() + int64(ntpEpochOffset)

	return uint64(currentTime)
}

type Mode string

const (
	// https://datatracker.ietf.org/doc/html/rfc4566#section-6
	ModeRecvonly Mode = "recvonly"
	ModeSendrecv Mode = "sendrecv"
	ModeSendonly Mode = "sendonly"
)

// GenerateForAudio is minimal AUDIO SDP setup
func (x *XServerDialog) GenerateForAudio(originIP net.IP, connectionIP net.IP, rtpPort int, mode Mode) []byte {
	ntpTime := GetCurrentNTPTimestamp()

	fmts := []string{"0"}

	formatsMap := []string{}
	for _, f := range fmts {
		switch f {
		case "0":
			formatsMap = append(formatsMap, "a=rtpmap:0 PCMU/8000")
		case "8":
			formatsMap = append(formatsMap, "a=rtpmap:8 PCMA/8000")

			// TODO add more here
		}
	}
	// Support only ulaw and alaw
	s := []string{
		"v=0",
		fmt.Sprintf("o=user1 %d %d IN IP4 %s", ntpTime, ntpTime, originIP),
		"s=Sip Go Media",
		// "b=AS:84",
		fmt.Sprintf("c=IN IP4 %s", connectionIP),
		"t=0 0",
		fmt.Sprintf("m=audio %d RTP/AVP %s", rtpPort, strings.Join(fmts, " ")+" 101"),
		"a=" + string(mode),
		// "a=ssrc:111222 cname:user@example.com",
		// "a=rtpmap:0 PCMU/8000",
		// "a=rtpmap:8 PCMA/8000",
		// THIS is FOR DTMF
		"a=rtpmap:101 telephone-event/8000",
		"a=fmtp:101 0-16",
		// "",
		// "a=rtpmap:120 telephone-event/16000",
		// "a=fmtp:120 0-16",
		// "a=rtpmap:121 telephone-event/8000",
		// "a=fmtp:121 0-16",
		// "a=rtpmap:122 telephone-event/32000",
		// "a=rtcp-mux",
		// fmt.Sprintf("a=rtcp:%d IN IP4 %s", rtpPort+1, connectionIP),
	}

	s = append(s, formatsMap...)

	// s := []string{
	// 	"v=0",
	// 	fmt.Sprintf("o=- %d %d IN IP4 %s", ntpTime, ntpTime, originIP),
	// 	"s=Sip Go Media",
	// 	// "b=AS:84",
	// 	fmt.Sprintf("c=IN IP4 %s", connectionIP),
	// 	"t=0 0",
	// 	fmt.Sprintf("m=audio %d RTP/AVP 96 97 98 99 3 0 8 9 120 121 122", rtpPort),
	// 	"a=" + string(mode),
	// 	"a=rtpmap:96 speex/16000",
	// 	"a=rtpmap:97 speex/8000",
	// 	"a=rtpmap:98 speex/32000",
	// 	"a=rtpmap:99 iLBC/8000",
	// 	"a=fmtp:99 mode=30",
	// 	"a=rtpmap:120 telephone-event/16000",
	// 	"a=fmtp:120 0-16",
	// 	"a=rtpmap:121 telephone-event/8000",
	// 	"a=fmtp:121 0-16",
	// 	"a=rtpmap:122 telephone-event/32000",
	// 	"a=rtcp-mux",
	// 	fmt.Sprintf("a=rtcp:%d IN IP4 %s", rtpPort+1, connectionIP),
	// }

	res := strings.Join(s, "\r\n")
	return []byte(res)
}

func (x *XServerDialog) ReceiveInvite(req *sip.Request, tx sip.ServerTransaction, force_contact string) (error, *sip.Response) {

	contentType := req.ContentType()
	if contentType == nil || contentType.Value() != "application/sdp" {
		return fmt.Errorf("no SDP in INVITE provided"), nil
	}

	//var opts sipgo.AnswerOptions
	var ip net.IP
	//ip := p.UA.GetIP()

	// rtpPort := rand.Intn(1000*2)/2 + 6000
	if lip := net.ParseIP(x.LocalMediaAddress); lip != nil && !lip.IsUnspecified() {
		ip = lip
	}

	media.RTPDebug = false
	pt := 0
	msess, err := media.NewMediaSession(&net.UDPAddr{IP: ip, Port: pt})

	if err != nil {
		return err, nil
	}

	// Set our custom formats in this negotiation
	//if len(opts.Formats) > 0 {
	//	msess.Formats = opts.Formats
	//}

	err = msess.RemoteSDP(req.Body())
	if err != nil {
		return err, nil
	}

	rAddress := msess.Raddr.IP.String()
	lPort := msess.Laddr.Port
	//lIP := net.ParseIP("34.121.76.130")
	lIP := net.ParseIP(x.MaskIP)

	var fsdp []byte
	if rAddress == x.LocalSIPAddress {
		// Is Local test Call
		lIP = net.ParseIP(x.LocalSIPAddress)
		fsdp = x.GenerateForAudio(ip, lIP, lPort, "sendrecv")
		log.Info().Str("callid", req.CallID().Value()).
			Msg("Local test call detected, using local IP for SDP generation")
	} else {
		// IPs are Different, use Mask Address
		fsdp = x.GenerateForAudio(ip, lIP, lPort, "sendrecv")
		log.Info().Str("callid", req.CallID().Value()).
			Msg("Remote call detected, using masked IP for SDP generation")
	}

	log.Info().
		Str("localAddr", msess.Laddr.String()).
		Str("remoteAddr", msess.Raddr.String()).
		Str("maskAddr", x.MaskIP).
		Msg("Media/RTP session created")

	//lsdp := msess.LocalSDP()

	crlf := []byte{13, 10}
	fsdp = append(fsdp, crlf...)
	res := sip.NewSDPResponseFromRequest(req, fsdp)

	// via, _ := res.Via()
	// via.Params["received"] = rhost
	// via.Params["rport"] = strconv.Itoa(rport)

	// Add custom headers
	//for _, h := range opts.SipHeaders {
	//	log.Info().Str(h.Name(), h.Value()).Msg("Adding SIP header")
	//	res.AppendHeader(h)
	//}

	x.MediaSession = msess
	//dialog, err := ds.ReadInvite(req, tx)

	//d := &CustomSIP.DialogServerSession{
	//	DialogServerSession: dialog,
	//	MediaSession:        msess,
	// done:                make(chan struct{}),
	//}

	log.Info().Str("tid", x.TransactionID).
		Str("callid", req.CallID().Value()).
		Str("destination", req.Destination()).
		Str("transport", req.Transport()).
		Msg("Answering call")

	host := x.LocalSIPAddress
	port := x.LocalSIPPort

	if force_contact == "" && x.AliasContact != "" {
		force_contact = x.AliasContact
		log.Info().Str("alias_contact", force_contact).Msg("Using alias_contact")
	} else {
		log.Info().Str("force_contact", force_contact).Msg("Using force_contact")
	}

	if force_contact != "" {
		host, port, err = sip.ParseAddr(force_contact)
		if err != nil {
			log.Error().Err(err).Msg(err.Error())
		} else {
			log.Info().Str("Host", host).Int("Port", port).Msg("Contact Being Used")
		}
	}
	cHeader := sip.Uri{Host: host, Port: port}

	res.AppendHeader(&sip.ContactHeader{Address: cHeader})
	//res.AppendHeader(&contentTypeHeaderSDP)

	// Add ADDI-TRANSACTION-ID Header
	tidHeader := sip.NewHeader("ADDI-TRANSACTION-ID", x.TransactionID)
	res.AppendHeader(tidHeader)

	if err := tx.Respond(res); err != nil {
		return fmt.Errorf("fail to send 200 response: %w", err), nil
	}

	x.InviteResponse = res
	/*
		req2, err := x.GetResponse(tx)
		if err != nil {
			log.Fatal().Err(err).Msg("Fail to get response")
		}
	*/

	// log.Info().Msgf("Received ACK: %s", req2.Method.String())

	time.Sleep(500 * time.Millisecond)

	return nil, res
}

func (x *XServerDialog) AddisonSpeak(text string) {
	if x.PipelineA.hasTTS() && x.PipelineA.SessionTTS.Enabled() {
		resp, err := x.PipelineA.XLM.Speak(text)
		if err != nil {
			log.Error().Err(err).Msg("Failed to synthesize")
		} else {
			if resp != nil {
				x.SessionBridge.PlayLocal(x.SessionConn, resp[WAVHeaderSize:], false, true)
			}
		}
	}
}

func (x *XServerDialog) AddCustomerTranscript(text string, translated string) {
	x.PipelineA.SessionTranscription.AddCustomer(time.Now().UTC(), text, translated)
}

func (x *XServerDialog) MakeSilence(size int) []byte {
	res := make([]byte, size)
	for i := 0; i < size; i++ {
		res[i] = 0x7F
	}
	return res
}

func (x *XServerDialog) ProcessDTMF(dtmfEvent *media.DTMFEvent) {
	// Do something with DTMF

	if dtmfEvent.EndOfEvent == false {
		x.LastDTMF = nil
		return
	}

	if x.LastDTMF != nil {
		if x.LastDTMF.Event == dtmfEvent.Event && x.LastDTMF.Duration == dtmfEvent.Duration {
			return
		}
	}
	x.LastDTMF = dtmfEvent
	log.Debug().Str("callid", x.CallID).Int("key", int(dtmfEvent.Event)).Msg("DTMF Received")

	if dtmfEvent.Event == 10 {
		x.DTMFEntry = ""
		log.Info().Str("callid", x.CallID).Msg("Cleared DTMF Cache")
		log.Debug().Str("callid", x.CallID).Int("size", x.SessionBridge.Connections[x.SessionConn.LocalConnection].LocalBytes.Len()).Msgf("Truncating Local Audio Buffer")
		x.SessionBridge.Connections[x.SessionConn.LocalConnection].LocalBytes.Truncate(0)
		return
	}

	if dtmfEvent.Event == 11 && x.DTMFEntry != "" {
		log.Info().Str("callid", x.CallID).Msgf("DTMF Cache Entry: %s", x.DTMFEntry)
		if x.DTMFEntry[0:1] == "0" {
			v := x.DTMFEntry
			_, err := x.Server.Bridge_Call_Join(x.CallID, v, x)
			if err != nil {
				log.Error().Err(err).Msg("Fail to join bridge")
				// PLAY BOMP
			} else {
				// PLAY CHIME
				x.BridgeID = v
			}
		} else {
			v := x.DTMFEntry
			v = strings.TrimSpace(v)
			x.PipelineA.XLM.Variables["number"].Value = v

			x.AddisonSpeak("I've set the remote number I will call, " + spaceOut(v))
		}
		x.DTMFEntry = ""
		return
	}

	key := strconv.FormatUint(uint64(dtmfEvent.Event), 10)
	x.DTMFEntry = x.DTMFEntry + key

}

func spaceOut(s string) string {
	return strings.Join(strings.Split(s, ""), " ")
}

func (x *XServerDialog) Close() {
	if x.Closing {
		return
	}

	log.Info().Str("callid", x.CallID).Msg("XServer Dialog Session Closing")
	x.Closing = true

	if x.SessionConn.Mode == Partnered {
		x.SessionBridge.BridgeLeave(x.SessionConn)
	}

	if x.PipelineA != nil {
		x.PipelineA.Close()
		x.PipelineA = nil
	}

	if x.PipelineB != nil {
		x.PipelineB.Close()
		x.PipelineB = nil
	}

	if x.MediaSession != nil {
		x.MediaSession.Close()
		log.Info().Str("callid", x.CallID).Msg("Media Session Closed")
	}

	if Transactions[x.TransactionID] != nil {
		Transactions[x.TransactionID].RemoveLeg(x.CallID)
	}

	if len(Transactions[x.TransactionID].ActiveCalls) == 0 {
		// No more Active Call Legs
		go x.Server.TransactionClosed(x.TransactionID)
	}

	log.Info().Str("callid", x.CallID).Msg("XServer Dialog Session Closed")
}

func (x *XServerDialog) SendInitialSilenceFrame() {

	payload := make([]byte, 160)
	pkt := &rtp.Packet{
		Header: rtp.Header{
			Version:        2,
			Padding:        false,
			Extension:      false,
			Marker:         false,
			PayloadType:    0,
			SequenceNumber: x.Sequencer.NextSequenceNumber(),
			Timestamp:      20, // We do not care as we are not playing out
			SSRC:           111222,
		},
		Payload: payload,
	}

	err := x.MediaSession.WriteRTP(pkt)
	if err != nil {
		log.Error().Err(err).Msg("[SendInitialSilenceFrame] Fail to send SILENCE RTP")
	}

	pCount := 10
	for i := 0; i < pCount; i++ {
		pkt.Header.Timestamp = pkt.Header.Timestamp + 20
		pkt.Header.SequenceNumber = x.Sequencer.NextSequenceNumber()
		err = x.MediaSession.WriteRTP(pkt)
	}

}

func (x *XServerDialog) calculateEnergyBytes(audio []byte) float64 {
	var sum float64
	for i := 0; i < len(audio); i += 2 {
		sample := int16(binary.LittleEndian.Uint16(audio[i : i+2]))
		sum += float64(sample * sample)
	}
	return sum / float64(len(audio)/2)
}

func (x *XServerDialog) isSpeechBytes(audio []byte, threshold float64) bool {
	energy := x.calculateEnergyBytes(audio)
	return energy > threshold
}

func (x *XServerDialog) ProcessRTPNew() {

	go func() {
		buf := make([]byte, media.RTPBufSize)

		var nonSpeakingTime int = 0
		var speakingTime int = 0
		var totalSpeakingTime int = 0

		var sz int
		var detectedSilence bool
		var didSpeakingSound bool

		for {
			p := rtp.Packet{}
			err := x.MediaSession.ReadRTP(buf, &p)

			if x.Closing {
				break
			}
			if err != nil {
				if errors.Is(err, io.ErrClosedPipe) {
					return
				}
				log.Error().Err(err).Msg("Fail to read RTP")
				return
			}

			if len(p.Payload) == 8 {
				log.Info().Str("callid", x.CallID).Msg("Received STUN Packet")
				continue
			}

			if x.RX_RTP == false {
				log.Info().Str("callid", x.CallID).Msg("Received FIRST RTP Packet")
			}
			x.RX_RTP = true

			// DTMF Detection
			if p.PayloadType == 101 {
				dtmfEvent := &media.DTMFEvent{}
				media.DTMFDecode(p.Payload, dtmfEvent)
				x.ProcessDTMF(dtmfEvent)
				continue
			}

			if x.PipelineA != nil {
				x.PipelineA.GotAudio(p.Payload)
			}

			if x.PipelineB != nil {
				x.PipelineB.GotAudio(p.Payload)
			}

			_, isSpeech, _ := x.SessionBridge.PacketRX(x.SessionConn, &p)

			sz = len(p.Payload)

			// Speaking / VAD Energy Detection
			if isSpeech {
				x.SpeechCount++
				if x.SpeechCount >= SpeechDetectPackets {
					detectedSilence = false
					nonSpeakingTime = 0
					if speakingTime == 0 && totalSpeakingTime == 0 {
						x.SpeakingStatusUpdate(true)
					}
					speakingTime = speakingTime + int((sz/80)*20)
					if speakingTime > 750 && !didSpeakingSound {
						didSpeakingSound = true
					}

				}
			} else {
				x.SpeechCount = 0
				if speakingTime > 0 {
					totalSpeakingTime = totalSpeakingTime + speakingTime
					//log.Info().Msgf("Call [%v] Speaking Ended - %dms", x.CallID, speakingTime)
				}
				speakingTime = 0
				didSpeakingSound = false
				nonSpeakingTime = nonSpeakingTime + int((sz/80)*20)

				if !detectedSilence && nonSpeakingTime > 1250 {
					x.SpeakingStatusUpdate(false)
					log.Info().
						Str("tid", x.TransactionID).
						Str("callid", x.CallID).
						Bool("isAgent", x.IsAgent).
						Int("silencems", nonSpeakingTime).
						Msg("Silence Detected")

					if totalSpeakingTime > 0 {
						log.Info().
							Str("tid", x.TransactionID).
							Str("callid", x.CallID).
							Bool("isAgent", x.IsAgent).
							Int("talktime", totalSpeakingTime).
							Msg("Speaking Ended (ms)")

						totalSpeakingTime = 0
					}

					detectedSilence = true
					if x.PipelineA != nil && x.PipelineA.hasASR() {
						x.PipelineA.SessionASR.Silence()
						log.Info().Str("tid", x.TransactionID).
							Str("callid", x.CallID).
							Bool("isAgent", x.IsAgent).
							Msg("Calling Silence Function")
					}
				}
			}

			if x.PlayingComfort {
				if !x.ComfortIsAddi {
					szRead := 0
					if x.ComfortBuffer.Len() == 0 {
						// Make Initial Buffer
						log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Msg("Comfort Buffer Initial Setup")
						x.ComfortBuffer.Write(x.ComfortNoise)
					}

					// Must Replace RTP payload with Comfort Noise
					noise := make([]byte, sz)
					szRead, _ = x.ComfortBuffer.Read(noise[:])
					if szRead < sz {
						// Remake Buffer
						x.ComfortBuffer.Write(x.ComfortNoise)
						szRead, _ = x.ComfortBuffer.Read(noise[:])
					}
					p.Payload = noise
				}
			}

			if !x.Closing {
				if err := x.MediaSession.WriteRTP(&p); err != nil {
					log.Error().Err(err).Msg("Fail to send RTP Packet In Relay")
					return
				}
			}

		}
	}()

	if x.PipelineA != nil {
		go x.PipelineA.ProcessASRResults()
	}

	if x.PipelineB != nil {
		go x.PipelineB.ProcessASRResults()
	}
}

func (x *XServerDialog) reduceVolumeBytes(data []byte, reductionFactor float32) []byte {
	if len(data)%2 != 0 {
		// Handle odd-length data (potential padding issue)
		return nil // Or add appropriate padding logic
	}

	result := make([]byte, len(data))

	for i := 0; i < len(data); i += 2 {
		// Extract 16-bit sample from bytes
		sample := int16(data[i]) | (int16(data[i+1]) << 8)

		// Scale and clip as before
		scaledSample := int16(float32(sample) * reductionFactor)
		if scaledSample > 32767 {
			scaledSample = 32767
		} else if scaledSample < -32768 {
			scaledSample = -32768
		}

		// Convert back to bytes and store
		result[i] = byte(scaledSample)
		result[i+1] = byte(scaledSample >> 8)
	}

	return result
}

func (x *XServerDialog) AcceptCall(req *sip.Request, tx sip.ServerTransaction) {
	var err error

	host := x.LocalSIPAddress
	port := x.LocalSIPPort

	if x.AliasContact != "" {
		host, port, err = sip.ParseAddr(x.AliasContact)
	}
	cHeader := sip.Uri{Host: host, Port: port}

	res := sip.NewResponseFromRequest(req, 200, "OK", x.GenerateAnswer(req.Body(), x.LocalSIPAddress, x.RTPLocalListenerPort))
	res.AppendHeader(&sip.ContactHeader{Address: cHeader})
	res.AppendHeader(&contentTypeHeaderSDP)
	if err = tx.Respond(res); err != nil {
		panic(err)
	}

	fmt.Printf("Accepting SIP Invite: %s\n", req.From())
}

func (x *XServerDialog) GenerateAnswer(offer []byte, unicastAddress string, rtpListenerPort int) []byte {
	offerParsed := sdp.SessionDescription{}
	if err := offerParsed.Unmarshal(offer); err != nil {
		panic(err)
	}

	answer := sdp.SessionDescription{
		Version: 0,
		Origin: sdp.Origin{
			Username:       "-",
			SessionID:      offerParsed.Origin.SessionID,
			SessionVersion: offerParsed.Origin.SessionID + 2,
			NetworkType:    "IN",
			AddressType:    "IP4",
			UnicastAddress: unicastAddress,
		},
		SessionName: "Pion",
		ConnectionInformation: &sdp.ConnectionInformation{
			NetworkType: "IN",
			AddressType: "IP4",
			Address:     &sdp.Address{Address: unicastAddress},
		},
		TimeDescriptions: []sdp.TimeDescription{
			{
				Timing: sdp.Timing{
					StartTime: 0,
					StopTime:  0,
				},
			},
		},
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "audio",
					Port:    sdp.RangedPort{Value: rtpListenerPort},
					Protos:  []string{"RTP", "AVP"},
					Formats: []string{"0"},
				},
				Attributes: []sdp.Attribute{
					{Key: "rtpmap", Value: "0 PCMU/8000"},
					{Key: "ptime", Value: "20"},
					{Key: "maxptime", Value: "150"},
				},
			},
		},
	}

	answerByte, err := answer.Marshal()
	if err != nil {
		panic(err)
	}
	return answerByte
}

func (x *XServerDialog) GetResponse(tx sip.ServerTransaction) (*sip.Request, error) {
	select {
	case <-tx.Done():
		return nil, fmt.Errorf("transaction died")
	case res := <-tx.Acks():
		return res, nil
	}
}

func (x *XServerDialog) SendBye() {
	var newBye *sip.Request
	var from *sip.ToHeader
	if x.Initiator {
		log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Msg("Sending Bye - INITIATOR")
		newBye = x.NewInitiatorBye(x.Invite, x.InviteResponse)
	} else {
		log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Msg("Sending Bye - RECIPIENT")
		newBye = x.NewRecipientBye(x.Invite, x.InviteResponse)

		uahdr := sip.NewHeader("User-Agent", "ADDI")
		newBye.AppendHeader(uahdr)

		old := false
		if old {
			newBye = sip.NewRequest(sip.BYE, x.Invite.From().Address)
			from = x.Invite.To()

			var contactHDR *sip.ContactHeader
			if x.Server.Config.MaskIPAddress == "" {
				contactHDR = &sip.ContactHeader{
					Address: sip.Uri{User: "ttec", Host: x.Server.Config.LocalIPAddress, Port: x.Server.Config.LocalPort},
				}
			} else {
				contactHDR = &sip.ContactHeader{
					Address: sip.Uri{User: "ttec", Host: x.Server.Config.MaskIPAddress, Port: x.Server.Config.LocalPort},
				}
			}
			from.Params.Add("tag", sip.GenerateTagN(16))
			//ctx := context.Background()
			newBye.ReplaceHeader(from)
			newBye.AppendHeader(contactHDR)
		}
	}

	//dialogCli := sipgo.NewDialogClient(s.SIPClient, contactHDR)

	hasSession := x.SIPDialogSession != nil
	if x.SIPDestination != "" {
		log.Info().Str("SIPDestination", x.SIPDestination).Msg("Overiding SIP Destination")
		newBye.SetDestination(x.SIPDestination)
	}

	log.Info().Str("destination", newBye.Destination()).
		Bool("hasSession", hasSession).
		Msg("Sending Bye Details")

	if x.SIPDialogSession != nil {
		ctx := context.Background()
		//err := x.SIPDialogSession.Bye(ctx)
		err := x.SIPDialogSession.WriteBye(ctx, newBye)

		if err != nil {
			log.Error().Str("error", err.Error()).Msg("Error writing bye to session")
			log.Info().Err(err)
		} else {
			log.Info().Msg("BYE Transaction Created")
		}
	} else {
		if !x.Initiator {
			context := context.Background()
			treq, err := x.Server.SIPClient.TransactionRequest(context, newBye)
			if err != nil {
				log.Error().Msg("Error Writing BYE to !Initiator")
				log.Error().Err(err)
			} else {
				defer treq.Terminate()
				select {
				case res := <-treq.Responses():
					// Handle responses
					log.Info().Int("rr", int(res.StatusCode)).Msg("Got Response")
				case <-treq.Done():
					// Wait for termination
					return
				}

			}

			//err := x.Server.SIPServer.TransportLayer().WriteMsg(newBye)
		}
	}

	x.Close()
}

func (x *XServerDialog) NewInitiatorBye(inviteRequest *sip.Request, inviteResponse *sip.Response) *sip.Request {
	recipient := &inviteRequest.Recipient
	cont := inviteResponse.Contact()
	if cont != nil {
		// BYE is subsequent request
		recipient = &cont.Address
	}

	byeRequest := sip.NewRequest(
		sip.BYE,
		*recipient.Clone(),
	)
	byeRequest.SipVersion = inviteRequest.SipVersion

	if len(inviteRequest.GetHeaders("Route")) > 0 {
		CopyHeaders("Route", inviteRequest, byeRequest)
	}

	maxForwardsHeader := sip.MaxForwardsHeader(70)
	byeRequest.AppendHeader(&maxForwardsHeader)
	if h := inviteRequest.From(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	if h := inviteResponse.To(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	if h := inviteRequest.CallID(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	if h := inviteRequest.CSeq(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	cseq := byeRequest.CSeq()
	cseq.MethodName = sip.BYE

	byeRequest.SetTransport(inviteRequest.Transport())
	byeRequest.SetSource(inviteRequest.Source())
	return byeRequest
}

func (x *XServerDialog) IsRemotePlayingLocal() bool {
	if x.Mode() == Partnered {
		partner := x.SessionBridge.Connections[x.SessionConn.RemoteConnection]
		if partner != nil {
			return partner.PlayingLocal
		}
		return false
	} else {
		return false
	}
}

func (x *XServerDialog) GetPartner() *XServerDialog {
	if x.Mode() == Partnered {
		partnerInfo := x.SessionConn
		if partnerInfo != nil {
			partner := x.SessionBridge.Partner(partnerInfo)
			return partner
		}
	}
	return nil
}

func (x *XServerDialog) DoesRemoteRequireComfort() bool {
	partner := x.GetPartner()
	if partner != nil {
		return partner.PlayComfort
	}
	return false
}

func (x *XServerDialog) SpeakingStatusUpdate(status bool) {
	// true == Started Speaking
	// false == Stopped Speaking

	msg := "STARTED"
	if status == false {
		msg = "STOPPED"
	}
	x.Speaking = status

	log.Info().
		Str("tid", x.TransactionID).
		Str("callid", x.CallID).
		Str("status", msg).
		Bool("isAgent", x.IsAgent).
		Bool("comfort", x.PlayingComfort).
		Msg("Speaking Status Update")

	if x.PlayingComfort && status == true {
		// Speaking and playing background noise
		x.PlayComfortUpdate(false, "Caller Started Talking")
	}

	if x.PlayComfort == true && status == false {
		if !x.PlayingComfort {
			if x.IsRemotePlayingLocal() == true {
				x.PlayComfortUpdate(true, "Caller Silence && Remote Playing Local Playback")
			}
		}
	}
}

func (x *XServerDialog) PlayComfortUpdate(status bool, why string) {
	if x.PlayingComfort && status == false {
		x.SessionBridge.Connections[x.SessionConn.LocalConnection].LocalBytes.Truncate(0)
		log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Msg("TRUNCATED LOCAL AUDIO")
	}
	x.PlayingComfort = status
	log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Bool("status", status).Str("why", why).Msg("Play Comfort Noise Status Update")
}

func (x *XServerDialog) LocalAudioStatusUpdate(status bool) {
	// true == Started Playing
	// false == Stopped Playing

	msg := "STARTED"
	if status == false {
		msg = "STOPPED"
	}
	x.PlayingLocal = status

	log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Bool("isAgent", x.IsAgent).Str("status", msg).Msg("Audio Playback Status Update")

	if x.IsAgent {
		partner := x.GetPartner()
		if partner != nil && x.DoesRemoteRequireComfort() {
			if status == true {
				partner.PlayComfortUpdate(true, "Agent has local playback starting")
			} else {
				partner.PlayComfortUpdate(false, "Agent has local playback stopping")
			}
		}
	}

	if !x.IsAgent && x.PlayingComfort && status == true {
		// Playing Local and playing background noise
		//x.PlayComfortUpdate(false, "Started Playing LOCAL Audio Playback")
	}

}

func (x *XServerDialog) TranslationAudioStatusUpdate(status bool) {
	// true == Started Playing
	// false == Stopped Playing

	msg := "STARTED"
	if status == false {
		msg = "STOPPED"
	}
	x.PlayingTranslation = status

	log.Info().Str("tid", x.TransactionID).Str("callid", x.CallID).Bool("isAgent", x.IsAgent).Str("status", msg).Msg("Translation Playback Status Update")

	if x.IsAgent {
		partner := x.GetPartner()
		if partner != nil && partner.PlayComfort {
			if status == true {
				partner.PlayComfortUpdate(true, "Agent has Translation playback starting")
			} else {
				partner.PlayComfortUpdate(false, "Agent has Translation playback stopping")
			}
		}
	}

	if !x.IsAgent && x.PlayingComfort && status == true {
		// Playing Local and playing background noise
		x.PlayComfortUpdate(false, "Started Playing LOCAL Translation Playback")
	}

}

func (x *XServerDialog) NewRecipientBye(inviteRequest *sip.Request, inviteResponse *sip.Response) *sip.Request {

	//recipient := &sip.Uri{}
	//err := sip.ParseUri(inviteRequest.From().Value(), recipient)
	///if err != nil {
	//	log.Error().Msg("Failure parsing URI")
	//	log.Error().Err(err)
	//}

	recipient := &inviteRequest.Recipient

	cont := inviteRequest.Contact()
	if cont != nil {
		// BYE is subsequent request
		recipient = &sip.Uri{User: cont.Address.User, Host: cont.Address.Host, Port: cont.Address.Port}
		//recipient = cont.Address
		//recipient = &cont.Address
	}

	byeRequest := sip.NewRequest(
		sip.BYE,
		*recipient.Clone(),
	)

	from := inviteResponse.From()
	to := inviteResponse.To()

	byeRequest.SipVersion = inviteRequest.SipVersion

	//if len(inviteResponse.GetHeaders("Record-Route")) > 0 {
	//	CopyHeaders("Record-Route", inviteRequest, byeRequest)
	//}

	if len(inviteResponse.GetHeaders("Record-Route")) > 0 {
		CustomCopyHeaders("Record-Route", "Route", inviteRequest, byeRequest)
	}

	//if len(inviteResponse.GetHeaders("Via")) > 0 {
	//	CopyHeaders("Via", inviteResponse, byeRequest)
	//}

	//if len(inviteRequest.GetHeaders("Allow")) > 0 {
	//	CopyHeaders("Allow", inviteRequest, byeRequest)
	//}

	if len(inviteRequest.GetHeaders("Accept")) > 0 {
		CopyHeaders("Accept", inviteRequest, byeRequest)
	}

	maxForwardsHeader := sip.MaxForwardsHeader(68)
	byeRequest.AppendHeader(&maxForwardsHeader)
	if h := inviteRequest.From(); h != nil {
		//byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	if h := inviteRequest.To(); h != nil {
		//byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	fHeader := sip.NewHeader("From", to.Value())
	tHeader := sip.NewHeader("To", from.Value())
	byeRequest.AppendHeader(fHeader)
	byeRequest.AppendHeader(tHeader)

	if h := inviteRequest.CallID(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	if h := inviteRequest.CSeq(); h != nil {
		byeRequest.AppendHeader(sip.HeaderClone(h))
	}

	cseq := byeRequest.CSeq()
	cseq.MethodName = sip.BYE

	byeRequest.SetTransport(inviteRequest.Transport())
	byeRequest.SetSource(inviteRequest.Destination())
	byeRequest.SetDestination(inviteRequest.Source())

	uahdr := sip.NewHeader("User-Agent", "ADDI")
	byeRequest.AppendHeader(uahdr)

	return byeRequest
}

func reverseClone(slice []sip.Header) []sip.Header {
	reversed := make([]sip.Header, len(slice))
	for i, j := 0, len(slice)-1; j >= 0; i, j = i+1, j-1 {
		reversed[i] = slice[j]
	}
	return reversed
}

func CopyHeadersReverse(name string, from, to sip.Message) {
	for _, h := range reverseClone(from.GetHeaders(name)) {
		to.AppendHeader(h)
	}
}

func CopyHeaders(name string, from, to sip.Message) {
	for _, h := range from.GetHeaders(name) {
		to.AppendHeader(h)
	}
}

func CustomCopyHeaders(nameFrom string, nameTo string, from, to sip.Message) {
	for _, h := range from.GetHeaders(nameFrom) {
		newHdr := sip.NewHeader(nameTo, h.Value())
		to.AppendHeader(newHdr)
	}
}
