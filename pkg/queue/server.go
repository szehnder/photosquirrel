package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// MonitoringServer provides HTTP API and WebSocket endpoints for queue monitoring
type MonitoringServer struct {
	manager    *Manager
	server     *http.Server
	hub        *WebSocketHub
	config     MonitoringConfig
	actualPort int // The port actually being used (after conflict resolution)
	ctx        context.Context
	cancel     context.CancelFunc
}

// MonitoringConfig holds configuration for the monitoring server
type MonitoringConfig struct {
	Port            int           `json:"port"`
	Enabled         bool          `json:"enabled"`
	MetricsInterval time.Duration `json:"metrics_interval"`
	AllowOrigins    []string      `json:"allow_origins"`
}

// NewMonitoringServer creates a new monitoring server
func NewMonitoringServer(manager *Manager, config MonitoringConfig) *MonitoringServer {
	if config.Port == 0 {
		config.Port = 8081
	}
	if config.MetricsInterval == 0 {
		config.MetricsInterval = time.Second
	}
	if config.AllowOrigins == nil {
		config.AllowOrigins = []string{
			"http://localhost:5173",  // Vite dev server
			"http://localhost:3000",  // React dev server
			"http://localhost:8080",  // Generic dev server
			"http://localhost:1420",  // Wails dev server
			"wails://wails",          // Wails app protocol
			"tauri://localhost",      // Tauri protocol (if needed)
			"file://",                // Local file protocol
			"app://",                 // App protocol
			"capacitor://localhost",  // Capacitor
			"ionic://localhost",      // Ionic
		}
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &MonitoringServer{
		manager: manager,
		config:  config,
		ctx:     ctx,
		cancel:  cancel,
		hub:     NewWebSocketHub(),
	}
}

// findAvailablePort finds an available port starting from the given port
func (ms *MonitoringServer) findAvailablePort(startPort int, maxAttempts int) (int, error) {
	for i := 0; i < maxAttempts; i++ {
		port := startPort + i

		// Try to listen on the port
		listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err != nil {
			// Port is in use, try the next one
			continue
		}

		// Port is available, close the test listener
		listener.Close()
		return port, nil
	}

	return 0, fmt.Errorf("no available port found after %d attempts starting from %d", maxAttempts, startPort)
}

// GetActualPort returns the port the server is actually listening on
func (ms *MonitoringServer) GetActualPort() int {
	return ms.actualPort
}

// Start begins the monitoring server
func (ms *MonitoringServer) Start() error {
	if !ms.config.Enabled {
		return nil
	}

	router := mux.NewRouter()

	// CORS middleware
	router.Use(ms.corsMiddleware)

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Queue management routes
	api.HandleFunc("/queues", ms.handleListQueues).Methods("GET")
	api.HandleFunc("/queues/{name}/tasks", ms.handleListTasks).Methods("GET")
	api.HandleFunc("/queues/{name}/task/{id}", ms.handleGetTask).Methods("GET")
	api.HandleFunc("/queues/{name}/task/{id}/retry", ms.handleRetryTask).Methods("POST")
	api.HandleFunc("/queues/{name}/task/{id}/cancel", ms.handleCancelTask).Methods("POST")
	api.HandleFunc("/queues/{name}/task/{id}", ms.handleDeleteTask).Methods("DELETE")
	api.HandleFunc("/queues/{name}/clear", ms.handleClearQueue).Methods("POST")

	// Metrics routes
	api.HandleFunc("/metrics", ms.handleMetrics).Methods("GET")
	api.HandleFunc("/stats", ms.handleStats).Methods("GET")

	// WebSocket endpoint
	api.HandleFunc("/ws", ms.handleWebSocket)

	// Static file serving for dashboard (optional)
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./queue-dashboard/")))

	// Find an available port
	actualPort, err := ms.findAvailablePort(ms.config.Port, 10)
	if err != nil {
		return fmt.Errorf("failed to find available port: %w", err)
	}
	ms.actualPort = actualPort

	ms.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", actualPort),
		Handler: router,
	}

	// Start WebSocket hub
	go ms.hub.Run(ms.ctx)

	// Start metrics broadcaster
	go ms.broadcastMetrics()

	if actualPort != ms.config.Port {
		log.Printf("Queue monitoring server starting on port %d (requested %d was unavailable)", actualPort, ms.config.Port)
	} else {
		log.Printf("Queue monitoring server starting on port %d", actualPort)
	}

	return ms.server.ListenAndServe()
}

// Stop gracefully shuts down the monitoring server
func (ms *MonitoringServer) Stop() error {
	if ms.cancel != nil {
		ms.cancel()
	}

	if ms.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return ms.server.Shutdown(ctx)
	}

	return nil
}

// corsMiddleware adds CORS headers
func (ms *MonitoringServer) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		log.Printf("CORS request from origin: '%s'", origin)

		// Check if origin is allowed
		allowed := false

		// Allow requests without origin (common for Wails WebView)
		if origin == "" {
			allowed = true
			log.Printf("Allowing request with no origin")
		} else {
			// Check exact matches first
			for _, allowedOrigin := range ms.config.AllowOrigins {
				if origin == allowedOrigin {
					allowed = true
					log.Printf("Allowing exact origin match: '%s'", origin)
					break
				}
			}

			// Also allow Wails and other app protocols
			if !allowed {
				if strings.HasPrefix(origin, "wails://") ||
				   strings.HasPrefix(origin, "app://") ||
				   strings.HasPrefix(origin, "file://") ||
				   strings.HasPrefix(origin, "http://localhost:") ||
				   strings.HasPrefix(origin, "https://localhost:") {
					allowed = true
					log.Printf("Allowing app/localhost origin: '%s'", origin)
				}
			}
		}

		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else if allowed && origin == "" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// handleListQueues returns all queues with their metrics
func (ms *MonitoringServer) handleListQueues(w http.ResponseWriter, r *http.Request) {
	metrics := ms.manager.GetAllMetrics()
	queueNames := ms.manager.GetQueueNames()

	response := make(map[string]interface{})
	response["queues"] = make([]map[string]interface{}, len(queueNames))

	for i, name := range queueNames {
		queueInfo := map[string]interface{}{
			"name":    name,
			"metrics": metrics[name],
		}

		if queue, err := ms.manager.GetQueue(name); err == nil {
			queueInfo["running"] = queue.IsRunning()
		}

		response["queues"].([]map[string]interface{})[i] = queueInfo
	}

	response["total_queues"] = len(queueNames)
	response["timestamp"] = time.Now().Unix()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleListTasks returns paginated tasks for a specific queue
func (ms *MonitoringServer) handleListTasks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]

	// Parse query parameters
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 1000 {
		limit = 50
	}

	search := r.URL.Query().Get("search")
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "created_at"
	}

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	// Get tasks with pagination
	tasks, total, err := ms.listTasksWithPagination(queue, status, page, limit, search, sortBy)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list tasks: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"tasks":       tasks,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (total + limit - 1) / limit,
		"status":      status,
		"queue_name":  queueName,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetTask returns details for a specific task
func (ms *MonitoringServer) handleGetTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]
	taskID := vars["id"]

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	task, err := ms.getTaskByID(queue, taskID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Task not found: %s", taskID), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// handleRetryTask retries a failed task
func (ms *MonitoringServer) handleRetryTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]
	taskID := vars["id"]

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	err = queue.operations.RetryTask(queueName, taskID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to retry task: %v", err), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	ms.hub.BroadcastTaskUpdate(queueName, taskID, "retried")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Task retried successfully",
		"task_id": taskID,
	})
}

// handleCancelTask cancels a pending task
func (ms *MonitoringServer) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]
	taskID := vars["id"]

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	err = queue.operations.moveTask(queueName, taskID, "pending", "failed", "Cancelled by user")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to cancel task: %v", err), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	ms.hub.BroadcastTaskUpdate(queueName, taskID, "cancelled")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Task cancelled successfully",
		"task_id": taskID,
	})
}

// handleDeleteTask deletes a completed or failed task
func (ms *MonitoringServer) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]
	taskID := vars["id"]

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	err = ms.deleteTaskByID(queue, taskID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete task: %v", err), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	ms.hub.BroadcastTaskUpdate(queueName, taskID, "deleted")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Task deleted successfully",
		"task_id": taskID,
	})
}

// handleClearQueue clears completed or failed tasks from a queue
func (ms *MonitoringServer) handleClearQueue(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	queueName := vars["name"]

	var req struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Status != "completed" && req.Status != "failed" {
		http.Error(w, "Can only clear completed or failed tasks", http.StatusBadRequest)
		return
	}

	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Queue not found: %s", queueName), http.StatusNotFound)
		return
	}

	count, err := ms.clearTasksByStatus(queue, req.Status)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to clear tasks: %v", err), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	ms.hub.BroadcastQueueUpdate(queueName, "cleared", map[string]interface{}{
		"status": req.Status,
		"count":  count,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": fmt.Sprintf("Cleared %d %s tasks", count, req.Status),
		"count":   count,
	})
}

// handleMetrics returns Prometheus-compatible metrics
func (ms *MonitoringServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := ms.manager.GetAllMetrics()

	w.Header().Set("Content-Type", "text/plain")

	for queueName, queueMetrics := range metrics {
		fmt.Fprintf(w, "queue_pending_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.PendingCount)
		fmt.Fprintf(w, "queue_processing_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.ProcessingCount)
		fmt.Fprintf(w, "queue_completed_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.CompletedCount)
		fmt.Fprintf(w, "queue_failed_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.FailedCount)
		fmt.Fprintf(w, "queue_total_processed{queue=\"%s\"} %d\n", queueName, queueMetrics.TotalProcessed)
		fmt.Fprintf(w, "queue_average_latency_seconds{queue=\"%s\"} %.3f\n", queueName, queueMetrics.AverageLatency.Seconds())

		for taskType, taskMetrics := range queueMetrics.TaskTypeMetrics {
			fmt.Fprintf(w, "queue_task_type_processed{queue=\"%s\",type=\"%s\"} %d\n", queueName, taskType, taskMetrics.Processed)
			fmt.Fprintf(w, "queue_task_type_succeeded{queue=\"%s\",type=\"%s\"} %d\n", queueName, taskType, taskMetrics.Succeeded)
			fmt.Fprintf(w, "queue_task_type_failed{queue=\"%s\",type=\"%s\"} %d\n", queueName, taskType, taskMetrics.Failed)
		}
	}
}

// handleStats returns JSON-formatted statistics
func (ms *MonitoringServer) handleStats(w http.ResponseWriter, r *http.Request) {
	metrics := ms.manager.GetAllMetrics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"metrics":   metrics,
		"timestamp": time.Now().Unix(),
	})
}

// handleWebSocket upgrades the connection to WebSocket
func (ms *MonitoringServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")

			// Log the origin for debugging
			log.Printf("WebSocket origin check: '%s'", origin)

			// Allow requests with no origin (common in desktop apps)
			if origin == "" {
				log.Printf("Allowing connection with no origin")
				return true
			}

			// Check against allowed origins
			for _, allowedOrigin := range ms.config.AllowOrigins {
				if origin == allowedOrigin {
					log.Printf("Origin '%s' is explicitly allowed", origin)
					return true
				}
			}

			// For Wails apps, allow any localhost origin
			if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "https://localhost:") {
				log.Printf("Allowing localhost origin: '%s'", origin)
				return true
			}

			// Allow Wails-specific protocols
			if strings.HasPrefix(origin, "wails://") || strings.HasPrefix(origin, "app://") || strings.HasPrefix(origin, "file://") {
				log.Printf("Allowing app protocol origin: '%s'", origin)
				return true
			}

			log.Printf("Origin '%s' not allowed. Available origins: %v", origin, ms.config.AllowOrigins)
			return false
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &WebSocketClient{
		conn: conn,
		send: make(chan []byte, 256),
	}

	ms.hub.RegisterClient(client)

	// Start goroutines for this client
	go client.WritePump(ms.hub)
	go client.ReadPump(ms.hub)
}

// broadcastMetrics periodically broadcasts queue metrics to WebSocket clients
func (ms *MonitoringServer) broadcastMetrics() {
	ticker := time.NewTicker(ms.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ms.ctx.Done():
			return
		case <-ticker.C:
			metrics := ms.manager.GetAllMetrics()
			ms.hub.BroadcastMetrics(metrics)
		}
	}
}