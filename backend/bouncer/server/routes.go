package server

import (
	"net/http"

	"github.com/Reydeuss/bouncer/chat"
)

// SetupRoutes links incoming HTTP paths to the chat domain handlers
func SetupRoutes(hub *chat.Hub) *http.ServeMux {
	mux := http.NewServeMux()

	// Handle the WebSocket upgrade endpoint
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		chat.ServeWebSocket(hub, w, r)
	})

	return mux
}