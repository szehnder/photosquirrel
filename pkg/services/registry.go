package services

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// InMemoryServiceRegistry provides an in-memory service registry implementation
type InMemoryServiceRegistry struct {
	services    map[string]ServiceInfo
	watchers    map[string][]chan ServiceEvent
	healthCache map[string]HealthStatus
	config      ServiceRegistryConfig
	httpClient  *http.Client
	mutex       sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// ServiceRegistryConfig configures the service registry
type ServiceRegistryConfig struct {
	HealthCheckInterval time.Duration
	ServiceTTL          time.Duration
	MaxServices         int
	EnableHealthChecks  bool
	HealthTimeout       time.Duration
}

// DefaultServiceRegistryConfig returns default configuration
func DefaultServiceRegistryConfig() ServiceRegistryConfig {
	return ServiceRegistryConfig{
		HealthCheckInterval: 30 * time.Second,
		ServiceTTL:          5 * time.Minute,
		MaxServices:         1000,
		EnableHealthChecks:  true,
		HealthTimeout:       10 * time.Second,
	}
}

// NewInMemoryServiceRegistry creates a new in-memory service registry
func NewInMemoryServiceRegistry(config ServiceRegistryConfig) *InMemoryServiceRegistry {
	ctx, cancel := context.WithCancel(context.Background())

	registry := &InMemoryServiceRegistry{
		services:    make(map[string]ServiceInfo),
		watchers:    make(map[string][]chan ServiceEvent),
		healthCache: make(map[string]HealthStatus),
		config:      config,
		httpClient: &http.Client{
			Timeout: config.HealthTimeout,
		},
		ctx:    ctx,
		cancel: cancel,
	}

	// Start health checking routine
	if config.EnableHealthChecks {
		go registry.healthCheckRoutine()
	}

	// Start TTL cleanup routine
	go registry.ttlCleanupRoutine()

	return registry
}

// Register registers a service with the registry
func (r *InMemoryServiceRegistry) Register(service ServiceInfo) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check service limits
	if len(r.services) >= r.config.MaxServices {
		return fmt.Errorf("maximum number of services (%d) reached", r.config.MaxServices)
	}

	// Validate service info
	if err := r.validateServiceInfo(service); err != nil {
		return fmt.Errorf("invalid service info: %w", err)
	}

	// Set registration timestamp
	if service.Metadata == nil {
		service.Metadata = make(map[string]string)
	}
	service.Metadata["registered_at"] = time.Now().Format(time.RFC3339)

	// Store service
	r.services[service.ID] = service

	// Notify watchers
	event := ServiceEvent{
		Type:      ServiceRegistered,
		Service:   service,
		Timestamp: time.Now(),
	}
	r.notifyWatchers(service.Name, event)

	// Perform initial health check
	if r.config.EnableHealthChecks && service.HealthCheck.Endpoint != "" {
		go r.checkServiceHealth(service.ID)
	}

	return nil
}

// Unregister removes a service from the registry
func (r *InMemoryServiceRegistry) Unregister(serviceID string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service %s not found", serviceID)
	}

	delete(r.services, serviceID)
	delete(r.healthCache, serviceID)

	// Notify watchers
	event := ServiceEvent{
		Type:      ServiceUnregistered,
		Service:   service,
		Timestamp: time.Now(),
	}
	r.notifyWatchers(service.Name, event)

	return nil
}

// Discover finds all healthy instances of a service
func (r *InMemoryServiceRegistry) Discover(serviceName string) ([]ServiceEndpoint, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var endpoints []ServiceEndpoint

	for _, service := range r.services {
		if service.Name == serviceName {
			// Check if service is healthy
			health, exists := r.healthCache[service.ID]
			isHealthy := !exists || health.Status == "healthy"

			endpoint := ServiceEndpoint{
				ID:       service.ID,
				Address:  service.Address,
				Port:     service.Port,
				Protocol: service.Protocol,
				Metadata: service.Metadata,
				Healthy:  isHealthy,
			}

			endpoints = append(endpoints, endpoint)
		}
	}

	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no instances found for service %s", serviceName)
	}

	return endpoints, nil
}

// Watch returns a channel that receives service events for a specific service
func (r *InMemoryServiceRegistry) Watch(serviceName string) (<-chan ServiceEvent, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	eventChan := make(chan ServiceEvent, 100)
	r.watchers[serviceName] = append(r.watchers[serviceName], eventChan)

	// Send current service states
	go func() {
		r.mutex.RLock()
		defer r.mutex.RUnlock()

		for _, service := range r.services {
			if service.Name == serviceName {
				health, exists := r.healthCache[service.ID]
				eventType := ServiceHealthy
				if exists && health.Status != "healthy" {
					eventType = ServiceUnhealthy
				}

				event := ServiceEvent{
					Type:      eventType,
					Service:   service,
					Timestamp: time.Now(),
				}

				select {
				case eventChan <- event:
				default:
					// Channel is full, skip
				}
			}
		}
	}()

	return eventChan, nil
}

// Health returns the health status of a specific service
func (r *InMemoryServiceRegistry) Health(serviceID string) (HealthStatus, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	health, exists := r.healthCache[serviceID]
	if !exists {
		return HealthStatus{}, fmt.Errorf("health status not available for service %s", serviceID)
	}

	return health, nil
}

// validateServiceInfo validates service registration information
func (r *InMemoryServiceRegistry) validateServiceInfo(service ServiceInfo) error {
	if service.ID == "" {
		return fmt.Errorf("service ID is required")
	}

	if service.Name == "" {
		return fmt.Errorf("service name is required")
	}

	if service.Address == "" {
		return fmt.Errorf("service address is required")
	}

	if service.Port <= 0 || service.Port > 65535 {
		return fmt.Errorf("invalid port number: %d", service.Port)
	}

	return nil
}

// notifyWatchers sends events to all watchers of a service
func (r *InMemoryServiceRegistry) notifyWatchers(serviceName string, event ServiceEvent) {
	if watchers, exists := r.watchers[serviceName]; exists {
		for _, watcher := range watchers {
			select {
			case watcher <- event:
			default:
				// Channel is full, skip this watcher
			}
		}
	}
}

// healthCheckRoutine periodically checks the health of all registered services
func (r *InMemoryServiceRegistry) healthCheckRoutine() {
	ticker := time.NewTicker(r.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.performHealthChecks()
		case <-r.ctx.Done():
			return
		}
	}
}

// performHealthChecks checks the health of all services
func (r *InMemoryServiceRegistry) performHealthChecks() {
	r.mutex.RLock()
	services := make([]ServiceInfo, 0, len(r.services))
	for _, service := range r.services {
		services = append(services, service)
	}
	r.mutex.RUnlock()

	// Check each service in parallel
	var wg sync.WaitGroup
	for _, service := range services {
		if service.HealthCheck.Endpoint != "" {
			wg.Add(1)
			go func(s ServiceInfo) {
				defer wg.Done()
				r.checkServiceHealth(s.ID)
			}(service)
		}
	}

	wg.Wait()
}

// checkServiceHealth performs a health check for a specific service
func (r *InMemoryServiceRegistry) checkServiceHealth(serviceID string) {
	r.mutex.RLock()
	service, exists := r.services[serviceID]
	r.mutex.RUnlock()

	if !exists {
		return
	}

	// Construct health check URL
	healthURL := fmt.Sprintf("%s://%s:%d%s",
		service.Protocol, service.Address, service.Port, service.HealthCheck.Endpoint)

	// Perform health check
	start := time.Now()
	var health HealthStatus

	ctx, cancel := context.WithTimeout(context.Background(), r.config.HealthTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, service.HealthCheck.Method, healthURL, nil)
	if err != nil {
		health = HealthStatus{
			Status:    "unhealthy",
			Message:   fmt.Sprintf("Failed to create health check request: %v", err),
			Timestamp: time.Now(),
		}
	} else {
		resp, err := r.httpClient.Do(req)
		if err != nil {
			health = HealthStatus{
				Status:    "unhealthy",
				Message:   fmt.Sprintf("Health check failed: %v", err),
				Timestamp: time.Now(),
			}
		} else {
			defer resp.Body.Close()

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				health = HealthStatus{
					Status:    "healthy",
					Message:   "Health check passed",
					Timestamp: time.Now(),
					Details: map[string]interface{}{
						"response_time_ms": time.Since(start).Milliseconds(),
						"status_code":      resp.StatusCode,
					},
				}
			} else {
				health = HealthStatus{
					Status:    "unhealthy",
					Message:   fmt.Sprintf("Health check returned status %d", resp.StatusCode),
					Timestamp: time.Now(),
					Details: map[string]interface{}{
						"status_code": resp.StatusCode,
					},
				}
			}
		}
	}

	// Update health cache
	r.mutex.Lock()
	previousHealth, hadPreviousHealth := r.healthCache[serviceID]
	r.healthCache[serviceID] = health
	r.mutex.Unlock()

	// Notify watchers if health status changed
	if !hadPreviousHealth || previousHealth.Status != health.Status {
		var eventType ServiceEventType
		if health.Status == "healthy" {
			eventType = ServiceHealthy
		} else {
			eventType = ServiceUnhealthy
		}

		event := ServiceEvent{
			Type:      eventType,
			Service:   service,
			Timestamp: time.Now(),
		}

		r.notifyWatchers(service.Name, event)
	}
}

// ttlCleanupRoutine removes services that haven't been updated within the TTL
func (r *InMemoryServiceRegistry) ttlCleanupRoutine() {
	ticker := time.NewTicker(r.config.ServiceTTL / 2) // Check twice per TTL period
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.cleanupExpiredServices()
		case <-r.ctx.Done():
			return
		}
	}
}

// cleanupExpiredServices removes services that have exceeded their TTL
func (r *InMemoryServiceRegistry) cleanupExpiredServices() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	now := time.Now()
	var expiredServices []string

	for serviceID, service := range r.services {
		if registeredAtStr, exists := service.Metadata["registered_at"]; exists {
			registeredAt, err := time.Parse(time.RFC3339, registeredAtStr)
			if err == nil && now.Sub(registeredAt) > r.config.ServiceTTL {
				expiredServices = append(expiredServices, serviceID)
			}
		}
	}

	// Remove expired services
	for _, serviceID := range expiredServices {
		service := r.services[serviceID]
		delete(r.services, serviceID)
		delete(r.healthCache, serviceID)

		// Notify watchers
		event := ServiceEvent{
			Type:      ServiceUnregistered,
			Service:   service,
			Timestamp: time.Now(),
		}
		r.notifyWatchers(service.Name, event)
	}
}

// GetAllServices returns all registered services
func (r *InMemoryServiceRegistry) GetAllServices() map[string]ServiceInfo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make(map[string]ServiceInfo)
	for id, service := range r.services {
		result[id] = service
	}

	return result
}

// GetServicesByTag returns services with specific tags
func (r *InMemoryServiceRegistry) GetServicesByTag(tag string) []ServiceInfo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []ServiceInfo
	for _, service := range r.services {
		for _, serviceTag := range service.Tags {
			if serviceTag == tag {
				result = append(result, service)
				break
			}
		}
	}

	return result
}

// GetStats returns registry statistics
func (r *InMemoryServiceRegistry) GetStats() RegistryStats {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	stats := RegistryStats{
		TotalServices:   len(r.services),
		HealthyServices: 0,
		ServicesByName:  make(map[string]int),
		ServicesByTag:   make(map[string]int),
	}

	for _, service := range r.services {
		// Count by name
		stats.ServicesByName[service.Name]++

		// Count by tags
		for _, tag := range service.Tags {
			stats.ServicesByTag[tag]++
		}

		// Count healthy services
		if health, exists := r.healthCache[service.ID]; exists && health.Status == "healthy" {
			stats.HealthyServices++
		}
	}

	return stats
}

// RegistryStats provides statistics about the service registry
type RegistryStats struct {
	TotalServices   int            `json:"total_services"`
	HealthyServices int            `json:"healthy_services"`
	ServicesByName  map[string]int `json:"services_by_name"`
	ServicesByTag   map[string]int `json:"services_by_tag"`
}

// Shutdown gracefully shuts down the service registry
func (r *InMemoryServiceRegistry) Shutdown() error {
	r.cancel()

	// Close all watcher channels
	r.mutex.Lock()
	defer r.mutex.Unlock()

	for _, watchers := range r.watchers {
		for _, watcher := range watchers {
			close(watcher)
		}
	}

	r.watchers = make(map[string][]chan ServiceEvent)

	return nil
}

// LoadBalancer provides load balancing for service endpoints
type LoadBalancer struct {
	strategy LoadBalancingStrategy
	registry ServiceRegistry
}

// LoadBalancingStrategy defines load balancing strategies
type LoadBalancingStrategy string

const (
	RoundRobin    LoadBalancingStrategy = "round_robin"
	LeastConnections LoadBalancingStrategy = "least_connections"
	Random        LoadBalancingStrategy = "random"
	WeightedRoundRobin LoadBalancingStrategy = "weighted_round_robin"
)

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(strategy LoadBalancingStrategy, registry ServiceRegistry) *LoadBalancer {
	return &LoadBalancer{
		strategy: strategy,
		registry: registry,
	}
}

// SelectEndpoint selects an appropriate service endpoint based on the load balancing strategy
func (lb *LoadBalancer) SelectEndpoint(serviceName string) (ServiceEndpoint, error) {
	endpoints, err := lb.registry.Discover(serviceName)
	if err != nil {
		return ServiceEndpoint{}, err
	}

	// Filter healthy endpoints
	var healthyEndpoints []ServiceEndpoint
	for _, endpoint := range endpoints {
		if endpoint.Healthy {
			healthyEndpoints = append(healthyEndpoints, endpoint)
		}
	}

	if len(healthyEndpoints) == 0 {
		return ServiceEndpoint{}, fmt.Errorf("no healthy endpoints available for service %s", serviceName)
	}

	// Apply load balancing strategy
	switch lb.strategy {
	case RoundRobin:
		return lb.roundRobinSelect(healthyEndpoints), nil
	case Random:
		return lb.randomSelect(healthyEndpoints), nil
	default:
		return healthyEndpoints[0], nil // Default to first endpoint
	}
}

// roundRobinSelect implements round-robin selection
func (lb *LoadBalancer) roundRobinSelect(endpoints []ServiceEndpoint) ServiceEndpoint {
	// This is a simplified implementation
	// In a real implementation, you'd maintain state to track the current position
	return endpoints[time.Now().Unix()%int64(len(endpoints))]
}

// randomSelect implements random selection
func (lb *LoadBalancer) randomSelect(endpoints []ServiceEndpoint) ServiceEndpoint {
	return endpoints[time.Now().UnixNano()%int64(len(endpoints))]
}