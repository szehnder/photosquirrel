package clustering

import (
	"encoding/json"
	"log"
	"sync"
	"time"
)

// ProgressTracker tracks and broadcasts clustering progress
type ProgressTracker struct {
	mu                    sync.RWMutex
	scanPassID            uint
	totalImages           int
	processedImages       int
	clustersFound         int
	highConfidenceMatches int
	status                ProcessingStatus
	startTime             time.Time
	estimatedCompletion   time.Time
	lastUpdate            time.Time
	listeners             []ProgressListener
}

// ProcessingStatus represents the current processing stage
type ProcessingStatus string

const (
	StatusScanning   ProcessingStatus = "scanning"
	StatusClustering ProcessingStatus = "clustering"
	StatusRefining   ProcessingStatus = "refining"
	StatusComplete   ProcessingStatus = "complete"
	StatusError      ProcessingStatus = "error"
)

// ProgressUpdate represents a progress update event
type ProgressUpdate struct {
	ScanPassID            uint             `json:"scan_pass_id"`
	TotalImages           int              `json:"total_images"`
	ProcessedImages       int              `json:"processed_images"`
	ClustersFound         int              `json:"clusters_found"`
	HighConfidenceMatches int              `json:"high_confidence_matches"`
	Status                ProcessingStatus `json:"status"`
	PercentComplete       float64          `json:"percent_complete"`
	EstimatedTimeRemaining int             `json:"estimated_time_remaining_seconds"`
	ProcessingRate        float64          `json:"processing_rate_per_second"`
	LastUpdate            time.Time        `json:"last_update"`
	Message               string           `json:"message,omitempty"`
	RecentClusters        []ClusterSummary `json:"recent_clusters,omitempty"`
}

// ClusterSummary represents a summary of a discovered cluster
type ClusterSummary struct {
	ID             uint    `json:"id"`
	Size           int     `json:"size"`
	Confidence     float64 `json:"confidence"`
	RepresentativeID uint  `json:"representative_id"`
	RepresentativePath string `json:"representative_path"`
}

// ProgressListener is a callback for progress updates
type ProgressListener func(update ProgressUpdate)

// NewProgressTracker creates a new progress tracker
func NewProgressTracker(scanPassID uint, totalImages int) *ProgressTracker {
	return &ProgressTracker{
		scanPassID:      scanPassID,
		totalImages:     totalImages,
		status:          StatusScanning,
		startTime:       time.Now(),
		lastUpdate:      time.Now(),
		listeners:       make([]ProgressListener, 0),
	}
}

// AddListener adds a progress listener
func (pt *ProgressTracker) AddListener(listener ProgressListener) {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	pt.listeners = append(pt.listeners, listener)
}

// UpdateProgress updates processing progress
func (pt *ProgressTracker) UpdateProgress(processed int, message string) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	pt.processedImages = processed
	pt.lastUpdate = time.Now()

	// Calculate processing rate and estimated completion
	elapsed := time.Since(pt.startTime)
	if elapsed.Seconds() > 0 && processed > 0 {
		rate := float64(processed) / elapsed.Seconds()
		remaining := pt.totalImages - processed
		if rate > 0 {
			estimatedSeconds := float64(remaining) / rate
			pt.estimatedCompletion = time.Now().Add(time.Duration(estimatedSeconds) * time.Second)
		}
	}

	pt.broadcastUpdate(message, nil)
}

// UpdateClusters updates cluster discovery progress
func (pt *ProgressTracker) UpdateClusters(clustersFound, highConfidenceMatches int, recentClusters []ClusterSummary) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	pt.clustersFound = clustersFound
	pt.highConfidenceMatches = highConfidenceMatches
	pt.lastUpdate = time.Now()

	pt.broadcastUpdate("", recentClusters)
}

// SetStatus updates the processing status
func (pt *ProgressTracker) SetStatus(status ProcessingStatus, message string) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	pt.status = status
	pt.lastUpdate = time.Now()

	if status == StatusComplete {
		pt.estimatedCompletion = time.Now()
	}

	pt.broadcastUpdate(message, nil)
}

// GetCurrentProgress returns current progress snapshot
func (pt *ProgressTracker) GetCurrentProgress() ProgressUpdate {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	percentComplete := 0.0
	if pt.totalImages > 0 {
		percentComplete = float64(pt.processedImages) / float64(pt.totalImages) * 100
	}

	estimatedRemaining := 0
	if !pt.estimatedCompletion.IsZero() && time.Now().Before(pt.estimatedCompletion) {
		estimatedRemaining = int(time.Until(pt.estimatedCompletion).Seconds())
	}

	processingRate := 0.0
	elapsed := time.Since(pt.startTime)
	if elapsed.Seconds() > 0 && pt.processedImages > 0 {
		processingRate = float64(pt.processedImages) / elapsed.Seconds()
	}

	return ProgressUpdate{
		ScanPassID:             pt.scanPassID,
		TotalImages:            pt.totalImages,
		ProcessedImages:        pt.processedImages,
		ClustersFound:          pt.clustersFound,
		HighConfidenceMatches:  pt.highConfidenceMatches,
		Status:                 pt.status,
		PercentComplete:        percentComplete,
		EstimatedTimeRemaining: estimatedRemaining,
		ProcessingRate:         processingRate,
		LastUpdate:             pt.lastUpdate,
	}
}

// broadcastUpdate sends progress update to all listeners
func (pt *ProgressTracker) broadcastUpdate(message string, recentClusters []ClusterSummary) {
	update := pt.getCurrentProgressUnsafe()
	update.Message = message
	update.RecentClusters = recentClusters

	for _, listener := range pt.listeners {
		go func(l ProgressListener, u ProgressUpdate) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Progress listener panicked: %v", r)
				}
			}()
			l(u)
		}(listener, update)
	}
}

// getCurrentProgressUnsafe returns progress without locking (for internal use)
func (pt *ProgressTracker) getCurrentProgressUnsafe() ProgressUpdate {
	percentComplete := 0.0
	if pt.totalImages > 0 {
		percentComplete = float64(pt.processedImages) / float64(pt.totalImages) * 100
	}

	estimatedRemaining := 0
	if !pt.estimatedCompletion.IsZero() && time.Now().Before(pt.estimatedCompletion) {
		estimatedRemaining = int(time.Until(pt.estimatedCompletion).Seconds())
	}

	processingRate := 0.0
	elapsed := time.Since(pt.startTime)
	if elapsed.Seconds() > 0 && pt.processedImages > 0 {
		processingRate = float64(pt.processedImages) / elapsed.Seconds()
	}

	return ProgressUpdate{
		ScanPassID:             pt.scanPassID,
		TotalImages:            pt.totalImages,
		ProcessedImages:        pt.processedImages,
		ClustersFound:          pt.clustersFound,
		HighConfidenceMatches:  pt.highConfidenceMatches,
		Status:                 pt.status,
		PercentComplete:        percentComplete,
		EstimatedTimeRemaining: estimatedRemaining,
		ProcessingRate:         processingRate,
		LastUpdate:             pt.lastUpdate,
	}
}

// ProgressStreamer manages multiple progress trackers and provides streaming interface
type ProgressStreamer struct {
	mu       sync.RWMutex
	trackers map[uint]*ProgressTracker // scanPassID -> tracker
}

// NewProgressStreamer creates a new progress streamer
func NewProgressStreamer() *ProgressStreamer {
	return &ProgressStreamer{
		trackers: make(map[uint]*ProgressTracker),
	}
}

// CreateTracker creates a new progress tracker for a scan pass
func (ps *ProgressStreamer) CreateTracker(scanPassID uint, totalImages int) *ProgressTracker {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	tracker := NewProgressTracker(scanPassID, totalImages)
	ps.trackers[scanPassID] = tracker
	return tracker
}

// GetTracker retrieves a progress tracker by scan pass ID
func (ps *ProgressStreamer) GetTracker(scanPassID uint) (*ProgressTracker, bool) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	tracker, exists := ps.trackers[scanPassID]
	return tracker, exists
}

// GetAllProgress returns progress for all active trackers
func (ps *ProgressStreamer) GetAllProgress() []ProgressUpdate {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	updates := make([]ProgressUpdate, 0, len(ps.trackers))
	for _, tracker := range ps.trackers {
		updates = append(updates, tracker.GetCurrentProgress())
	}
	return updates
}

// RemoveTracker removes a completed tracker
func (ps *ProgressStreamer) RemoveTracker(scanPassID uint) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	delete(ps.trackers, scanPassID)
}

// JSONProgressLogger logs progress updates as JSON
type JSONProgressLogger struct {
	logPrefix string
}

// NewJSONProgressLogger creates a new JSON progress logger
func NewJSONProgressLogger(prefix string) *JSONProgressLogger {
	return &JSONProgressLogger{
		logPrefix: prefix,
	}
}

// LogProgress logs a progress update as JSON
func (jpl *JSONProgressLogger) LogProgress(update ProgressUpdate) {
	jsonData, err := json.Marshal(update)
	if err != nil {
		log.Printf("%s: Error marshaling progress update: %v", jpl.logPrefix, err)
		return
	}
	log.Printf("%s: %s", jpl.logPrefix, string(jsonData))
}

// WebSocketProgressNotifier sends progress updates via WebSocket
type WebSocketProgressNotifier struct {
	connections []WebSocketConnection
	mu          sync.RWMutex
}

// WebSocketConnection represents a WebSocket connection for progress updates
type WebSocketConnection interface {
	WriteJSON(interface{}) error
	Close() error
}

// NewWebSocketProgressNotifier creates a new WebSocket progress notifier
func NewWebSocketProgressNotifier() *WebSocketProgressNotifier {
	return &WebSocketProgressNotifier{
		connections: make([]WebSocketConnection, 0),
	}
}

// AddConnection adds a WebSocket connection for progress updates
func (wspn *WebSocketProgressNotifier) AddConnection(conn WebSocketConnection) {
	wspn.mu.Lock()
	defer wspn.mu.Unlock()
	wspn.connections = append(wspn.connections, conn)
}

// RemoveConnection removes a WebSocket connection
func (wspn *WebSocketProgressNotifier) RemoveConnection(conn WebSocketConnection) {
	wspn.mu.Lock()
	defer wspn.mu.Unlock()

	for i, c := range wspn.connections {
		if c == conn {
			wspn.connections = append(wspn.connections[:i], wspn.connections[i+1:]...)
			break
		}
	}
}

// NotifyProgress sends progress update to all connected WebSocket clients
func (wspn *WebSocketProgressNotifier) NotifyProgress(update ProgressUpdate) {
	wspn.mu.RLock()
	defer wspn.mu.RUnlock()

	for i := len(wspn.connections) - 1; i >= 0; i-- {
		conn := wspn.connections[i]
		if err := conn.WriteJSON(update); err != nil {
			log.Printf("Error sending progress update via WebSocket: %v", err)
			// Remove failed connection
			wspn.connections = append(wspn.connections[:i], wspn.connections[i+1:]...)
			conn.Close()
		}
	}
}