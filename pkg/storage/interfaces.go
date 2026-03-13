package storage

import "context"

// Device represents an external storage device
type Device struct {
	// Unique identifier (mount path or drive letter)
	ID string `json:"id"`

	// Display name for UI
	Name string `json:"name"`

	// Mount point or drive root path
	Path string `json:"path"`

	// Device type (usb, sd_card, external_drive, network)
	Type DeviceType `json:"type"`

	// Total size in bytes
	TotalSize uint64 `json:"total_size"`

	// Free space in bytes
	FreeSize uint64 `json:"free_size"`

	// Whether device contains image files
	HasImages bool `json:"has_images"`

	// Estimated number of images (quick scan)
	ImageCount int `json:"image_count"`

	// Whether the device looks like a camera card (has DCIM folder or camera brand name)
	IsCameraCard bool `json:"is_camera_card"`

	// Whether the image count hit the scan cap (true = "100+" rather than exact count)
	ImageCountCapped bool `json:"image_count_capped"`
}

type DeviceType string

const (
	DeviceTypeUSB      DeviceType = "usb"
	DeviceTypeSDCard   DeviceType = "sd_card"
	DeviceTypeExternal DeviceType = "external_drive"
	DeviceTypeNetwork  DeviceType = "network"
	DeviceTypeUnknown  DeviceType = "unknown"
)

// Event represents a storage device event
type Event struct {
	Type   EventType `json:"type"`
	Device *Device   `json:"device"`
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
