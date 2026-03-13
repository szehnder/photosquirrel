//go:build windows

package storage

import (
	"context"
	"fmt"
	"log"
	"os"
	"syscall"
	"time"
	"unsafe"
)

type windowsMonitor struct {
	pollInterval time.Duration
	events       chan Event
	knownDevices map[string]*Device
	stopCh       chan struct{}
	running      bool
}

func NewMonitor(pollInterval time.Duration) Monitor {
	return &windowsMonitor{
		pollInterval: pollInterval,
		events:       make(chan Event, 10),
		knownDevices: make(map[string]*Device),
		stopCh:       make(chan struct{}),
	}
}

func (m *windowsMonitor) Start(ctx context.Context) error {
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

	go m.pollLoop(ctx)

	return nil
}

func (m *windowsMonitor) Stop() error {
	if !m.running {
		return nil
	}

	close(m.stopCh)
	m.running = false
	close(m.events)

	return nil
}

func (m *windowsMonitor) Events() <-chan Event {
	return m.events
}

func (m *windowsMonitor) ListDevices() ([]*Device, error) {
	return m.scanDevices()
}

func (m *windowsMonitor) IsDevicePresent(deviceID string) bool {
	_, exists := m.knownDevices[deviceID]
	if !exists {
		return false
	}

	_, err := os.Stat(deviceID)
	return err == nil
}

func (m *windowsMonitor) pollLoop(ctx context.Context) {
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

func (m *windowsMonitor) checkForChanges() {
	currentDevices, err := m.scanDevices()
	if err != nil {
		log.Printf("Device scan error: %v", err)
		return
	}

	current := make(map[string]*Device)
	for _, dev := range currentDevices {
		current[dev.ID] = dev
	}

	// Check for insertions
	for id, dev := range current {
		if _, exists := m.knownDevices[id]; !exists {
			m.events <- Event{
				Type:   EventTypeInserted,
				Device: dev,
			}
			m.knownDevices[id] = dev
		}
	}

	// Check for removals
	for id, dev := range m.knownDevices {
		if _, exists := current[id]; !exists {
			m.events <- Event{
				Type:   EventTypeRemoved,
				Device: dev,
			}
			delete(m.knownDevices, id)
		}
	}
}

func (m *windowsMonitor) scanDevices() ([]*Device, error) {
	var devices []*Device

	// Check drive letters D: through Z:
	for letter := 'D'; letter <= 'Z'; letter++ {
		drive := fmt.Sprintf("%c:\\", letter)

		// Check if drive exists and is removable
		driveType := getDriveType(drive)
		if driveType != DRIVE_REMOVABLE && driveType != DRIVE_FIXED {
			continue
		}

		// For fixed drives, skip (they're likely internal drives)
		// Only include removable drives
		if driveType == DRIVE_FIXED {
			continue
		}

		dev, err := m.createDevice(drive)
		if err != nil {
			continue
		}

		devices = append(devices, dev)
	}

	return devices, nil
}

func (m *windowsMonitor) createDevice(drive string) (*Device, error) {
	// Get volume name
	name := getVolumeName(drive)
	if name == "" {
		name = drive
	}

	// Get disk space
	totalSize, freeSize := getDiskSpace(drive)

	// Quick image scan
	hasImages, count, capped := quickImageScan(drive)

	return &Device{
		ID:               drive,
		Name:             name,
		Path:             drive,
		Type:             guessDeviceType(drive, name),
		TotalSize:        totalSize,
		FreeSize:         freeSize,
		HasImages:        hasImages,
		ImageCount:       count,
		IsCameraCard:     isCameraCard(drive, name),
		ImageCountCapped: capped,
	}, nil
}

// Windows API helpers
const (
	DRIVE_REMOVABLE = 2
	DRIVE_FIXED     = 3
)

func getDriveType(drive string) uint32 {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetDriveTypeW")

	drivePtr, _ := syscall.UTF16PtrFromString(drive)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(drivePtr)))

	return uint32(ret)
}

func getVolumeName(drive string) string {
	// GetVolumeInformation API call
	var volumeName [syscall.MAX_PATH + 1]uint16

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetVolumeInformationW")

	drivePtr, _ := syscall.UTF16PtrFromString(drive)
	proc.Call(
		uintptr(unsafe.Pointer(drivePtr)),
		uintptr(unsafe.Pointer(&volumeName[0])),
		uintptr(len(volumeName)),
		0, 0, 0, 0, 0,
	)

	return syscall.UTF16ToString(volumeName[:])
}

func getDiskSpace(drive string) (total, free uint64) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetDiskFreeSpaceExW")

	drivePtr, _ := syscall.UTF16PtrFromString(drive)
	proc.Call(
		uintptr(unsafe.Pointer(drivePtr)),
		uintptr(unsafe.Pointer(&free)),
		uintptr(unsafe.Pointer(&total)),
		0,
	)

	return total, free
}
