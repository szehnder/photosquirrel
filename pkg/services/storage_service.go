package services

import (
	"context"
	"log"
	"time"

	"github.com/szehnder/imagehoarder/pkg/storage"
)

type DeviceMonitorService struct {
	monitor       storage.Monitor
	eventHandlers []func(storage.Event)
}

func NewDeviceMonitorService(pollInterval time.Duration) *DeviceMonitorService {
	return &DeviceMonitorService{
		monitor:       storage.NewMonitor(pollInterval),
		eventHandlers: make([]func(storage.Event), 0),
	}
}

func (s *DeviceMonitorService) Start(ctx context.Context) error {
	if err := s.monitor.Start(ctx); err != nil {
		return err
	}

	// Listen for events
	go s.handleEvents(ctx)

	return nil
}

func (s *DeviceMonitorService) Stop() error {
	return s.monitor.Stop()
}

func (s *DeviceMonitorService) OnDeviceEvent(handler func(storage.Event)) {
	s.eventHandlers = append(s.eventHandlers, handler)
}

func (s *DeviceMonitorService) ListDevices() ([]*storage.Device, error) {
	return s.monitor.ListDevices()
}

func (s *DeviceMonitorService) handleEvents(ctx context.Context) {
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
