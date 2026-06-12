package main

import (
	"log"
	"net/http"

	"github.com/Reydeuss/bouncer/chat"
	"github.com/Reydeuss/bouncer/server"
)

func main() {
	// Initialize the memory-only hub
	hub := chat.NewHub()

	// Start the hub execution loop in the background
	go hub.Run()

	// Pass the running hub to routing layer
	mux := server.SetupRoutes(hub)

	log.Println("Bouncer backend starting on :8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}