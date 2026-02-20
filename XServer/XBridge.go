package XServer

import (
	"Translator/XSERVICE/TOOLS"
	"bytes"
	"encoding/binary"
	"github.com/google/uuid"
	"github.com/pion/rtp"
	"github.com/rs/zerolog/log"
	"github.com/zaf/g711"
)

type XBridgeInfo struct {
	// XBridgeInfo is a struct that contains information about the bridge connection
	CallID           string
	LocalConnection  int
	RemoteConnection int
	Mode             int // Idle, Loopback, Partnered
	Who              *XServerDialog
}

type XBridgeData struct {
	LocalBytes  bytes.Buffer
	RemoteBytes bytes.Buffer
	RelayBytes  bytes.Buffer

	PlayingLocal       bool
	PlayingTranslation bool
}

func (conn *XBridgeData) Flush() {
	conn.LocalBytes.Truncate(0)
	conn.RemoteBytes.Truncate(0)
	conn.RelayBytes.Truncate(0)
}

type XBridge struct {
	// XBridge is a bridge between XClients

	BridgeID  string
	BrideCode string

	ReduceVolumeValue float32
	SpeechThreshold   float64

	JoinTone       []byte
	LeaveTone      []byte
	StartTranslate []byte

	// Connection1 and Connection2 are the two connections that the bridge is bridging
	Connection1 *XBridgeInfo
	Connection2 *XBridgeInfo

	Connections []*XBridgeData

	AmplitudeA TOOLS.Amplitude
	AmplitudeB TOOLS.Amplitude
}

func NewXBridge() *XBridge {
	// NewXBridge is a constructor for the XBridge
	// It will return a new XBridge object
	x1 := &XBridgeInfo{}
	x1.Mode = Idle
	x1.LocalConnection = 0
	x1.RemoteConnection = 1

	x2 := &XBridgeInfo{}
	x2.Mode = Idle
	x2.LocalConnection = 1
	x2.RemoteConnection = 0

	rtn := &XBridge{}
	rtn.Connection1 = x1
	rtn.Connection2 = x2

	cx1 := &XBridgeData{}
	cx1.RelayBytes = bytes.Buffer{}
	cx1.LocalBytes = bytes.Buffer{}
	cx1.RemoteBytes = bytes.Buffer{}

	cx2 := &XBridgeData{}
	cx2.RelayBytes = bytes.Buffer{}
	cx2.LocalBytes = bytes.Buffer{}
	cx2.RemoteBytes = bytes.Buffer{}

	rtn.Connections = []*XBridgeData{cx1, cx2}

	// SHAWN VOLUME
	rtn.ReduceVolumeValue = 0.0
	rtn.SpeechThreshold = 300

	rtn.BridgeID = uuid.NewString()
	rtn.BrideCode = ""

	rtn.AmplitudeA = TOOLS.Amplitude{}
	rtn.AmplitudeB = TOOLS.Amplitude{}

	return rtn
}

func (bridge *XBridge) HasBridgeCode() bool {
	return len(bridge.BrideCode) > 0
}

func (bridge *XBridge) SetBridgeCode(code string) {
	bridge.BrideCode = code
	log.Info().Str("Code", code).Str("BridgeID", bridge.BridgeID).Msg("Set Bridge Code")
}

func (bridge *XBridge) Partner(con *XBridgeInfo) *XServerDialog {
	// Partner is a function that returns if the bridge is partnered
	if con == bridge.Connection1 {
		return bridge.Connection2.Who
	} else {
		return bridge.Connection1.Who
	}
}

func (bridge *XBridge) BridgeJoin(CallID string, who *XServerDialog) *XBridgeInfo {
	// Bridge is a function that bridges the two connections
	// It reads from one connection and writes to the other
	// It does this for both connections
	// It is a blocking function
	// It will run until one of the connections is closed

	if bridge.Connection1.Mode == Idle || bridge.Connection1.Who == who {
		if bridge.Connection2.Mode == Idle {
			bridge.ChangeMode(bridge.Connection1, Loopback)
		} else {
			bridge.ChangeMode(bridge.Connection1, Partnered)
			bridge.ChangeMode(bridge.Connection2, Partnered)
		}
		bridge.Connection1.Who = who
		bridge.Connection1.CallID = CallID
		log.Info().Int("Connection", 0).Str("Mode", bridge.GetMode(bridge.Connection1.Mode)).Msg("Bridge Join")
		return bridge.Connection1
	}

	if bridge.Connection2.Mode == Idle || bridge.Connection2.Who == who {
		if bridge.Connection1.Mode == Idle {
			bridge.ChangeMode(bridge.Connection1, Loopback)
		} else {
			bridge.ChangeMode(bridge.Connection2, Partnered)
			bridge.ChangeMode(bridge.Connection1, Partnered)
		}
		bridge.Connection2.Who = who
		bridge.Connection2.CallID = CallID
		log.Info().Int("Connection", 1).Str("Mode", bridge.GetMode(bridge.Connection2.Mode)).Msg("Bridge Join")
		return bridge.Connection2
	}

	return nil
}

func (bridge *XBridge) BridgeLeave(con *XBridgeInfo) {
	// BridgeLeave is a function that closes the bridge
	// It will close the connection that is specified

	autoClose := false
	if bridge.Connection1.Who != nil && bridge.Connection1.Who.Profile_Directory.OutboundClose == true {
		autoClose = true
	}

	if bridge.Connection2.Who != nil && bridge.Connection2.Who.Profile_Directory.OutboundClose == true {
		autoClose = true
	}

	if con == bridge.Connection1 {
		log.Info().Str("tid", bridge.Connection1.Who.TransactionID).
			Str("callid", bridge.Connection1.Who.CallID).
			Bool("AutoClose", autoClose).
			Msg("Connection 1 leaving Bridge")

		bridge.ChangeMode(bridge.Connection1, Idle)
		bridge.Connection1.CallID = ""
		bridge.Connections[0].Flush()
		if bridge.Connection2.Mode == Partnered || bridge.Connection2.Mode == Loopback {
			bridge.ChangeMode(bridge.Connection2, Loopback)
			if bridge.Connection1.Who != nil && autoClose {
				log.Info().Str("callid", bridge.Connection2.CallID).Msg("Closing other connection - AutoClose")
				bridge.Connection2.Who.SendBye()

			}
		}
		bridge.Connection1.Who = nil
		log.Info().Int("Connection", 0).Msg("Bridge Leave")
		return
	}

	if con == bridge.Connection2 {
		log.Info().Str("tid", bridge.Connection1.Who.TransactionID).
			Str("callid", bridge.Connection1.Who.CallID).
			Bool("AutoClose", autoClose).
			Msg("Connection 2 leaving Bridge")

		bridge.ChangeMode(bridge.Connection2, Idle)
		bridge.Connection2.CallID = ""
		bridge.Connections[1].Flush()
		if bridge.Connection1.Mode == Partnered || bridge.Connection1.Mode == Loopback {
			bridge.ChangeMode(bridge.Connection1, Loopback)
			if bridge.Connection2.Who != nil && autoClose {
				log.Info().Str("callid", bridge.Connection1.CallID).Msg("Closing other connection - AutoClose")
				bridge.Connection1.Who.SendBye()

			}

		}
		log.Info().Int("Connection", 1).Msg("Bridge Leave")
		return
	}
}

func (bridge *XBridge) GetMode(x int) string {
	// GetMode is a function that returns the mode of the connection
	// It will return the mode of the connection that is specified
	ms := "Idle"
	if x == Loopback {
		ms = "Loopback"
	}

	if x == Partnered {
		ms = "Partnered"
	}
	return ms
}

func (bridge *XBridge) ChangeMode(con *XBridgeInfo, mode int) {
	// ChangeMode is a function that changes the mode of the connection
	// It will change the mode of the connection that is specified

	oldMode := bridge.GetMode(con.Mode)
	con.Mode = mode
	newMode := bridge.GetMode(mode)

	log.Info().Int("Connection", con.LocalConnection).Str("OldMode", oldMode).Str("NewMode", newMode).Msg("Bridge Connection Mode Change")
}

func (bridge *XBridge) PacketRX(con *XBridgeInfo, rtp *rtp.Packet) (bool, bool, error) {
	// PlayLocal is a function that writes data to the buffer - depending on state of the connection
	// It will write data to the local buffer of the connection that is specified

	if rtp == nil {
		return false, false, nil
	}

	if len(rtp.Payload) < 160 {
		return false, false, nil
	}

	local := [320]byte{}
	remote := [320]byte{}
	relay := [320]byte{}

	handled := false
	szLocal, szRemote, szRelay := 0, 0, 0

	myConn := bridge.Connections[con.LocalConnection]
	szLocal, _ = myConn.LocalBytes.Read(local[:])
	szRemote, _ = myConn.RemoteBytes.Read(remote[:])

	// We do this to prevent the relay buffer from being read if we have remote date pushed
	if szRemote == 0 {
		szRelay, _ = myConn.RelayBytes.Read(relay[:])
	} else {
		myConn.RelayBytes.Truncate(0)
	}

	sz := 0

	/*
		localPCM := g711.DecodeUlaw(local[:])
		remotePCM := g711.DecodeUlaw(remote[:])

		var relayPCM []byte
		if con.Mode == Partnered && n3 > 0 {
			relayPCM = g711.DecodeUlaw(relay[:])
		}

		szLocal := len(local)
		szRemote := len(remote)
		szRelay := len(relay)
	*/

	if szLocal > sz {
		sz = szLocal
	}

	if szRemote > sz {
		sz = szRemote
	}

	if szRelay > sz {
		sz = szRelay
	}

	if sz < 320 {
		sz = 320
	}

	playPCM := make([]byte, sz)

	var sample1, sample2, sample3, play16 int16
	sampleCount := 0
	didLocal := false
	didRemote := false

	for i := 0; i < sz; i += 2 {
		// Extract 16-bit sample from bytes
		sample1 = int16(0)
		sample2 = int16(0)
		sample3 = int16(0)
		play16 = int16(0)

		if i < szLocal {
			sample1 = int16(local[i]) | (int16(local[i+1]) << 8)
			sampleCount++
			didLocal = true
		}

		if i < szRemote {
			sample2 = int16(remote[i]) | (int16(remote[i+1]) << 8)
			sampleCount++
			didRemote = true
		}

		if i < szRelay {
			sample3 = int16(relay[i]) | (int16(relay[i+1]) << 8)
			sampleCount++
		}

		if sampleCount > 0 {
			play16 = (sample1 + sample2 + sample3) / int16(sampleCount)
		}

		sampleCount = 0

		/*
			// Scale and clip as before
			scaledSample := int16(float32(sample) * reductionFactor)
			if scaledSample > 32767 {
				scaledSample = 32767
			} else if scaledSample < -32768 {
				scaledSample = -32768
			}
		*/

		// Convert back to bytes and store
		playPCM[i] = byte(play16)
		playPCM[i+1] = byte(play16 >> 8)
	}

	if !myConn.PlayingTranslation && didRemote {
		myConn.PlayingTranslation = true
		con.Who.TranslationAudioStatusUpdate(true)
	}

	if myConn.PlayingTranslation && !didRemote {
		myConn.PlayingTranslation = false
		con.Who.TranslationAudioStatusUpdate(false)
	}

	if !myConn.PlayingLocal && didLocal {
		myConn.PlayingLocal = true
		con.Who.LocalAudioStatusUpdate(true)
	}

	if myConn.PlayingLocal && !didLocal {
		myConn.PlayingLocal = false
		con.Who.LocalAudioStatusUpdate(false)
	}

	relayBytes := g711.DecodeUlaw(rtp.Payload)

	//isSpeech, energy := bridge.isSpeechBytes(relayBytes, bridge.SpeechThreshold)
	isSpeech, _ := bridge.isSpeechBytes(relayBytes, bridge.SpeechThreshold)

	//log.Debug().Str("callid", con.CallID).
	//	Bool("speech", isSpeech).
	//	Bool("isAgent", con.Who.IsAgent).
	//	Float64("energy", energy).
	//	Msgf("Packet Read: Mode: %d    Local: %d, Remote: %d, Relay: %d", con.Mode, szLocal, szRemote, szRelay)

	if con.Mode == Partnered {
		relayBytes = bridge.reduceVolumeBytes(relayBytes, bridge.ReduceVolumeValue)
		bridge.Connections[con.RemoteConnection].RelayBytes.Write(relayBytes)
	}

	szp := len(rtp.Payload)
	newPayload := g711.EncodeUlaw(playPCM)
	if len(newPayload) != szp {
		log.Error().Msgf("PacketRX: Payload size mismatch: %d != %d", len(newPayload), szp)
	}
	//for i := 0; i < len(newPayload); i++ {
	//	rtp.Payload[i] = newPayload[i]
	//}
	rtp.Payload = newPayload

	handled = true

	return handled, isSpeech, nil
}

func (bridge *XBridge) calculateEnergyBytes(audio []byte) float64 {
	var sum float64
	for i := 0; i < len(audio); i += 2 {
		sample := int16(binary.LittleEndian.Uint16(audio[i : i+2]))
		sum += float64(sample * sample)
	}
	return sum / float64(len(audio)/2)
}

func (bridge *XBridge) isSpeechBytes(audio []byte, threshold float64) (bool, float64) {
	//energy := bridge.calculateEnergyBytes(audio)
	energy2 := bridge.AmplitudeA.RunByteArray(audio)
	if energy2 > threshold {
		//log.Info().Float64("Energy2", energy2).Msg("Energy")
		return true, energy2
	}
	//return energy > threshold
	return false, energy2
}

func (bridge *XBridge) reduceVolumeBytes(data []byte, reductionFactor float32) []byte {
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

func (bridge *XBridge) PlayLocal(con *XBridgeInfo, data []byte, flush bool, IsG711 bool) {
	// PlayLocal is a function that writes data to the local buffer
	// It will write data to the local buffer of the connection that is specified
	c := con.LocalConnection
	var newData []byte
	if IsG711 {
		newData = g711.DecodeUlaw(data)
	} else {
		newData = data
	}
	if flush {
		bridge.Connections[c].LocalBytes.Truncate(0)
	}
	bridge.Connections[c].LocalBytes.Write(newData)
	log.Info().Str("callid", con.CallID).Int("bytes", len(newData)).Int("connection", con.LocalConnection).Msg("Write Audio Bytes to Buffer for Local Playback")
}

func (bridge *XBridge) PlayRemote(con *XBridgeInfo, data []byte, flush bool, IsG711 bool) {
	// PlayRelay is a function that writes data to the OTHER relay buffer
	// It will write data to the relay buffer of the connection that is connected
	c := con.RemoteConnection
	var newData []byte
	if IsG711 {
		newData = g711.DecodeUlaw(data)
	} else {
		newData = data
	}

	if con.Mode == Loopback {
		c = con.LocalConnection
	}
	if flush {
		bridge.Connections[c].RemoteBytes.Truncate(0)
	}
	bridge.Connections[c].RemoteBytes.Write(newData)
}

func (bridge *XBridge) RelayRemote(con *XBridgeInfo, data []byte, IsG711 bool) {
	// PlayRelay is a function that writes data to the OTHER relay buffer and
	// decreases the volume/energy by 80%+ so that user can here something
	// It will write data to the relay buffer of the connection that is connected

	if con.Mode != Partnered {
		return
	}

	c := con.RemoteConnection
	var newData []byte
	if IsG711 {
		newData = g711.DecodeUlaw(data)
	} else {
		newData = data
	}
	bridge.Connections[c].RemoteBytes.Write(newData)

}
