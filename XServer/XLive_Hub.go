package XServer

import (
	"github.com/rs/zerolog/log"
	"time"
)

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	TransactionID string

	// Registered clients.
	clients map[*Client]bool

	// Inbound messages from the clients.
	broadcast chan []byte

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client

	doclose bool

	parent *XLiveServer
}

func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) run() {
	log.Info().Str("tid", h.TransactionID).Msg("LIVE: Hub Running")

	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
	}()

	for {
		if h.doclose {
			break
		}
		select {
		case client := <-h.register:
			log.Info().Str("tid", h.TransactionID).Msg("LIVE: Client Register")
			h.clients[client] = true
		case client := <-h.unregister:
			log.Info().Str("tid", h.TransactionID).Msg("LIVE: Client Unregister")
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		case <-ticker.C:
			log.Info().Str("tid", h.TransactionID).Msg("LIVE: Looping")
			if len(h.clients) == 0 || h.parent.Server.GetTransactions()[h.TransactionID] == nil {
				log.Info().Msg("LIVE: 0 Clients - exiting HUB")
				h.doclose = true
			}

		}
	}
	log.Info().Str("tid", h.TransactionID).Msg("LIVE: Hub Stopped")

}
