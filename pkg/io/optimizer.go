package io

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// IOOptimizer provides optimized I/O operations for image processing
type IOOptimizer struct {
	config       IOConfig
	stats        IOStats
	fileCache    *FileCache
	bandwidthLimiter *BandwidthLimiter
}

// IOConfig holds I/O optimization configuration
type IOConfig struct {
	// Buffer sizes
	ReadBufferSize    int
	WriteBufferSize   int
	CopyBufferSize    int

	// Concurrency limits
	MaxConcurrentReads  int
	MaxConcurrentWrites int

	// Performance settings
	UseDirectIO       bool
	UseMmap          bool
	PreallocateFiles bool
	SyncWrites       bool

	// Cache settings
	EnableFileCache  bool
	FileCacheSize    int64
	FileCacheTTL     time.Duration

	// Bandwidth limiting
	MaxBandwidthMBps int
}

// DefaultIOConfig returns optimized default settings
func DefaultIOConfig() IOConfig {
	return IOConfig{
		ReadBufferSize:     64 * 1024,    // 64KB
		WriteBufferSize:    64 * 1024,    // 64KB
		CopyBufferSize:     1024 * 1024,  // 1MB
		MaxConcurrentReads: 10,
		MaxConcurrentWrites: 5,
		UseDirectIO:        false, // Enable for large files
		UseMmap:           true,   // Good for read-heavy workloads
		PreallocateFiles:  true,
		SyncWrites:        false,
		EnableFileCache:   true,
		FileCacheSize:     100 * 1024 * 1024, // 100MB
		FileCacheTTL:      10 * time.Minute,
		MaxBandwidthMBps:  0, // Unlimited by default
	}
}

// IOStats tracks I/O operation statistics
type IOStats struct {
	ReadOperations     int64
	WriteOperations    int64
	ReadBytes          int64
	WrittenBytes       int64
	ReadLatency        time.Duration
	WriteLatency       time.Duration
	CacheHits          int64
	CacheMisses        int64
	BandwidthThrottled int64
	LastUpdated        time.Time
}

// NewIOOptimizer creates a new I/O optimizer
func NewIOOptimizer(config IOConfig) *IOOptimizer {
	optimizer := &IOOptimizer{
		config: config,
	}

	if config.EnableFileCache {
		optimizer.fileCache = NewFileCache(config.FileCacheSize, config.FileCacheTTL)
	}

	if config.MaxBandwidthMBps > 0 {
		optimizer.bandwidthLimiter = NewBandwidthLimiter(config.MaxBandwidthMBps)
	}

	return optimizer
}

// OptimizedRead performs an optimized file read operation
func (io *IOOptimizer) OptimizedRead(filename string) ([]byte, error) {
	start := time.Now()
	defer func() {
		atomic.AddInt64(&io.stats.ReadOperations, 1)
		io.stats.ReadLatency = time.Since(start)
		io.stats.LastUpdated = time.Now()
	}()

	// Check cache first
	if io.fileCache != nil {
		if data, found := io.fileCache.Get(filename); found {
			atomic.AddInt64(&io.stats.CacheHits, 1)
			atomic.AddInt64(&io.stats.ReadBytes, int64(len(data)))
			return data, nil
		}
		atomic.AddInt64(&io.stats.CacheMisses, 1)
	}

	// Read file with optimizations
	var data []byte
	var err error

	if io.config.UseMmap {
		data, err = io.mmapRead(filename)
	} else {
		data, err = io.bufferedRead(filename)
	}

	if err != nil {
		return nil, err
	}

	// Apply bandwidth limiting
	if io.bandwidthLimiter != nil {
		io.bandwidthLimiter.Wait(len(data))
	}

	// Cache the result
	if io.fileCache != nil {
		io.fileCache.Put(filename, data)
	}

	atomic.AddInt64(&io.stats.ReadBytes, int64(len(data)))
	return data, nil
}

// OptimizedWrite performs an optimized file write operation
func (io *IOOptimizer) OptimizedWrite(filename string, data []byte) error {
	start := time.Now()
	defer func() {
		atomic.AddInt64(&io.stats.WriteOperations, 1)
		io.stats.WriteLatency = time.Since(start)
		io.stats.LastUpdated = time.Now()
	}()

	// Apply bandwidth limiting
	if io.bandwidthLimiter != nil {
		io.bandwidthLimiter.Wait(len(data))
	}

	var err error
	if io.config.UseDirectIO {
		err = io.directWrite(filename, data)
	} else {
		err = io.bufferedWrite(filename, data)
	}

	if err == nil {
		atomic.AddInt64(&io.stats.WrittenBytes, int64(len(data)))

		// Invalidate cache entry
		if io.fileCache != nil {
			io.fileCache.Invalidate(filename)
		}
	}

	return err
}

// mmapRead uses memory mapping for efficient file reading
func (io *IOOptimizer) mmapRead(filename string) ([]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}

	size := int(fileInfo.Size())
	if size == 0 {
		return []byte{}, nil
	}

	// Memory map the file
	data, err := syscall.Mmap(int(file.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("mmap failed: %w", err)
	}

	// Copy data to avoid keeping mmap active
	result := make([]byte, size)
	copy(result, data)

	// Unmap the memory
	err = syscall.Munmap(data)
	if err != nil {
		return result, fmt.Errorf("munmap failed: %w", err)
	}

	return result, nil
}

// bufferedRead uses buffered I/O for file reading
func (io *IOOptimizer) bufferedRead(filename string) ([]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}

	size := int(fileInfo.Size())
	data := make([]byte, size)

	_, err = io.ReadAtLeast(file, data, size)
	return data, err
}

// directWrite uses direct I/O for writing (bypasses OS cache)
func (io *IOOptimizer) directWrite(filename string, data []byte) error {
	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Open with O_DIRECT flag
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_DIRECT, 0644)
	if err != nil {
		// Fall back to buffered write if direct I/O not supported
		return io.bufferedWrite(filename, data)
	}
	defer file.Close()

	// Preallocate file space
	if io.config.PreallocateFiles {
		if err := file.Truncate(int64(len(data))); err != nil {
			return err
		}
	}

	// Write data in chunks aligned to page boundaries
	pageSize := os.Getpagesize()
	for offset := 0; offset < len(data); {
		chunkSize := min(pageSize, len(data)-offset)
		chunk := data[offset : offset+chunkSize]

		// Ensure chunk is page-aligned for direct I/O
		if len(chunk)%pageSize != 0 {
			aligned := make([]byte, ((len(chunk)/pageSize)+1)*pageSize)
			copy(aligned, chunk)
			chunk = aligned
		}

		_, err := file.Write(chunk)
		if err != nil {
			return err
		}

		offset += chunkSize
	}

	// Sync to disk if required
	if io.config.SyncWrites {
		return file.Sync()
	}

	return nil
}

// bufferedWrite uses standard buffered I/O for writing
func (io *IOOptimizer) bufferedWrite(filename string, data []byte) error {
	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Preallocate file space
	if io.config.PreallocateFiles {
		if err := file.Truncate(int64(len(data))); err != nil {
			return err
		}
	}

	_, err = file.Write(data)
	if err != nil {
		return err
	}

	// Sync to disk if required
	if io.config.SyncWrites {
		return file.Sync()
	}

	return nil
}

// GetStats returns current I/O statistics
func (io *IOOptimizer) GetStats() IOStats {
	return IOStats{
		ReadOperations:     atomic.LoadInt64(&io.stats.ReadOperations),
		WriteOperations:    atomic.LoadInt64(&io.stats.WriteOperations),
		ReadBytes:          atomic.LoadInt64(&io.stats.ReadBytes),
		WrittenBytes:       atomic.LoadInt64(&io.stats.WrittenBytes),
		ReadLatency:        io.stats.ReadLatency,
		WriteLatency:       io.stats.WriteLatency,
		CacheHits:          atomic.LoadInt64(&io.stats.CacheHits),
		CacheMisses:        atomic.LoadInt64(&io.stats.CacheMisses),
		BandwidthThrottled: atomic.LoadInt64(&io.stats.BandwidthThrottled),
		LastUpdated:        io.stats.LastUpdated,
	}
}

// FileCache provides in-memory caching of file contents
type FileCache struct {
	cache    map[string]*CacheEntry
	maxSize  int64
	ttl      time.Duration
	current  int64
	mutex    sync.RWMutex
}

// CacheEntry represents a cached file
type CacheEntry struct {
	data      []byte
	timestamp time.Time
	size      int64
}

// NewFileCache creates a new file cache
func NewFileCache(maxSize int64, ttl time.Duration) *FileCache {
	cache := &FileCache{
		cache:   make(map[string]*CacheEntry),
		maxSize: maxSize,
		ttl:     ttl,
	}

	// Start cleanup goroutine
	go cache.cleanupLoop()

	return cache
}

// Get retrieves a file from cache
func (fc *FileCache) Get(filename string) ([]byte, bool) {
	fc.mutex.RLock()
	defer fc.mutex.RUnlock()

	entry, exists := fc.cache[filename]
	if !exists {
		return nil, false
	}

	// Check if entry has expired
	if time.Since(entry.timestamp) > fc.ttl {
		return nil, false
	}

	// Return copy to prevent external modification
	data := make([]byte, len(entry.data))
	copy(data, entry.data)
	return data, true
}

// Put stores a file in cache
func (fc *FileCache) Put(filename string, data []byte) {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()

	size := int64(len(data))

	// Check if we need to evict entries
	for fc.current+size > fc.maxSize && len(fc.cache) > 0 {
		fc.evictOldest()
	}

	// Store entry
	entry := &CacheEntry{
		data:      make([]byte, len(data)),
		timestamp: time.Now(),
		size:      size,
	}
	copy(entry.data, data)

	// Remove existing entry if it exists
	if existing, exists := fc.cache[filename]; exists {
		fc.current -= existing.size
	}

	fc.cache[filename] = entry
	fc.current += size
}

// Invalidate removes a file from cache
func (fc *FileCache) Invalidate(filename string) {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()

	if entry, exists := fc.cache[filename]; exists {
		delete(fc.cache, filename)
		fc.current -= entry.size
	}
}

// evictOldest removes the oldest entry from cache
func (fc *FileCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range fc.cache {
		if oldestKey == "" || entry.timestamp.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.timestamp
		}
	}

	if oldestKey != "" {
		entry := fc.cache[oldestKey]
		delete(fc.cache, oldestKey)
		fc.current -= entry.size
	}
}

// cleanupLoop periodically removes expired entries
func (fc *FileCache) cleanupLoop() {
	ticker := time.NewTicker(fc.ttl / 2)
	defer ticker.Stop()

	for range ticker.C {
		fc.cleanup()
	}
}

// cleanup removes expired entries
func (fc *FileCache) cleanup() {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()

	now := time.Now()
	for key, entry := range fc.cache {
		if now.Sub(entry.timestamp) > fc.ttl {
			delete(fc.cache, key)
			fc.current -= entry.size
		}
	}
}

// BandwidthLimiter controls I/O bandwidth usage
type BandwidthLimiter struct {
	bytesPerSecond int64
	lastCheck      time.Time
	bytesThisSecond int64
	mutex          sync.Mutex
}

// NewBandwidthLimiter creates a new bandwidth limiter
func NewBandwidthLimiter(mbps int) *BandwidthLimiter {
	return &BandwidthLimiter{
		bytesPerSecond: int64(mbps * 1024 * 1024),
		lastCheck:      time.Now(),
	}
}

// Wait blocks until the specified number of bytes can be transferred
func (bl *BandwidthLimiter) Wait(bytes int) {
	bl.mutex.Lock()
	defer bl.mutex.Unlock()

	now := time.Now()
	elapsed := now.Sub(bl.lastCheck)

	// Reset counter if a second has passed
	if elapsed >= time.Second {
		bl.bytesThisSecond = 0
		bl.lastCheck = now
	}

	bl.bytesThisSecond += int64(bytes)

	// Check if we need to throttle
	if bl.bytesThisSecond > bl.bytesPerSecond {
		// Calculate how long to wait
		timeToWait := time.Second - elapsed
		if timeToWait > 0 {
			time.Sleep(timeToWait)
		}
		bl.bytesThisSecond = 0
		bl.lastCheck = time.Now()
	}
}

// SequentialReader optimizes sequential file reading
type SequentialReader struct {
	file       *os.File
	buffer     []byte
	bufferSize int
	position   int64
}

// NewSequentialReader creates a new sequential reader
func NewSequentialReader(filename string, bufferSize int) (*SequentialReader, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	return &SequentialReader{
		file:       file,
		buffer:     make([]byte, bufferSize),
		bufferSize: bufferSize,
	}, nil
}

// ReadChunk reads the next chunk of data
func (sr *SequentialReader) ReadChunk() ([]byte, error) {
	n, err := sr.file.Read(sr.buffer)
	if err != nil {
		return nil, err
	}

	sr.position += int64(n)
	return sr.buffer[:n], nil
}

// Close closes the reader
func (sr *SequentialReader) Close() error {
	return sr.file.Close()
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}