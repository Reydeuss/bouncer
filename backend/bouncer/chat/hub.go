package chat

import (
	"log"
)

type Hub struct {
	// Map of registered clients tracking our custom wrapper abstraction
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan Message

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client
}

// NewHub initializes and returns a ready-to-run Hub instance
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client), // Fixed: properly initialize unregister channel
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				// Closing this channel signals the client's writePump to close out natively
				close(client.send)
			}

		case message := <-h.broadcast:
			// Loop through all currently connected client wrappers
			for client := range h.clients {
				select {
				// Instantly push the message into the client's localized memory buffer
				case client.send <- message:
				default:
					log.Printf("Client buffer full, dropping connection asynchronously")
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}