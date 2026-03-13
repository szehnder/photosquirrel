//go:build linux || darwin

package storage

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

type unixMonitor struct {
	pollInterval time.Duration
	events       chan Event
	knownDevices map[string]*Device
	stopCh       chan struct{}
	running      bool
}

// NewMonitor creates a platform-specific storage monitor
func NewMonitor(pollInterval time.Duration) Monitor {
	return &unixMonitor{
		pollInterval: pollInterval,
		events:       make(chan Event, 10),
		knownDevices: make(map[string]*Device),
		stopCh:       make(chan struct{}),
	}
}

func (m *unixMonitor) Start(ctx context.Context) error {
	if m.running {
		return fmt.Errorf("monitor already running")
	}

	m.running = true

	// Initial scan
	devices, err := m.scanDevices()
	if err != nil {
		log.Printf("Initial device scan error: %v", err)
	}

	for _, dev := range devices {
		m.knownDevices[dev.ID] = dev
	}

	// Start polling loop
	go m.pollLoop(ctx)

	return nil
}

func (m *unixMonitor) Stop() error {
	if !m.running {
		return nil
	}

	close(m.stopCh)
	m.running = false
	close(m.events)

	return nil
}

func (m *unixMonitor) Events() <-chan Event {
	return m.events
}

func (m *unixMonitor) ListDevices() ([]*Device, error) {
	return m.scanDevices()
}

func (m *unixMonitor) IsDevicePresent(deviceID string) bool {
	_, exists := m.knownDevices[deviceID]
	if !exists {
		return false
	}

	// Verify path still exists
	_, err := os.Stat(deviceID)
	return err == nil
}

func (m *unixMonitor) pollLoop(ctx context.Context) {
	ticker := time.NewTicker(m.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.checkForChanges()
		}
	}
}

func (m *unixMonitor) checkForChanges() {
	currentDevices, err := m.scanDevices()
	if err != nil {
		log.Printf("Device scan error: %v", err)
		return
	}

	// Build map for quick lookup
	current := make(map[string]*Device)
	for _, dev := range currentDevices {
		current[dev.ID] = dev
	}

	// Check for new devices (insertions)
	for id, dev := range current {
		if _, exists := m.knownDevices[id]; !exists {
			// New device detected
			m.events <- Event{
				Type:   EventTypeInserted,
				Device: dev,
			}
			m.knownDevices[id] = dev
		}
	}

	// Check for removed devices
	for id, dev := range m.knownDevices {
		if _, exists := current[id]; !exists {
			// Device removed
			m.events <- Event{
				Type:   EventTypeRemoved,
				Device: dev,
			}
			delete(m.knownDevices, id)
		}
	}
}

func (m *unixMonitor) scanDevices() ([]*Device, error) {
	var devices []*Device

	// Platform-specific mount points
	var searchPaths []string
	if runtime.GOOS == "darwin" {
		searchPaths = []string{"/Volumes"}
	} else {
		searchPaths = []string{"/media", "/mnt", "/run/media"}
	}

	for _, searchPath := range searchPaths {
		entries, err := os.ReadDir(searchPath)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// Skip system directories
			name := entry.Name()
			if name == "." || name == ".." || name == "Macintosh HD" {
				continue
			}

			path := filepath.Join(searchPath, name)

			// Get device info
			dev, err := m.createDevice(path, name)
			if err != nil {
				continue
			}

			devices = append(devices, dev)
		}
	}

	return devices, nil
}

func (m *unixMonitor) createDevice(path, name string) (*Device, error) {
	// Get filesystem stats
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return nil, err
	}

	totalSize := uint64(stat.Blocks) * uint64(stat.Bsize)
	freeSize := uint64(stat.Bavail) * uint64(stat.Bsize)

	// Quick check for images
	hasImages, count, capped := quickImageScan(path)

	return &Device{
		ID:               path,
		Name:             name,
		Path:             path,
		Type:             guessDeviceType(path, name),
		TotalSize:        totalSize,
		FreeSize:         freeSize,
		HasImages:        hasImages,
		ImageCount:       count,
		IsCameraCard:     isCameraCard(path, name),
		ImageCountCapped: capped,
	}, nil
}
