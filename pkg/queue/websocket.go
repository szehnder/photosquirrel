package queue

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketHub maintains the set of active clients and broadcasts messages to them
type WebSocketHub struct {
	clients    map[*WebSocketClient]bool
	broadcast  chan []byte
	register   chan *WebSocketClient
	unregister chan *WebSocketClient
}

// WebSocketClient represents a single WebSocket connection
type WebSocketClient struct {
	conn *websocket.Conn
	send chan []byte
}

// WebSocketMessage represents a message sent over WebSocket
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// TaskUpdateMessage represents a task state change notification
type TaskUpdateMessage struct {
	QueueName string `json:"queue_name"`
	TaskID    string `json:"task_id"`
	Action    string `json:"action"`
	Status    string `json:"status,omitempty"`
}

// QueueUpdateMessage represents a queue-level change notification
type QueueUpdateMessage struct {
	QueueName string                 `json:"queue_name"`
	Action    string                 `json:"action"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*WebSocketClient]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *WebSocketClient),
		unregister: make(chan *WebSocketClient),
	}
}

// Run starts the WebSocket hub
func (h *WebSocketHub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// Close all connections
			for client := range h.clients {
				close(client.send)
			}
			return

		case client := <-h.register:
			h.clients[client] = true
			log.Printf("WebSocket client connected. Total clients: %d", len(h.clients))

			// Send initial state to new client
			h.sendWelcomeMessage(client)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("WebSocket client disconnected. Total clients: %d", len(h.clients))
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
		}
	}
}

// RegisterClient registers a new WebSocket client
func (h *WebSocketHub) RegisterClient(client *WebSocketClient) {
	h.register <- client
}

// UnregisterClient unregisters a WebSocket client
func (h *WebSocketHub) UnregisterClient(client *WebSocketClient) {
	h.unregister <- client
}

// BroadcastMetrics broadcasts queue metrics to all connected clients
func (h *WebSocketHub) BroadcastMetrics(metrics map[string]*QueueMetrics) {
	message := WebSocketMessage{
		Type:      "metrics_update",
		Timestamp: time.Now().Unix(),
		Data:      metrics,
	}

	h.broadcastMessage(message)
}

// BroadcastTaskUpdate broadcasts a task state change to all connected clients
func (h *WebSocketHub) BroadcastTaskUpdate(queueName, taskID, action string) {
	message := WebSocketMessage{
		Type:      "task_update",
		Timestamp: time.Now().Unix(),
		Data: TaskUpdateMessage{
			QueueName: queueName,
			TaskID:    taskID,
			Action:    action,
		},
	}

	h.broadcastMessage(message)
}

// BroadcastQueueUpdate broadcasts a queue-level change to all connected clients
func (h *WebSocketHub) BroadcastQueueUpdate(queueName, action string, data map[string]interface{}) {
	message := WebSocketMessage{
		Type:      "queue_update",
		Timestamp: time.Now().Unix(),
		Data: QueueUpdateMessage{
			QueueName: queueName,
			Action:    action,
			Data:      data,
		},
	}

	h.broadcastMessage(message)
}

// broadcastMessage sends a message to all connected clients
func (h *WebSocketHub) broadcastMessage(message WebSocketMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal WebSocket message: %v", err)
		return
	}

	select {
	case h.broadcast <- data:
	default:
		log.Printf("WebSocket broadcast channel full, dropping message")
	}
}

// sendWelcomeMessage sends initial state to a newly connected client
func (h *WebSocketHub) sendWelcomeMessage(client *WebSocketClient) {
	message := WebSocketMessage{
		Type:      "welcome",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"message": "Connected to queue monitoring",
			"version": "1.0",
		},
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal welcome message: %v", err)
		return
	}

	select {
	case client.send <- data:
	default:
		close(client.send)
		delete(h.clients, client)
	}
}

// ReadPump pumps messages from the websocket connection to the hub
func (c *WebSocketClient) ReadPump(hub *WebSocketHub) {
	defer func() {
		hub.UnregisterClient(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

// WritePump pumps messages from the hub to the websocket connection
func (c *WebSocketClient) WritePump(hub *WebSocketHub) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}