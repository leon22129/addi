package XServer

import (
	"Translator/XSERVICE/TRANSCRIPTION"
	"encoding/json"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"net/http"
)

type XLiveServer struct {
	Hubs map[string]*Hub

	Server             *TranslationServer
	InboundTranslation func(string, string)
}

func (x *XLiveServer) Init() {
	log.Info().Msg("LIVE: Hub Server Initialized")

	x.Hubs = make(map[string]*Hub)
}

func (x *XLiveServer) GetHub(tid string, auto bool) *Hub {
	if x.Hubs[tid] != nil {
		return x.Hubs[tid]
	}
	if !auto {
		return nil
	}

	return x.addHub(tid)
}

func (x *XLiveServer) addHub(tid string) *Hub {
	hub := newHub()
	hub.TransactionID = tid
	hub.parent = x
	x.Hubs[tid] = hub
	go hub.run()
	log.Info().Str("tid", tid).Msg("LIVE: Add Hub")
	return hub
}

func (x *XLiveServer) closeHub(tid string) {
	hub := x.GetHub(tid, false)
	if hub != nil {
		for client := range hub.clients {
			delete(hub.clients, client)
			close(client.send)
		}
		hub.doclose = true
		delete(x.Hubs, tid)
		log.Info().Str("tid", tid).Msg("LIVE: Hub Closed")

	}
}

func (x *XLiveServer) ServeFile(w http.ResponseWriter, r *http.Request, params router.Params) {
	tid := params.ByName("Id")
	log.Info().Str("tid", tid).Msg("Serving Live Transcription Client")
	http.ServeFile(w, r, "./XServer/xlive.html")
}

// serveWs handles websocket requests from the peer.
func (x *XLiveServer) ServeWs(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	tid := params.ByName("Id")

	if x.Server.GetTransactions()[tid] == nil {
		log.Warn().Str("tid", tid).Msg("LIVE: New Connection Request for TID that does not exist")
		w.WriteHeader(404)
		return
	}

	log.Info().Str("tid", tid).Msg("LIVE: New Connection")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Str("tid", tid)
		return
	}

	hub := x.GetHub(tid, true)
	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256)}

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	go client.writePump()
	go client.readPump()

	client.hub.register <- client

	log.Info().Str("tid", tid).Msg("LIVE: Client Running")

}

func (x *XLiveServer) SendElement(tid string, elem *TRANSCRIPTION.XTranscriptionElement) {
	hub := x.GetHub(tid, false)
	if hub == nil {
		return
	}
	data, _ := json.MarshalIndent(elem, "", "  ")
	hub.broadcast <- data
	log.Info().Str("tid", tid).Msg("LIVE: Placing Message on Pump")
}
