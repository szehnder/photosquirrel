# Plan 002: External Storage Detection Service

## Objective
Implement a cross-platform service that monitors for external storage device insertion (USB drives, SD cards, external hard drives) and notifies the application when photo-containing media is detected.

## Context
The app needs to detect when users insert SD cards or external drives, then offer to scan and import photos. This requires OS-specific implementations unified behind a common interface.

## Implementation Strategy

We'll use a **polling-based approach** for maximum compatibility:
- **Linux/macOS**: Monitor `/media`, `/mnt`, `/Volumes` for new mount points
- **Windows**: Poll for new drive letters (D: through Z:)
- **All platforms**: Check if mounted device contains image files before notifying

Alternative considered: `gousbdrivedetector` library
- Simpler but less reliable (Windows issues with older drives)
- Polling is more predictable and easier to test

## Implementation Steps

### 1. Storage Monitor Interface

**File: `pkg/storage/interfaces.go`** (new file)
```go
package storage

import "context"

// Device represents an external storage device
type Device struct {
    // Unique identifier (mount path or drive letter)
    ID string

    // Display name for UI
    Name string

    // Mount point or drive root path
    Path string

    // Device type (usb, sd_card, external_drive, network)
    Type DeviceType

    // Total size in bytes
    TotalSize uint64

    // Free space in bytes
    FreeSize uint64

    // Whether device contains image files
    HasImages bool

    // Estimated number of images (quick scan)
    ImageCount int
}

type DeviceType string

const (
    DeviceTypeUSB         DeviceType = "usb"
    DeviceTypeSDCard      DeviceType = "sd_card"
    DeviceTypeExternal    DeviceType = "external_drive"
    DeviceTypeNetwork     DeviceType = "network"
    DeviceTypeUnknown     DeviceType = "unknown"
)

// Event represents a storage device event
type Event struct {
    Type   EventType
    Device *Device
}

type EventType string

const (
    EventTypeInserted EventType = "inserted"
    EventTypeRemoved  EventType = "removed"
)

// Monitor watches for external storage device changes
type Monitor interface {
    // Start begins monitoring for device changes
    Start(ctx context.Context) error

    // Stop halts the monitor
    Stop() error

    // Events returns a channel of device events
    Events() <-chan Event

    // ListDevices returns currently connected devices
    ListDevices() ([]*Device, error)

    // IsDevicePresent checks if device with ID is still connected
    IsDevicePresent(deviceID string) bool
}
```

### 2. Platform-Specific Implementations

**File: `pkg/storage/monitor_unix.go`** (Linux/macOS)
```go
//go:build linux || darwin

package storage

import (
    "context"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "runtime"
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
    var stat unix.Statfs_t
    if err := unix.Statfs(path, &stat); err != nil {
        return nil, err
    }

    totalSize := uint64(stat.Blocks) * uint64(stat.Bsize)
    freeSize := uint64(stat.Bavail) * uint64(stat.Bsize)

    // Quick check for images
    hasImages, count := quickImageScan(path)

    return &Device{
        ID:         path,
        Name:       name,
        Path:       path,
        Type:       guessDeviceType(path, name),
        TotalSize:  totalSize,
        FreeSize:   freeSize,
        HasImages:  hasImages,
        ImageCount: count,
    }, nil
}
```

**File: `pkg/storage/monitor_windows.go`** (Windows)
```go
//go:build windows

package storage

import (
    "context"
    "fmt"
    "log"
    "os"
    "path/filepath"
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

        // For fixed drives, only include if they appear external
        if driveType == DRIVE_FIXED && !isExternalDrive(drive) {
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
    hasImages, count := quickImageScan(drive)

    return &Device{
        ID:         drive,
        Name:       name,
        Path:       drive,
        Type:       guessDeviceType(drive, name),
        TotalSize:  totalSize,
        FreeSize:   freeSize,
        HasImages:  hasImages,
        ImageCount: count,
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

func isExternalDrive(drive string) bool {
    // Heuristic: check if drive has typical external drive characteristics
    // This is simplified - in reality you'd use SetupAPI or WMI
    return false
}
```

**File: `pkg/storage/image_scanner.go`** (shared)
```go
package storage

import (
    "os"
    "path/filepath"
    "strings"
)

var imageExtensions = map[string]bool{
    ".jpg":  true,
    ".jpeg": true,
    ".png":  true,
    ".gif":  true,
    ".bmp":  true,
    ".tiff": true,
    ".webp": true,
    ".heic": true,
    ".heif": true,
    ".raw":  true,
    ".cr2":  true,
    ".nef":  true,
    ".arw":  true,
}

// quickImageScan performs a fast check for image files
// Scans max 100 files or 3 directories deep
func quickImageScan(path string) (hasImages bool, count int) {
    const maxFiles = 100
    const maxDepth = 3

    imageCount := 0
    fileCount := 0

    _ = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
        if err != nil || fileCount >= maxFiles {
            return filepath.SkipDir
        }

        // Limit depth
        depth := strings.Count(strings.TrimPrefix(p, path), string(os.PathSeparator))
        if depth > maxDepth {
            return filepath.SkipDir
        }

        if info.IsDir() {
            return nil
        }

        fileCount++

        ext := strings.ToLower(filepath.Ext(p))
        if imageExtensions[ext] {
            imageCount++
        }

        return nil
    })

    return imageCount > 0, imageCount
}

func guessDeviceType(path, name string) DeviceType {
    nameLower := strings.ToLower(name)

    if strings.Contains(nameLower, "sd") || strings.Contains(nameLower, "card") {
        return DeviceTypeSDCard
    }

    if strings.Contains(nameLower, "usb") {
        return DeviceTypeUSB
    }

    return DeviceTypeExternal
}
```

### 3. Service Integration

**File: `pkg/services/storage_service.go`** (new file)
```go
package services

import (
    "context"
    "log"
    "time"

    "photosquirrel/pkg/storage"
)

type StorageService struct {
    monitor       storage.Monitor
    eventHandlers []func(storage.Event)
}

func NewStorageService(pollInterval time.Duration) *StorageService {
    return &StorageService{
        monitor:       storage.NewMonitor(pollInterval),
        eventHandlers: make([]func(storage.Event), 0),
    }
}

func (s *StorageService) Start(ctx context.Context) error {
    if err := s.monitor.Start(ctx); err != nil {
        return err
    }

    // Listen for events
    go s.handleEvents(ctx)

    return nil
}

func (s *StorageService) Stop() error {
    return s.monitor.Stop()
}

func (s *StorageService) OnDeviceEvent(handler func(storage.Event)) {
    s.eventHandlers = append(s.eventHandlers, handler)
}

func (s *StorageService) ListDevices() ([]*storage.Device, error) {
    return s.monitor.ListDevices()
}

func (s *StorageService) handleEvents(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case event, ok := <-s.monitor.Events():
            if !ok {
                return
            }

            // Only notify for insertions with images
            if event.Type == storage.EventTypeInserted && event.Device.HasImages {
                log.Printf("Storage device with images inserted: %s (%d images)",
                    event.Device.Name, event.Device.ImageCount)

                for _, handler := range s.eventHandlers {
                    handler(event)
                }
            }
        }
    }
}
```

### 4. App Integration

**Update: `pkg/app/app.go`**
```go
// Add field to App struct
storageService *services.StorageService

// In NewApp or initialization
app.storageService = services.NewStorageService(5 * time.Second)
app.storageService.OnDeviceEvent(func(event storage.Event) {
    // Emit event to frontend via Wails runtime
    runtime.EventsEmit(app.ctx, "storage:device-inserted", event.Device)
})

// Start service
go app.storageService.Start(context.Background())

// Add Wails method
func (a *App) GetExternalDevices() ([]*storage.Device, error) {
    return a.storageService.ListDevices()
}
```

## Files to Create/Modify

### New Files
- `pkg/storage/interfaces.go`
- `pkg/storage/monitor_unix.go`
- `pkg/storage/monitor_windows.go`
- `pkg/storage/image_scanner.go`
- `pkg/services/storage_service.go`

### Modified Files
- `pkg/app/app.go` (integrate storage service)
- `pkg/config/app-config.go` (add storage polling interval config)

## Testing Checklist

- [ ] Linux: Detects USB drive insertion in `/media`
- [ ] macOS: Detects device insertion in `/Volumes`
- [ ] Windows: Detects drive letter changes
- [ ] Quick image scan returns accurate results
- [ ] No false positives for system drives
- [ ] Event channel delivers insertion events
- [ ] Event channel delivers removal events
- [ ] Service can start and stop cleanly
- [ ] Multiple devices can be detected simultaneously
- [ ] Device info (size, name) is accurate
- [ ] Frontend receives events via Wails runtime

## Completion Criteria

1. Cross-platform storage monitor working on Linux, macOS, Windows
2. Device events properly emitted to frontend
3. Quick image detection working reliably
4. No performance issues from polling
5. Service integrates cleanly with App lifecycle
6. All tests passing

## Notes

- Poll interval configurable (default: 5 seconds)
- Consider adding debouncing for rapid insert/remove events
- Future optimization: Use OS-specific APIs (inotify, FSEvents, WMI) for real-time detection
- Quick scan limited to 100 files for performance
