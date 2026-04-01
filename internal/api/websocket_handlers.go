package api

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins for this clone. In production, restrict this.
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// WebSocketHandler handles real-time communication for chat streaming
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade failed:", err)
		return
	}
	defer conn.Close()

	log.Println("Client connected via WebSocket")

	for {
		// Read message from browser
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}

		// Echo the message back for now (placeholder for actual LLM streaming logic)
		// In a full implementation, this would parse the incoming JSON,
		// trigger the LLM provider's ChatStream method, and write the chunks back.
		log.Printf("Received WebSocket message: %s", string(p))

		responseMsg := []byte(`{"status": "received", "message": "WebSocket streaming is active but LLM integration is pending."}`)
		if err := conn.WriteMessage(messageType, responseMsg); err != nil {
			log.Println("WebSocket write error:", err)
			break
		}
	}

	log.Println("Client disconnected from WebSocket")
}
