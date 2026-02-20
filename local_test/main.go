package main

import (
	"fmt"
	"log"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

const (
	ADDRESS = "local_ip"                     // Example: "sip:192.168.113.131:5060"
	TO      = "sip:tel_number@sipserver.com" // Example: "sip:microsoft_test@yourdomain.com"
	CALLID  = "KDGpDCUIXP"
	CSEQ    = "1 INVITE"
)

func main() {
	userAgent, err := sipgo.NewUA()
	if err != nil {
		log.Fatalf("Failed to create user agent: %v", err)
	}

	client, err := sipgo.NewClient(userAgent)
	if err != nil {
		log.Fatalf("Failed to create SIP client: %v", err)
	}

	// Parse the URI
	var uri sip.Uri
	err = sip.ParseUri(ADDRESS, &uri)
	if err != nil {
		log.Fatalf("Failed to parse URI: %v", err)
	}

	invite := sip.NewRequest(sip.INVITE, uri)

	invite.AppendHeader(sip.NewHeader("To", TO))
	invite.AppendHeader(sip.NewHeader("Call-Id", CALLID))
	invite.AppendHeader(sip.NewHeader("CSeq", CSEQ))

	invite.AppendHeader(sip.NewHeader("Content-Type", "application/sdp"))

	// Sessioin Description Protocol
	sdp := "v=0\r\no=- 3361065179 3361065180 IN IP4 192.168.1.100\r\ns=Talk\r\nc=IN IP4 192.168.1.100\r\nt=0 0\r\nm=audio 5004 RTP/AVP 0\r\n"
	invite.SetBody([]byte(sdp))

	// Send the INVITE
	err = client.WriteRequest(invite)
	if err != nil {
		log.Fatalf("Failed to send INVITE: %v", err)
	}

	// Output success
	fmt.Println("INVITE sent successfully")
}
