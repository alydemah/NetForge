package handler

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// In production this should check allowed origins
		return true
	},
}

// WSHub manages WebSocket connections and broadcasts messages
type WSHub struct {
	clients    map[*websocket.Conn]string // conn -> firewall_id
	broadcast  chan WSMessage
	register   chan *WSClient
	unregister chan *websocket.Conn
	mu         sync.RWMutex
}

type WSClient struct {
	Conn       *websocket.Conn
	FirewallID string
}

type WSMessage struct {
	FirewallID string      `json:"firewall_id"`
	Type       string      `json:"type"` // metrics, topology_update, status_change
	Data       interface{} `json:"data"`
}

func NewWSHub() *WSHub {
	hub := &WSHub{
		clients:    make(map[*websocket.Conn]string),
		broadcast:  make(chan WSMessage, 256),
		register:   make(chan *WSClient),
		unregister: make(chan *websocket.Conn),
	}
	go hub.run()
	return hub
}

func (h *WSHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.Conn] = client.FirewallID
			h.mu.Unlock()

		case conn := <-h.unregister:
			h.mu.Lock()
			delete(h.clients, conn)
			h.mu.Unlock()
			conn.Close()

		case msg := <-h.broadcast:
			h.mu.RLock()
			for conn, fwID := range h.clients {
				if fwID == msg.FirewallID || fwID == "*" {
					if err := conn.WriteJSON(msg); err != nil {
						log.Printf("ws write error: %v", err)
						h.mu.RUnlock()
						h.unregister <- conn
						h.mu.RLock()
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Broadcast sends a message to all clients subscribed to a firewall
func (h *WSHub) Broadcast(msg WSMessage) {
	h.broadcast <- msg
}

// HandleMetricsWS handles WebSocket connections for real-time metrics
func (h *WSHub) HandleMetricsWS(c *gin.Context) {
	firewallID := c.Param("id")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	h.register <- &WSClient{
		Conn:       conn,
		FirewallID: firewallID,
	}

	// Keep connection alive and listen for close
	defer func() {
		h.unregister <- conn
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// HandleEventsWS handles WebSocket connections for topology events
func (h *WSHub) HandleEventsWS(c *gin.Context) {
	// Same handler as metrics — the difference is in what messages are broadcast
	h.HandleMetricsWS(c)
}
