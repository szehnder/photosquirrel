package events

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"
)

// MemoryEventPersistence provides in-memory event storage
type MemoryEventPersistence struct {
	events map[string]Event
	index  *EventIndex
	mutex  sync.RWMutex
	config PersistenceConfig
}

// EventIndex provides fast lookups for events
type EventIndex struct {
	byType      map[EventType][]string
	bySource    map[string][]string
	byTimestamp []TimestampEntry
	mutex       sync.RWMutex
}

// TimestampEntry for time-based indexing
type TimestampEntry struct {
	Timestamp time.Time
	EventID   string
}

// PersistenceConfig configures event persistence
type PersistenceConfig struct {
	MaxEvents       int
	RetentionPeriod time.Duration
	CleanupInterval time.Duration
	EnableIndexing  bool
	CompressEvents  bool
}

// DefaultPersistenceConfig returns default persistence settings
func DefaultPersistenceConfig() PersistenceConfig {
	return PersistenceConfig{
		MaxEvents:       100000,
		RetentionPeriod: 30 * 24 * time.Hour, // 30 days
		CleanupInterval: 1 * time.Hour,
		EnableIndexing:  true,
		CompressEvents:  false,
	}
}

// NewMemoryEventPersistence creates a new in-memory event storage
func NewMemoryEventPersistence() EventPersistence {
	persistence := &MemoryEventPersistence{
		events: make(map[string]Event),
		index: &EventIndex{
			byType:      make(map[EventType][]string),
			bySource:    make(map[string][]string),
			byTimestamp: make([]TimestampEntry, 0),
		},
		config: DefaultPersistenceConfig(),
	}

	// Start cleanup routine
	go persistence.cleanupRoutine()

	return persistence
}

// Store persists an event
func (mep *MemoryEventPersistence) Store(event Event) error {
	mep.mutex.Lock()
	defer mep.mutex.Unlock()

	// Check if we're at capacity
	if len(mep.events) >= mep.config.MaxEvents {
		// Remove oldest events to make room
		if err := mep.evictOldestEvents(1); err != nil {
			return fmt.Errorf("failed to evict old events: %w", err)
		}
	}

	// Store the event
	mep.events[event.ID] = event

	// Update indexes if enabled
	if mep.config.EnableIndexing {
		mep.updateIndexes(event)
	}

	return nil
}

// Retrieve gets an event by ID
func (mep *MemoryEventPersistence) Retrieve(id string) (Event, error) {
	mep.mutex.RLock()
	defer mep.mutex.RUnlock()

	event, exists := mep.events[id]
	if !exists {
		return Event{}, fmt.Errorf("event with ID %s not found", id)
	}

	return event, nil
}

// Query finds events matching the given filter
func (mep *MemoryEventPersistence) Query(filter EventFilter) ([]Event, error) {
	mep.mutex.RLock()
	defer mep.mutex.RUnlock()

	var candidateIDs []string

	// Use indexes to narrow down candidates
	if mep.config.EnableIndexing {
		candidateIDs = mep.getIndexedCandidates(filter)
	} else {
		// Fallback to scanning all events
		candidateIDs = make([]string, 0, len(mep.events))
		for id := range mep.events {
			candidateIDs = append(candidateIDs, id)
		}
	}

	// Filter candidates
	var results []Event
	for _, id := range candidateIDs {
		event, exists := mep.events[id]
		if !exists {
			continue
		}

		if mep.matchesFilter(event, filter) {
			results = append(results, event)
		}

		// Apply limit
		if filter.Limit > 0 && len(results) >= filter.Limit {
			break
		}
	}

	// Sort results by timestamp (newest first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Timestamp.After(results[j].Timestamp)
	})

	// Apply offset
	if filter.Offset > 0 && filter.Offset < len(results) {
		results = results[filter.Offset:]
	}

	return results, nil
}

// Delete removes an event
func (mep *MemoryEventPersistence) Delete(id string) error {
	mep.mutex.Lock()
	defer mep.mutex.Unlock()

	event, exists := mep.events[id]
	if !exists {
		return fmt.Errorf("event with ID %s not found", id)
	}

	delete(mep.events, id)

	// Update indexes
	if mep.config.EnableIndexing {
		mep.removeFromIndexes(event)
	}

	return nil
}

// Cleanup removes events older than the specified time
func (mep *MemoryEventPersistence) Cleanup(olderThan time.Time) error {
	mep.mutex.Lock()
	defer mep.mutex.Unlock()

	var toDelete []string

	for id, event := range mep.events {
		if event.Timestamp.Before(olderThan) {
			toDelete = append(toDelete, id)
		}
	}

	for _, id := range toDelete {
		event := mep.events[id]
		delete(mep.events, id)

		if mep.config.EnableIndexing {
			mep.removeFromIndexes(event)
		}
	}

	return nil
}

// updateIndexes updates all indexes with a new event
func (mep *MemoryEventPersistence) updateIndexes(event Event) {
	mep.index.mutex.Lock()
	defer mep.index.mutex.Unlock()

	// Update type index
	mep.index.byType[event.Type] = append(mep.index.byType[event.Type], event.ID)

	// Update source index
	mep.index.bySource[event.Source] = append(mep.index.bySource[event.Source], event.ID)

	// Update timestamp index (keep sorted)
	entry := TimestampEntry{
		Timestamp: event.Timestamp,
		EventID:   event.ID,
	}

	// Insert in sorted order
	insertIndex := sort.Search(len(mep.index.byTimestamp), func(i int) bool {
		return mep.index.byTimestamp[i].Timestamp.After(event.Timestamp)
	})

	mep.index.byTimestamp = append(mep.index.byTimestamp, TimestampEntry{})
	copy(mep.index.byTimestamp[insertIndex+1:], mep.index.byTimestamp[insertIndex:])
	mep.index.byTimestamp[insertIndex] = entry
}

// removeFromIndexes removes an event from all indexes
func (mep *MemoryEventPersistence) removeFromIndexes(event Event) {
	mep.index.mutex.Lock()
	defer mep.index.mutex.Unlock()

	// Remove from type index
	if ids, exists := mep.index.byType[event.Type]; exists {
		for i, id := range ids {
			if id == event.ID {
				mep.index.byType[event.Type] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}

	// Remove from source index
	if ids, exists := mep.index.bySource[event.Source]; exists {
		for i, id := range ids {
			if id == event.ID {
				mep.index.bySource[event.Source] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}

	// Remove from timestamp index
	for i, entry := range mep.index.byTimestamp {
		if entry.EventID == event.ID {
			mep.index.byTimestamp = append(mep.index.byTimestamp[:i], mep.index.byTimestamp[i+1:]...)
			break
		}
	}
}

// getIndexedCandidates uses indexes to get candidate event IDs
func (mep *MemoryEventPersistence) getIndexedCandidates(filter EventFilter) []string {
	mep.index.mutex.RLock()
	defer mep.index.mutex.RUnlock()

	var candidates []string

	// Use type filter if specified
	if len(filter.Types) > 0 {
		typeSet := make(map[string]bool)
		for _, eventType := range filter.Types {
			if ids, exists := mep.index.byType[eventType]; exists {
				for _, id := range ids {
					if !typeSet[id] {
						candidates = append(candidates, id)
						typeSet[id] = true
					}
				}
			}
		}
	}

	// Use source filter if specified
	if len(filter.Sources) > 0 {
		sourceSet := make(map[string]bool)
		sourceCandidates := make([]string, 0)

		for _, source := range filter.Sources {
			if ids, exists := mep.index.bySource[source]; exists {
				for _, id := range ids {
					if !sourceSet[id] {
						sourceCandidates = append(sourceCandidates, id)
						sourceSet[id] = true
					}
				}
			}
		}

		// Intersect with type candidates if we have them
		if len(candidates) > 0 {
			candidates = mep.intersectStringSlices(candidates, sourceCandidates)
		} else {
			candidates = sourceCandidates
		}
	}

	// Use time range filter if specified
	if filter.StartTime != nil || filter.EndTime != nil {
		timeCandidates := mep.getTimeRangeCandidates(filter.StartTime, filter.EndTime)

		if len(candidates) > 0 {
			candidates = mep.intersectStringSlices(candidates, timeCandidates)
		} else {
			candidates = timeCandidates
		}
	}

	// If no specific filters, return all event IDs
	if len(candidates) == 0 && len(filter.Types) == 0 && len(filter.Sources) == 0 && filter.StartTime == nil && filter.EndTime == nil {
		for id := range mep.events {
			candidates = append(candidates, id)
		}
	}

	return candidates
}

// getTimeRangeCandidates gets event IDs within a time range
func (mep *MemoryEventPersistence) getTimeRangeCandidates(startTime, endTime *time.Time) []string {
	var candidates []string

	for _, entry := range mep.index.byTimestamp {
		if startTime != nil && entry.Timestamp.Before(*startTime) {
			continue
		}
		if endTime != nil && entry.Timestamp.After(*endTime) {
			break // Since timestamp index is sorted
		}

		candidates = append(candidates, entry.EventID)
	}

	return candidates
}

// intersectStringSlices returns the intersection of two string slices
func (mep *MemoryEventPersistence) intersectStringSlices(a, b []string) []string {
	setB := make(map[string]bool)
	for _, item := range b {
		setB[item] = true
	}

	var result []string
	for _, item := range a {
		if setB[item] {
			result = append(result, item)
		}
	}

	return result
}

// matchesFilter checks if an event matches the given filter
func (mep *MemoryEventPersistence) matchesFilter(event Event, filter EventFilter) bool {
	// Check types
	if len(filter.Types) > 0 {
		found := false
		for _, eventType := range filter.Types {
			if event.Type == eventType {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check sources
	if len(filter.Sources) > 0 {
		found := false
		for _, source := range filter.Sources {
			if event.Source == source {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check time range
	if filter.StartTime != nil && event.Timestamp.Before(*filter.StartTime) {
		return false
	}
	if filter.EndTime != nil && event.Timestamp.After(*filter.EndTime) {
		return false
	}

	// Check priority
	if filter.Priority != nil && event.Priority != *filter.Priority {
		return false
	}

	// Check metadata
	for key, value := range filter.Metadata {
		if eventValue, exists := event.Metadata[key]; !exists || eventValue != value {
			return false
		}
	}

	return true
}

// evictOldestEvents removes the oldest events to make room
func (mep *MemoryEventPersistence) evictOldestEvents(count int) error {
	// Sort events by timestamp to find oldest
	type eventEntry struct {
		ID        string
		Timestamp time.Time
	}

	entries := make([]eventEntry, 0, len(mep.events))
	for id, event := range mep.events {
		entries = append(entries, eventEntry{
			ID:        id,
			Timestamp: event.Timestamp,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Timestamp.Before(entries[j].Timestamp)
	})

	// Remove oldest events
	for i := 0; i < count && i < len(entries); i++ {
		event := mep.events[entries[i].ID]
		delete(mep.events, entries[i].ID)

		if mep.config.EnableIndexing {
			mep.removeFromIndexes(event)
		}
	}

	return nil
}

// cleanupRoutine periodically cleans up old events
func (mep *MemoryEventPersistence) cleanupRoutine() {
	ticker := time.NewTicker(mep.config.CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-mep.config.RetentionPeriod)
		if err := mep.Cleanup(cutoff); err != nil {
			// Log error (would integrate with logging system)
			fmt.Printf("Event cleanup error: %v\n", err)
		}
	}
}

// GetStats returns statistics about the event store
func (mep *MemoryEventPersistence) GetStats() PersistenceStats {
	mep.mutex.RLock()
	defer mep.mutex.RUnlock()

	stats := PersistenceStats{
		TotalEvents: len(mep.events),
		EventsByType: make(map[EventType]int),
		EventsBySource: make(map[string]int),
	}

	for _, event := range mep.events {
		stats.EventsByType[event.Type]++
		stats.EventsBySource[event.Source]++

		if stats.OldestEvent.IsZero() || event.Timestamp.Before(stats.OldestEvent) {
			stats.OldestEvent = event.Timestamp
		}
		if event.Timestamp.After(stats.NewestEvent) {
			stats.NewestEvent = event.Timestamp
		}
	}

	return stats
}

// PersistenceStats provides statistics about stored events
type PersistenceStats struct {
	TotalEvents    int                    `json:"total_events"`
	EventsByType   map[EventType]int      `json:"events_by_type"`
	EventsBySource map[string]int         `json:"events_by_source"`
	OldestEvent    time.Time              `json:"oldest_event"`
	NewestEvent    time.Time              `json:"newest_event"`
}

// Export exports events to JSON format
func (mep *MemoryEventPersistence) Export(filter EventFilter) ([]byte, error) {
	events, err := mep.Query(filter)
	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(events, "", "  ")
}

// Import imports events from JSON format
func (mep *MemoryEventPersistence) Import(data []byte) error {
	var events []Event
	if err := json.Unmarshal(data, &events); err != nil {
		return fmt.Errorf("failed to unmarshal events: %w", err)
	}

	for _, event := range events {
		if err := mep.Store(event); err != nil {
			return fmt.Errorf("failed to store imported event %s: %w", event.ID, err)
		}
	}

	return nil
}