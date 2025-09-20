package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/szehnder/imagehoarder/pkg/analytics"
)

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Analytics dashboard for real-time data
	dashboard *analytics.AnalyticsDashboard

	// Configuration
	config HubConfig

	// Mutex for thread safety
	mutex sync.RWMutex

	// Context for graceful shutdown
	ctx    context.Context
	cancel context.CancelFunc

	// Logger
	logger *slog.Logger
}

type HubConfig struct {
	// WebSocket settings
	ReadBufferSize  int           `json:"read_buffer_size"`
	WriteBufferSize int           `json:"write_buffer_size"`
	CheckOrigin     bool          `json:"check_origin"`

	// Timing settings
	WriteWait       time.Duration `json:"write_wait"`
	PongWait        time.Duration `json:"pong_wait"`
	PingPeriod      time.Duration `json:"ping_period"`

	// Update intervals
	MetricsUpdateInterval    time.Duration `json:"metrics_update_interval"`
	ProgressUpdateInterval   time.Duration `json:"progress_update_interval"`

	// Limits
	MaxClients      int `json:"max_clients"`
	MaxMessageSize  int `json:"max_message_size"`

	// Authentication
	RequireAuth     bool   `json:"require_auth"`
	AuthToken       string `json:"auth_token,omitempty"`
}

// Client is a middleman between the websocket connection and the hub
type Client struct {
	hub *Hub

	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// Client metadata
	id         string
	remoteAddr string
	userAgent  string
	connected  time.Time

	// Subscription filters
	subscriptions []SubscriptionFilter
	mutex         sync.RWMutex
}

type SubscriptionFilter struct {
	Type    MessageType            `json:"type"`
	Filters map[string]interface{} `json:"filters,omitempty"`
}

// Message types for WebSocket communication
type MessageType string

const (
	MsgTypeMetrics     MessageType = "metrics"
	MsgTypeProgress    MessageType = "progress"
	MsgTypeAlert       MessageType = "alert"
	MsgTypeInsight     MessageType = "insight"
	MsgTypeEvent       MessageType = "event"
	MsgTypeHeartbeat   MessageType = "heartbeat"
	MsgTypeSubscribe   MessageType = "subscribe"
	MsgTypeUnsubscribe MessageType = "unsubscribe"
	MsgTypeError       MessageType = "error"
)

// WebSocket message structure
type Message struct {
	Type      MessageType     `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Data      interface{}     `json:"data,omitempty"`
	Error     string          `json:"error,omitempty"`
	ID        string          `json:"id,omitempty"`
}

// Real-time data structures
type MetricsUpdate struct {
	SystemMetrics   *analytics.SystemMetrics   `json:"system_metrics"`
	QueueStatus     *analytics.QueueStatus     `json:"queue_status"`
	CurrentScan     *analytics.CurrentScanStatus `json:"current_scan,omitempty"`
	RecentActivity  []analytics.ActivityEvent  `json:"recent_activity"`
	Alerts          []analytics.Alert          `json:"alerts"`
}

type ProgressUpdate struct {
	ScanID              string        `json:"scan_id"`
	Progress            float64       `json:"progress"`
	CurrentFile         string        `json:"current_file"`
	FilesProcessed      int64         `json:"files_processed"`
	FilesTotal          int64         `json:"files_total"`
	DuplicatesFound     int64         `json:"duplicates_found"`
	ElapsedTime         time.Duration `json:"elapsed_time"`
	EstimatedTimeRemaining time.Duration `json:"estimated_time_remaining"`
	ThroughputMBps      float64       `json:"throughput_mbps"`
	Status              string        `json:"status"`
}

type HeartbeatData struct {
	ServerTime    time.Time `json:"server_time"`
	ClientCount   int       `json:"client_count"`
	ServerStatus  string    `json:"server_status"`
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connections from any origin in development
	},
}

// NewHub creates a new WebSocket hub
func NewHub(dashboard *analytics.AnalyticsDashboard, config HubConfig, logger *slog.Logger) *Hub {
	ctx, cancel := context.WithCancel(context.Background())

	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		dashboard:  dashboard,
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		logger:     logger,
	}
}

// Run starts the hub
func (h *Hub) Run() {
	h.logger.Info("Starting WebSocket hub")

	// Start periodic updates
	go h.startPeriodicUpdates()

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)

		case <-h.ctx.Done():
			h.logger.Info("WebSocket hub shutting down")
			return
		}
	}
}

// Shutdown gracefully shuts down the hub
func (h *Hub) Shutdown() {
	h.logger.Info("Shutting down WebSocket hub")
	h.cancel()

	// Close all client connections
	h.mutex.Lock()
	for client := range h.clients {
		close(client.send)
		client.conn.Close()
	}
	h.mutex.Unlock()
}

// ServeWS handles websocket requests from the peer
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	// Check client limit
	h.mutex.RLock()
	clientCount := len(h.clients)
	h.mutex.RUnlock()

	if clientCount >= h.config.MaxClients {
		http.Error(w, "Maximum clients reached", http.StatusServiceUnavailable)
		return
	}

	// Upgrade connection
	upgrader.ReadBufferSize = h.config.ReadBufferSize
	upgrader.WriteBufferSize = h.config.WriteBufferSize
	upgrader.CheckOrigin = func(r *http.Request) bool { return h.config.CheckOrigin }

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("WebSocket upgrade failed", "error", err)
		return
	}

	// Create client
	client := &Client{
		hub:           h,
		conn:          conn,
		send:          make(chan []byte, 256),
		id:            generateClientID(),
		remoteAddr:    r.RemoteAddr,
		userAgent:     r.UserAgent(),
		connected:     time.Now(),
		subscriptions: make([]SubscriptionFilter, 0),
	}

	h.logger.Info("New WebSocket client connected",
		"client_id", client.id,
		"remote_addr", client.remoteAddr)

	// Register client and start goroutines
	h.register <- client

	// Allow collection of memory referenced by the caller by doing all work in new goroutines
	go client.writePump()
	go client.readPump()
}

func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	h.clients[client] = true
	h.mutex.Unlock()

	h.logger.Info("Client registered", "client_id", client.id, "total_clients", len(h.clients))

	// Send welcome message with current metrics
	welcomeData := MetricsUpdate{}
	if metrics := h.dashboard.GetRealTimeMetrics(); metrics != nil {
		welcomeData.SystemMetrics = metrics.SystemMetrics
		welcomeData.QueueStatus = metrics.QueueStatus
		welcomeData.CurrentScan = metrics.CurrentScan
		welcomeData.RecentActivity = metrics.RecentActivity
		welcomeData.Alerts = metrics.Alerts
	}

	client.sendMessage(Message{
		Type:      MsgTypeMetrics,
		Timestamp: time.Now(),
		Data:      welcomeData,
	})
}

func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)
	}
	h.mutex.Unlock()

	h.logger.Info("Client unregistered", "client_id", client.id, "total_clients", len(h.clients))
}

func (h *Hub) broadcastMessage(message []byte) {
	h.mutex.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mutex.RUnlock()

	// Send to all clients in parallel
	for _, client := range clients {
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, disconnect them
			h.unregister <- client
		}
	}
}

func (h *Hub) startPeriodicUpdates() {
	metricsTicker := time.NewTicker(h.config.MetricsUpdateInterval)
	heartbeatTicker := time.NewTicker(30 * time.Second)

	defer metricsTicker.Stop()
	defer heartbeatTicker.Stop()

	for {
		select {
		case <-metricsTicker.C:
			h.sendMetricsUpdate()

		case <-heartbeatTicker.C:
			h.sendHeartbeat()

		case <-h.ctx.Done():
			return
		}
	}
}

func (h *Hub) sendMetricsUpdate() {
	metrics := h.dashboard.GetRealTimeMetrics()
	if metrics == nil {
		return
	}

	update := MetricsUpdate{
		SystemMetrics:  metrics.SystemMetrics,
		QueueStatus:    metrics.QueueStatus,
		CurrentScan:    metrics.CurrentScan,
		RecentActivity: metrics.RecentActivity,
		Alerts:         metrics.Alerts,
	}

	message := Message{
		Type:      MsgTypeMetrics,
		Timestamp: time.Now(),
		Data:      update,
	}

	if data, err := json.Marshal(message); err == nil {
		h.broadcast <- data
	}
}

func (h *Hub) sendHeartbeat() {
	h.mutex.RLock()
	clientCount := len(h.clients)
	h.mutex.RUnlock()

	heartbeat := HeartbeatData{
		ServerTime:   time.Now(),
		ClientCount:  clientCount,
		ServerStatus: "healthy",
	}

	message := Message{
		Type:      MsgTypeHeartbeat,
		Timestamp: time.Now(),
		Data:      heartbeat,
	}

	if data, err := json.Marshal(message); err == nil {
		h.broadcast <- data
	}
}

// BroadcastProgress sends progress updates to all connected clients
func (h *Hub) BroadcastProgress(update ProgressUpdate) {
	message := Message{
		Type:      MsgTypeProgress,
		Timestamp: time.Now(),
		Data:      update,
	}

	if data, err := json.Marshal(message); err == nil {
		h.broadcast <- data
	}
}

// BroadcastAlert sends alerts to all connected clients
func (h *Hub) BroadcastAlert(alert analytics.Alert) {
	message := Message{
		Type:      MsgTypeAlert,
		Timestamp: time.Now(),
		Data:      alert,
	}

	if data, err := json.Marshal(message); err == nil {
		h.broadcast <- data
	}
}

// BroadcastEvent sends events to all connected clients
func (h *Hub) BroadcastEvent(event analytics.ActivityEvent) {
	message := Message{
		Type:      MsgTypeEvent,
		Timestamp: time.Now(),
		Data:      event,
	}

	if data, err := json.Marshal(message); err == nil {
		h.broadcast <- data
	}
}

// Client methods

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(int64(c.hub.config.MaxMessageSize))
	c.conn.SetReadDeadline(time.Now().Add(c.hub.config.PongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(c.hub.config.PongWait))
		return nil
	})

	for {
		_, messageData, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.hub.logger.Error("WebSocket read error", "error", err)
			}
			break
		}

		var message Message
		if err := json.Unmarshal(messageData, &message); err != nil {
			c.sendError("Invalid message format")
			continue
		}

		c.handleMessage(message)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(c.hub.config.PingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(c.hub.config.WriteWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(c.hub.config.WriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handleMessage(message Message) {
	switch message.Type {
	case MsgTypeSubscribe:
		c.handleSubscription(message)
	case MsgTypeUnsubscribe:
		c.handleUnsubscription(message)
	default:
		c.sendError("Unknown message type")
	}
}

func (c *Client) handleSubscription(message Message) {
	var filter SubscriptionFilter
	if data, ok := message.Data.(map[string]interface{}); ok {
		if msgType, ok := data["type"].(string); ok {
			filter.Type = MessageType(msgType)
			if filters, ok := data["filters"].(map[string]interface{}); ok {
				filter.Filters = filters
			}

			c.mutex.Lock()
			c.subscriptions = append(c.subscriptions, filter)
			c.mutex.Unlock()

			c.hub.logger.Info("Client subscribed", "client_id", c.id, "type", filter.Type)
		}
	}
}

func (c *Client) handleUnsubscription(message Message) {
	if data, ok := message.Data.(map[string]interface{}); ok {
		if msgType, ok := data["type"].(string); ok {
			c.mutex.Lock()
			var newSubscriptions []SubscriptionFilter
			for _, sub := range c.subscriptions {
				if sub.Type != MessageType(msgType) {
					newSubscriptions = append(newSubscriptions, sub)
				}
			}
			c.subscriptions = newSubscriptions
			c.mutex.Unlock()

			c.hub.logger.Info("Client unsubscribed", "client_id", c.id, "type", msgType)
		}
	}
}

func (c *Client) sendMessage(message Message) {
	if data, err := json.Marshal(message); err == nil {
		select {
		case c.send <- data:
		default:
			// Client's send channel is full
			c.hub.unregister <- c
		}
	}
}

func (c *Client) sendError(errorMsg string) {
	message := Message{
		Type:      MsgTypeError,
		Timestamp: time.Now(),
		Error:     errorMsg,
	}
	c.sendMessage(message)
}

// Utility functions

func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}

// DefaultHubConfig returns sensible defaults for WebSocket hub
func DefaultHubConfig() HubConfig {
	return HubConfig{
		ReadBufferSize:           1024,
		WriteBufferSize:          1024,
		CheckOrigin:              true,
		WriteWait:                10 * time.Second,
		PongWait:                 60 * time.Second,
		PingPeriod:               54 * time.Second,
		MetricsUpdateInterval:    2 * time.Second,
		ProgressUpdateInterval:   1 * time.Second,
		MaxClients:               100,
		MaxMessageSize:           512,
		RequireAuth:              false,
	}
}