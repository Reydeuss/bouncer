package chat

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer (512 bytes is plenty for simple text chat).
	maxMessageSize = 512
)

type Client struct {
	hub  *Hub              // Reference to the central hub so we can talk to it
	conn *websocket.Conn   // The actual low-level network socket to the browser
	send chan Message      // A buffered channel of outbound messages waiting to be sent to this user
}

// ServeWebSocket is called by the server package to upgrade the connection
// and hand control over to the chat domain.
func ServeWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Upgrade the plain HTTP request to a WebSocket connection.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Allows Svelte on localhost:5173 to connect to Go on :8080
	})
	if err != nil {
		log.Println("WebSocket upgrade failed:", err)
		return
	}

	// Instantiate Client
	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan Message, 256), // Buffered to handle sudden bursts of traffic
	}

	// Send the client to the hub's registration channel
	hub.register <- client

	// Start the concurrent read and write operations
	// These run in the background, keeping the connection alive without blocking the server handler
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the websocket connection to the hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close(websocket.StatusGoingAway, "client disconnected")
	}()

	c.conn.SetReadLimit(maxMessageSize)

	for {
		ctx, cancel := context.WithTimeout(context.Background(), pongWait)
		var msg Message
		err := wsjson.Read(ctx, c.conn, &msg)
		cancel()

		if err != nil {
			log.Println("Read error / client disconnected:", err)
			break
		}

		c.hub.broadcast <- msg
	}
}

// writePump pumps messages from the hub to the websocket connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close(websocket.StatusNormalClosure, "closing writer")
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				// The hub closed our channel. Send a clean close frame instead of WriteMessage.
				c.conn.Close(websocket.StatusNormalClosure, "channel closed by hub")
				return
			}

			ctx, cancel := context.WithTimeout(context.Background(), writeWait)
			err := wsjson.Write(ctx, c.conn, message)
			cancel()
			if err != nil {
				log.Println("Write error:", err)
				return
			}

		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), writeWait)
			err := c.conn.Ping(ctx)
			cancel()
			if err != nil {
				log.Println("Ping error:", err)
				return
			}
		}
	}
}
