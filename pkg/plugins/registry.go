package plugins

import (
	"context"
	"fmt"
	"plugin"
	"sync"
	"time"
)

// Registry manages the registration and lifecycle of plugins
type Registry struct {
	plugins        map[string]RegisteredPlugin
	pluginTypes    map[string][]string // type -> plugin names
	healthMonitor  *HealthMonitor
	eventBus       EventBus
	config         RegistryConfig
	mutex          sync.RWMutex
	shutdownCtx    context.Context
	shutdownCancel context.CancelFunc
}

// RegisteredPlugin contains metadata about a registered plugin
type RegisteredPlugin struct {
	Plugin      Plugin
	Metadata    PluginMetadata
	State       PluginState
	LoadTime    time.Time
	LastUsed    time.Time
	UsageCount  int64
	ErrorCount  int64
	Config      PluginConfig
	Dependencies []string
}

// PluginMetadata contains information about a plugin
type PluginMetadata struct {
	Name         string
	Version      string
	Description  string
	Author       string
	License      string
	Homepage     string
	Type         PluginType
	Tags         []string
	Requirements PluginRequirements
	Capabilities map[string]interface{}
}

// PluginRequirements defines what a plugin needs to run
type PluginRequirements struct {
	MinGoVersion string
	MinMemoryMB  int64
	RequiredAPIs []string
	OptionalAPIs []string
	Permissions  []Permission
}

// Permission defines a plugin permission
type Permission struct {
	Resource string
	Actions  []string
	Scope    string
}

// PluginType defines the category of plugin
type PluginType string

const (
	PluginTypeHashing        PluginType = "hashing"
	PluginTypeClassification PluginType = "classification"
	PluginTypeStorage        PluginType = "storage"
	PluginTypeProcessing     PluginType = "processing"
	PluginTypeNotification   PluginType = "notification"
	PluginTypeMetrics        PluginType = "metrics"
	PluginTypeCustom         PluginType = "custom"
)

// PluginState represents the current state of a plugin
type PluginState int

const (
	StateUnloaded PluginState = iota
	StateLoading
	StateLoaded
	StateInitializing
	StateActive
	StateError
	StateStopping
	StateStopped
)

// RegistryConfig configures the plugin registry
type RegistryConfig struct {
	PluginDirectories []string
	MaxPlugins        int
	HealthCheckInterval time.Duration
	DefaultTimeout    time.Duration
	EnableHotReload   bool
	SecurityPolicy    SecurityPolicy
	ResourceLimits    ResourceLimits
}

// SecurityPolicy defines plugin security constraints
type SecurityPolicy struct {
	AllowNativePlugins  bool
	AllowedOrigins      []string
	RequiredSignatures  bool
	SandboxMode         bool
	NetworkAccess       bool
	FileSystemAccess    bool
	MaxExecutionTime    time.Duration
}

// NewRegistry creates a new plugin registry
func NewRegistry(config RegistryConfig) *Registry {
	ctx, cancel := context.WithCancel(context.Background())

	registry := &Registry{
		plugins:        make(map[string]RegisteredPlugin),
		pluginTypes:    make(map[string][]string),
		config:         config,
		shutdownCtx:    ctx,
		shutdownCancel: cancel,
	}

	registry.healthMonitor = NewHealthMonitor(registry)
	registry.eventBus = NewEventBus()

	// Start health monitoring
	go registry.healthMonitor.Start()

	// Start hot reload monitoring if enabled
	if config.EnableHotReload {
		go registry.watchForChanges()
	}

	return registry
}

// RegisterPlugin registers a plugin instance
func (r *Registry) RegisterPlugin(plugin Plugin, metadata PluginMetadata) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	name := plugin.Name()

	// Check if plugin already exists
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %s is already registered", name)
	}

	// Check registry limits
	if len(r.plugins) >= r.config.MaxPlugins {
		return fmt.Errorf("maximum number of plugins (%d) reached", r.config.MaxPlugins)
	}

	// Validate plugin
	if err := r.validatePlugin(plugin, metadata); err != nil {
		return fmt.Errorf("plugin validation failed: %w", err)
	}

	// Create plugin configuration
	pluginConfig := PluginConfig{
		Settings:  make(map[string]interface{}),
		Logger:    NewPluginLogger(name),
		Context:   r.shutdownCtx,
		Resources: r.config.ResourceLimits,
	}

	// Initialize plugin
	if err := plugin.Initialize(pluginConfig); err != nil {
		return fmt.Errorf("plugin initialization failed: %w", err)
	}

	// Register plugin
	registered := RegisteredPlugin{
		Plugin:      plugin,
		Metadata:    metadata,
		State:       StateActive,
		LoadTime:    time.Now(),
		LastUsed:    time.Now(),
		UsageCount:  0,
		ErrorCount:  0,
		Config:      pluginConfig,
	}

	r.plugins[name] = registered

	// Update type mapping
	pluginType := string(metadata.Type)
	r.pluginTypes[pluginType] = append(r.pluginTypes[pluginType], name)

	// Emit registration event
	r.eventBus.Emit(PluginEvent{
		Source:    "registry",
		Type:      "plugin_registered",
		Data:      name,
		Timestamp: time.Now(),
		Metadata:  map[string]string{"type": pluginType},
	})

	return nil
}

// LoadPluginFromFile loads a plugin from a shared library file
func (r *Registry) LoadPluginFromFile(filepath string) error {
	// Load shared library
	p, err := plugin.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to load plugin from %s: %w", filepath, err)
	}

	// Look for plugin symbol
	sym, err := p.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("plugin symbol not found in %s: %w", filepath, err)
	}

	// Type assert to plugin interface
	pluginInstance, ok := sym.(Plugin)
	if !ok {
		return fmt.Errorf("invalid plugin type in %s", filepath)
	}

	// Look for metadata symbol
	metaSym, err := p.Lookup("Metadata")
	if err != nil {
		return fmt.Errorf("metadata symbol not found in %s: %w", filepath, err)
	}

	metadata, ok := metaSym.(PluginMetadata)
	if !ok {
		return fmt.Errorf("invalid metadata type in %s", filepath)
	}

	// Register the plugin
	return r.RegisterPlugin(pluginInstance, metadata)
}

// GetPlugin retrieves a plugin by name
func (r *Registry) GetPlugin(name string) (Plugin, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	registered, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}

	if registered.State != StateActive {
		return nil, fmt.Errorf("plugin %s is not active (state: %v)", name, registered.State)
	}

	// Update usage statistics
	r.updateUsageStats(name)

	return registered.Plugin, nil
}

// GetPluginsByType retrieves all plugins of a specific type
func (r *Registry) GetPluginsByType(pluginType PluginType) ([]Plugin, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	names, exists := r.pluginTypes[string(pluginType)]
	if !exists {
		return nil, fmt.Errorf("no plugins found for type %s", pluginType)
	}

	plugins := make([]Plugin, 0, len(names))
	for _, name := range names {
		if registered, exists := r.plugins[name]; exists && registered.State == StateActive {
			plugins = append(plugins, registered.Plugin)
			r.updateUsageStats(name)
		}
	}

	return plugins, nil
}

// UnregisterPlugin removes a plugin from the registry
func (r *Registry) UnregisterPlugin(name string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	registered, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	// Change state to stopping
	registered.State = StateStopping
	r.plugins[name] = registered

	// Cleanup plugin
	if err := registered.Plugin.Cleanup(); err != nil {
		return fmt.Errorf("plugin cleanup failed: %w", err)
	}

	// Remove from registry
	delete(r.plugins, name)

	// Update type mapping
	pluginType := string(registered.Metadata.Type)
	if names, exists := r.pluginTypes[pluginType]; exists {
		for i, n := range names {
			if n == name {
				r.pluginTypes[pluginType] = append(names[:i], names[i+1:]...)
				break
			}
		}
	}

	// Emit unregistration event
	r.eventBus.Emit(PluginEvent{
		Source:    "registry",
		Type:      "plugin_unregistered",
		Data:      name,
		Timestamp: time.Now(),
		Metadata:  map[string]string{"type": pluginType},
	})

	return nil
}

// ListPlugins returns information about all registered plugins
func (r *Registry) ListPlugins() map[string]PluginInfo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make(map[string]PluginInfo)
	for name, registered := range r.plugins {
		result[name] = PluginInfo{
			Name:        name,
			Type:        registered.Metadata.Type,
			Version:     registered.Metadata.Version,
			State:       registered.State,
			LoadTime:    registered.LoadTime,
			LastUsed:    registered.LastUsed,
			UsageCount:  registered.UsageCount,
			ErrorCount:  registered.ErrorCount,
			Health:      registered.Plugin.Health(),
		}
	}

	return result
}

// GetPluginInfo returns detailed information about a specific plugin
func (r *Registry) GetPluginInfo(name string) (PluginInfo, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	registered, exists := r.plugins[name]
	if !exists {
		return PluginInfo{}, fmt.Errorf("plugin %s not found", name)
	}

	return PluginInfo{
		Name:        name,
		Type:        registered.Metadata.Type,
		Version:     registered.Metadata.Version,
		Description: registered.Metadata.Description,
		Author:      registered.Metadata.Author,
		State:       registered.State,
		LoadTime:    registered.LoadTime,
		LastUsed:    registered.LastUsed,
		UsageCount:  registered.UsageCount,
		ErrorCount:  registered.ErrorCount,
		Health:      registered.Plugin.Health(),
		Metadata:    registered.Metadata,
	}, nil
}

// Shutdown gracefully shuts down all plugins
func (r *Registry) Shutdown() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Signal shutdown to all plugins
	r.shutdownCancel()

	// Stop health monitor
	r.healthMonitor.Stop()

	var errors []error

	// Cleanup all plugins
	for name, registered := range r.plugins {
		registered.State = StateStopping
		r.plugins[name] = registered

		if err := registered.Plugin.Cleanup(); err != nil {
			errors = append(errors, fmt.Errorf("cleanup failed for plugin %s: %w", name, err))
		}

		registered.State = StateStopped
		r.plugins[name] = registered
	}

	if len(errors) > 0 {
		return fmt.Errorf("shutdown completed with errors: %v", errors)
	}

	return nil
}

// validatePlugin validates a plugin before registration
func (r *Registry) validatePlugin(plugin Plugin, metadata PluginMetadata) error {
	// Basic validation
	if plugin.Name() == "" {
		return fmt.Errorf("plugin name cannot be empty")
	}

	if plugin.Version() == "" {
		return fmt.Errorf("plugin version cannot be empty")
	}

	// Security validation
	if !r.config.SecurityPolicy.AllowNativePlugins {
		return fmt.Errorf("native plugins are not allowed by security policy")
	}

	// Resource validation
	if metadata.Requirements.MinMemoryMB > r.config.ResourceLimits.MaxMemoryMB {
		return fmt.Errorf("plugin requires %d MB memory, but limit is %d MB",
			metadata.Requirements.MinMemoryMB, r.config.ResourceLimits.MaxMemoryMB)
	}

	return nil
}

// updateUsageStats updates plugin usage statistics
func (r *Registry) updateUsageStats(name string) {
	if registered, exists := r.plugins[name]; exists {
		registered.LastUsed = time.Now()
		registered.UsageCount++
		r.plugins[name] = registered
	}
}

// watchForChanges monitors plugin directories for changes
func (r *Registry) watchForChanges() {
	// Implementation would use a file watcher like fsnotify
	// to monitor plugin directories for changes and reload plugins
	// This is a placeholder for the hot reload functionality
}

// PluginInfo contains summary information about a plugin
type PluginInfo struct {
	Name        string
	Type        PluginType
	Version     string
	Description string
	Author      string
	State       PluginState
	LoadTime    time.Time
	LastUsed    time.Time
	UsageCount  int64
	ErrorCount  int64
	Health      HealthStatus
	Metadata    PluginMetadata
}

// EventBus provides simple event publishing and subscription
type EventBus interface {
	Emit(event PluginEvent)
	Subscribe(eventType string, handler EventHandler) error
	Unsubscribe(eventType string, handler EventHandler) error
}

// SimpleEventBus is a basic implementation of EventBus
type SimpleEventBus struct {
	subscribers map[string][]EventHandler
	mutex       sync.RWMutex
}

// NewEventBus creates a new event bus
func NewEventBus() EventBus {
	return &SimpleEventBus{
		subscribers: make(map[string][]EventHandler),
	}
}

// Emit publishes an event to all subscribers
func (eb *SimpleEventBus) Emit(event PluginEvent) {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()

	if handlers, exists := eb.subscribers[event.Type]; exists {
		for _, handler := range handlers {
			go func(h EventHandler) {
				h.HandleEvent(event)
			}(handler)
		}
	}
}

// Subscribe adds an event handler for a specific event type
func (eb *SimpleEventBus) Subscribe(eventType string, handler EventHandler) error {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	eb.subscribers[eventType] = append(eb.subscribers[eventType], handler)
	return nil
}

// Unsubscribe removes an event handler
func (eb *SimpleEventBus) Unsubscribe(eventType string, handler EventHandler) error {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if handlers, exists := eb.subscribers[eventType]; exists {
		for i, h := range handlers {
			if h == handler {
				eb.subscribers[eventType] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
	}

	return nil
}

// NewPluginLogger creates a logger for a specific plugin
func NewPluginLogger(pluginName string) Logger {
	// This would integrate with the existing logging system
	// For now, returning a simple implementation
	return &SimpleLogger{prefix: fmt.Sprintf("[%s] ", pluginName)}
}

// SimpleLogger is a basic logger implementation
type SimpleLogger struct {
	prefix string
}

func (l *SimpleLogger) Debug(msg string, args ...interface{}) {
	fmt.Printf("DEBUG: %s%s\n", l.prefix, fmt.Sprintf(msg, args...))
}

func (l *SimpleLogger) Info(msg string, args ...interface{}) {
	fmt.Printf("INFO: %s%s\n", l.prefix, fmt.Sprintf(msg, args...))
}

func (l *SimpleLogger) Warn(msg string, args ...interface{}) {
	fmt.Printf("WARN: %s%s\n", l.prefix, fmt.Sprintf(msg, args...))
}

func (l *SimpleLogger) Error(msg string, args ...interface{}) {
	fmt.Printf("ERROR: %s%s\n", l.prefix, fmt.Sprintf(msg, args...))
}

func (l *SimpleLogger) WithFields(fields map[string]interface{}) Logger {
	return l // Simple implementation
}