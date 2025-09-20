package memory

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// BufferPool manages reusable byte buffers for image processing
type BufferPool struct {
	pools map[int]*sync.Pool
	sizes []int
	stats PoolStats
	mutex sync.RWMutex
}

// PoolStats tracks buffer pool usage statistics
type PoolStats struct {
	Gets         int64
	Puts         int64
	Creates      int64
	MaxSize      int64
	CurrentSize  int64
	LastCleaned  time.Time
}

// NewBufferPool creates a new buffer pool with predefined sizes
func NewBufferPool() *BufferPool {
	// Common buffer sizes for image processing
	sizes := []int{
		1024,       // 1KB - small metadata
		4096,       // 4KB - EXIF data
		16384,      // 16KB - small thumbnails
		65536,      // 64KB - medium images
		262144,     // 256KB - large images
		1048576,    // 1MB - very large images
		4194304,    // 4MB - huge images
	}

	bp := &BufferPool{
		pools: make(map[int]*sync.Pool),
		sizes: sizes,
	}

	// Create pools for each size
	for _, size := range sizes {
		finalSize := size // Capture for closure
		bp.pools[size] = &sync.Pool{
			New: func() interface{} {
				atomic.AddInt64(&bp.stats.Creates, 1)
				return make([]byte, finalSize)
			},
		}
	}

	// Start cleanup goroutine
	go bp.cleanupLoop()

	return bp
}

// Get retrieves a buffer of at least the specified size
func (bp *BufferPool) Get(size int) []byte {
	atomic.AddInt64(&bp.stats.Gets, 1)

	// Find the smallest pool that can accommodate the request
	poolSize := bp.findPoolSize(size)
	if poolSize == 0 {
		// Size too large, allocate directly
		atomic.AddInt64(&bp.stats.Creates, 1)
		return make([]byte, size)
	}

	pool := bp.pools[poolSize]
	buffer := pool.Get().([]byte)

	// Return slice of exact requested size
	return buffer[:size]
}

// Put returns a buffer to the pool
func (bp *BufferPool) Put(buffer []byte) {
	if buffer == nil {
		return
	}

	atomic.AddInt64(&bp.stats.Puts, 1)

	// Find the pool this buffer belongs to
	capacity := cap(buffer)
	poolSize := bp.findPoolSize(capacity)

	if poolSize == 0 || poolSize != capacity {
		// Buffer doesn't match any pool size, discard
		return
	}

	// Reset buffer slice to full capacity and clear contents
	buffer = buffer[:capacity]
	for i := range buffer {
		buffer[i] = 0
	}

	pool := bp.pools[poolSize]
	pool.Put(buffer)
}

// findPoolSize finds the smallest pool size that can accommodate the request
func (bp *BufferPool) findPoolSize(size int) int {
	for _, poolSize := range bp.sizes {
		if poolSize >= size {
			return poolSize
		}
	}
	return 0 // Size too large
}

// GetStats returns current pool statistics
func (bp *BufferPool) GetStats() PoolStats {
	return PoolStats{
		Gets:        atomic.LoadInt64(&bp.stats.Gets),
		Puts:        atomic.LoadInt64(&bp.stats.Puts),
		Creates:     atomic.LoadInt64(&bp.stats.Creates),
		MaxSize:     atomic.LoadInt64(&bp.stats.MaxSize),
		CurrentSize: atomic.LoadInt64(&bp.stats.CurrentSize),
		LastCleaned: bp.stats.LastCleaned,
	}
}

// cleanupLoop periodically cleans up unused buffers
func (bp *BufferPool) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		bp.cleanup()
	}
}

// cleanup forces garbage collection and clears unused buffers
func (bp *BufferPool) cleanup() {
	bp.mutex.Lock()
	defer bp.mutex.Unlock()

	// Force GC to clean up unreferenced buffers
	runtime.GC()

	bp.stats.LastCleaned = time.Now()
}

// ImageMemoryManager optimizes memory usage for image processing
type ImageMemoryManager struct {
	bufferPool     *BufferPool
	maxMemoryUsage int64
	currentUsage   int64
	mutex          sync.RWMutex
}

// NewImageMemoryManager creates a new image memory manager
func NewImageMemoryManager(maxMemoryMB int) *ImageMemoryManager {
	return &ImageMemoryManager{
		bufferPool:     NewBufferPool(),
		maxMemoryUsage: int64(maxMemoryMB * 1024 * 1024),
	}
}

// AllocateForImage allocates memory for image processing
func (imm *ImageMemoryManager) AllocateForImage(sizeBytes int64) ([]byte, error) {
	imm.mutex.Lock()
	defer imm.mutex.Unlock()

	// Check if allocation would exceed memory limit
	if imm.currentUsage+sizeBytes > imm.maxMemoryUsage {
		// Try to free some memory
		runtime.GC()

		// If still over limit, return error
		if imm.currentUsage+sizeBytes > imm.maxMemoryUsage {
			return nil, &MemoryError{
				Requested: sizeBytes,
				Available: imm.maxMemoryUsage - imm.currentUsage,
				Message:   "insufficient memory for image processing",
			}
		}
	}

	buffer := imm.bufferPool.Get(int(sizeBytes))
	imm.currentUsage += sizeBytes

	return buffer, nil
}

// ReleaseForImage releases memory allocated for image processing
func (imm *ImageMemoryManager) ReleaseForImage(buffer []byte, sizeBytes int64) {
	imm.mutex.Lock()
	defer imm.mutex.Unlock()

	imm.bufferPool.Put(buffer)
	imm.currentUsage -= sizeBytes

	if imm.currentUsage < 0 {
		imm.currentUsage = 0
	}
}

// GetMemoryUsage returns current memory usage statistics
func (imm *ImageMemoryManager) GetMemoryUsage() MemoryUsage {
	imm.mutex.RLock()
	defer imm.mutex.RUnlock()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return MemoryUsage{
		AllocatedBytes:  imm.currentUsage,
		MaxBytes:        imm.maxMemoryUsage,
		UtilizationPct:  float64(imm.currentUsage) / float64(imm.maxMemoryUsage) * 100,
		SystemAllocated: int64(m.Alloc),
		SystemTotal:     int64(m.Sys),
		GCPauses:        int64(m.NumGC),
	}
}

// MemoryUsage represents current memory usage
type MemoryUsage struct {
	AllocatedBytes  int64
	MaxBytes        int64
	UtilizationPct  float64
	SystemAllocated int64
	SystemTotal     int64
	GCPauses        int64
}

// MemoryError represents memory allocation errors
type MemoryError struct {
	Requested int64
	Available int64
	Message   string
}

func (e *MemoryError) Error() string {
	return e.Message
}

// StreamingReader provides memory-efficient image reading
type StreamingReader struct {
	bufferSize int
	pool       *BufferPool
}

// NewStreamingReader creates a new streaming reader
func NewStreamingReader(bufferSize int) *StreamingReader {
	return &StreamingReader{
		bufferSize: bufferSize,
		pool:       NewBufferPool(),
	}
}

// ReadInChunks reads data in chunks to minimize memory usage
func (sr *StreamingReader) ReadInChunks(data []byte, chunkProcessor func([]byte) error) error {
	for i := 0; i < len(data); i += sr.bufferSize {
		end := i + sr.bufferSize
		if end > len(data) {
			end = len(data)
		}

		chunk := data[i:end]
		if err := chunkProcessor(chunk); err != nil {
			return err
		}
	}
	return nil
}

// ThumbnailCache provides an LRU cache for thumbnails with memory management
type ThumbnailCache struct {
	cache    map[string]*CacheEntry
	lruList  *LRUList
	maxSize  int64
	maxItems int
	current  int64
	mutex    sync.RWMutex
}

// CacheEntry represents a cached thumbnail
type CacheEntry struct {
	key       string
	data      []byte
	size      int64
	timestamp time.Time
	prev      *CacheEntry
	next      *CacheEntry
}

// LRUList manages the LRU ordering
type LRUList struct {
	head *CacheEntry
	tail *CacheEntry
}

// NewThumbnailCache creates a new thumbnail cache
func NewThumbnailCache(maxSizeMB int, maxItems int) *ThumbnailCache {
	cache := &ThumbnailCache{
		cache:    make(map[string]*CacheEntry),
		lruList:  &LRUList{},
		maxSize:  int64(maxSizeMB * 1024 * 1024),
		maxItems: maxItems,
	}

	// Initialize empty LRU list
	cache.lruList.head = &CacheEntry{}
	cache.lruList.tail = &CacheEntry{}
	cache.lruList.head.next = cache.lruList.tail
	cache.lruList.tail.prev = cache.lruList.head

	return cache
}

// Get retrieves a thumbnail from cache
func (tc *ThumbnailCache) Get(key string) ([]byte, bool) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	entry, exists := tc.cache[key]
	if !exists {
		return nil, false
	}

	// Move to front of LRU list
	tc.moveToFront(entry)
	entry.timestamp = time.Now()

	// Return copy of data to prevent external modification
	data := make([]byte, len(entry.data))
	copy(data, entry.data)
	return data, true
}

// Put stores a thumbnail in cache
func (tc *ThumbnailCache) Put(key string, data []byte) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	// Check if entry already exists
	if existing, exists := tc.cache[key]; exists {
		// Update existing entry
		tc.current -= existing.size
		existing.data = make([]byte, len(data))
		copy(existing.data, data)
		existing.size = int64(len(data))
		existing.timestamp = time.Now()
		tc.current += existing.size
		tc.moveToFront(existing)
		return
	}

	// Create new entry
	entry := &CacheEntry{
		key:       key,
		data:      make([]byte, len(data)),
		size:      int64(len(data)),
		timestamp: time.Now(),
	}
	copy(entry.data, data)

	// Add to cache and LRU list
	tc.cache[key] = entry
	tc.addToFront(entry)
	tc.current += entry.size

	// Evict if necessary
	tc.evictIfNecessary()
}

// evictIfNecessary removes old entries to stay within limits
func (tc *ThumbnailCache) evictIfNecessary() {
	for (tc.current > tc.maxSize || len(tc.cache) > tc.maxItems) && tc.lruList.tail.prev != tc.lruList.head {
		// Remove least recently used entry
		entry := tc.lruList.tail.prev
		tc.removeEntry(entry)
	}
}

// moveToFront moves an entry to the front of LRU list
func (tc *ThumbnailCache) moveToFront(entry *CacheEntry) {
	tc.removeFromList(entry)
	tc.addToFront(entry)
}

// addToFront adds an entry to the front of LRU list
func (tc *ThumbnailCache) addToFront(entry *CacheEntry) {
	entry.prev = tc.lruList.head
	entry.next = tc.lruList.head.next
	tc.lruList.head.next.prev = entry
	tc.lruList.head.next = entry
}

// removeFromList removes an entry from LRU list
func (tc *ThumbnailCache) removeFromList(entry *CacheEntry) {
	entry.prev.next = entry.next
	entry.next.prev = entry.prev
}

// removeEntry completely removes an entry from cache
func (tc *ThumbnailCache) removeEntry(entry *CacheEntry) {
	delete(tc.cache, entry.key)
	tc.removeFromList(entry)
	tc.current -= entry.size
}

// GetStats returns cache statistics
func (tc *ThumbnailCache) GetStats() CacheStats {
	tc.mutex.RLock()
	defer tc.mutex.RUnlock()

	return CacheStats{
		Size:           tc.current,
		MaxSize:        tc.maxSize,
		Items:          len(tc.cache),
		MaxItems:       tc.maxItems,
		UtilizationPct: float64(tc.current) / float64(tc.maxSize) * 100,
	}
}

// CacheStats represents cache usage statistics
type CacheStats struct {
	Size           int64
	MaxSize        int64
	Items          int
	MaxItems       int
	UtilizationPct float64
}