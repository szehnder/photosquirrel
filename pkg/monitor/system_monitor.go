package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	"github.com/szehnder/imagehoarder/pkg/analytics"
)

// SystemMonitor provides comprehensive system monitoring capabilities
type SystemMonitor struct {
	config       MonitorConfig
	logger       *slog.Logger
	collectors   map[string]MetricCollector
	alertManager *AlertManager
	dataStore    *MetricDataStore
	subscribers  []MetricSubscriber
	stopChan     chan struct{}
	wg           sync.WaitGroup
	mutex        sync.RWMutex
}

type MonitorConfig struct {
	CollectionInterval    time.Duration         `json:"collection_interval"`
	RetentionPeriod      time.Duration         `json:"retention_period"`
	EnableProcessMonitoring bool               `json:"enable_process_monitoring"`
	EnableNetworkMonitoring bool               `json:"enable_network_monitoring"`
	EnableDiskMonitoring    bool               `json:"enable_disk_monitoring"`
	EnableGPUMonitoring     bool               `json:"enable_gpu_monitoring"`
	AlertThresholds      map[string]float64    `json:"alert_thresholds"`
	IncludeSystemCommands bool                  `json:"include_system_commands"`
}

// Core metric structures
type SystemMetrics struct {
	Timestamp         time.Time         `json:"timestamp"`
	CPU               CPUMetrics        `json:"cpu"`
	Memory            MemoryMetrics     `json:"memory"`
	Disk              []DiskMetrics     `json:"disk"`
	Network           NetworkMetrics    `json:"network"`
	Processes         []ProcessMetrics  `json:"processes"`
	GPU               []GPUMetrics      `json:"gpu,omitempty"`
	Load              LoadMetrics       `json:"load"`
	System            SystemInfo        `json:"system"`
	ApplicationSpecific AppMetrics      `json:"application"`
}

type CPUMetrics struct {
	UsagePercent    float64   `json:"usage_percent"`
	CoreUsage       []float64 `json:"core_usage"`
	Frequency       float64   `json:"frequency_mhz"`
	Temperature     float64   `json:"temperature_celsius,omitempty"`
	Processes       int       `json:"processes"`
	Threads         int       `json:"threads"`
	ContextSwitches int64     `json:"context_switches"`
	Interrupts      int64     `json:"interrupts"`
}

type MemoryMetrics struct {
	Total       uint64  `json:"total_bytes"`
	Available   uint64  `json:"available_bytes"`
	Used        uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Free        uint64  `json:"free_bytes"`
	Buffers     uint64  `json:"buffers_bytes"`
	Cached      uint64  `json:"cached_bytes"`
	Swap        SwapMetrics `json:"swap"`
}

type SwapMetrics struct {
	Total       uint64  `json:"total_bytes"`
	Used        uint64  `json:"used_bytes"`
	Free        uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type DiskMetrics struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	Total       uint64  `json:"total_bytes"`
	Used        uint64  `json:"used_bytes"`
	Free        uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
	IOStats     DiskIOStats `json:"io_stats"`
}

type DiskIOStats struct {
	ReadBytes     uint64 `json:"read_bytes"`
	WriteBytes    uint64 `json:"write_bytes"`
	ReadOps       uint64 `json:"read_ops"`
	WriteOps      uint64 `json:"write_ops"`
	ReadTime      uint64 `json:"read_time_ms"`
	WriteTime     uint64 `json:"write_time_ms"`
	IOInProgress  uint64 `json:"io_in_progress"`
}

type NetworkMetrics struct {
	Interfaces    []NetworkInterface `json:"interfaces"`
	Connections   int                `json:"connections"`
	TotalRxBytes  uint64            `json:"total_rx_bytes"`
	TotalTxBytes  uint64            `json:"total_tx_bytes"`
	TotalRxRate   float64           `json:"total_rx_rate_mbps"`
	TotalTxRate   float64           `json:"total_tx_rate_mbps"`
}

type NetworkInterface struct {
	Name      string `json:"name"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxBytes   uint64 `json:"tx_bytes"`
	RxPackets uint64 `json:"rx_packets"`
	TxPackets uint64 `json:"tx_packets"`
	RxErrors  uint64 `json:"rx_errors"`
	TxErrors  uint64 `json:"tx_errors"`
	RxDropped uint64 `json:"rx_dropped"`
	TxDropped uint64 `json:"tx_dropped"`
	MTU       int    `json:"mtu"`
	Up        bool   `json:"up"`
}

type ProcessMetrics struct {
	PID         int32   `json:"pid"`
	Name        string  `json:"name"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryMB    float64 `json:"memory_mb"`
	MemoryPercent float64 `json:"memory_percent"`
	Status      string  `json:"status"`
	NumThreads  int32   `json:"num_threads"`
	CreateTime  int64   `json:"create_time"`
	Username    string  `json:"username,omitempty"`
	CommandLine string  `json:"command_line,omitempty"`
}

type GPUMetrics struct {
	Index           int     `json:"index"`
	Name            string  `json:"name"`
	UtilizationPercent float64 `json:"utilization_percent"`
	MemoryUsedMB    float64 `json:"memory_used_mb"`
	MemoryTotalMB   float64 `json:"memory_total_mb"`
	MemoryPercent   float64 `json:"memory_percent"`
	Temperature     float64 `json:"temperature_celsius"`
	PowerUsageW     float64 `json:"power_usage_watts"`
	FanSpeedPercent float64 `json:"fan_speed_percent"`
}

type LoadMetrics struct {
	Load1  float64 `json:"load_1min"`
	Load5  float64 `json:"load_5min"`
	Load15 float64 `json:"load_15min"`
}

type SystemInfo struct {
	Hostname        string    `json:"hostname"`
	Platform        string    `json:"platform"`
	PlatformVersion string    `json:"platform_version"`
	KernelVersion   string    `json:"kernel_version"`
	Architecture    string    `json:"architecture"`
	Uptime          uint64    `json:"uptime_seconds"`
	BootTime        time.Time `json:"boot_time"`
	Virtualization  string    `json:"virtualization,omitempty"`
}

type AppMetrics struct {
	ActiveWorkers     int     `json:"active_workers"`
	QueueDepth        int64   `json:"queue_depth"`
	ProcessingRate    float64 `json:"processing_rate"`
	ErrorRate         float64 `json:"error_rate"`
	CacheHitRate      float64 `json:"cache_hit_rate"`
	DatabaseConnections int   `json:"database_connections"`
	RedisConnections    int   `json:"redis_connections"`
	HeapSizeMB        float64 `json:"heap_size_mb"`
	GoroutineCount    int     `json:"goroutine_count"`
}

// Alert management
type AlertManager struct {
	thresholds map[string]float64
	alerts     []SystemAlert
	callbacks  []AlertCallback
	mutex      sync.RWMutex
	logger     *slog.Logger
}

type SystemAlert struct {
	ID          string                 `json:"id"`
	Type        AlertType              `json:"type"`
	Severity    analytics.AlertSeverity `json:"severity"`
	Metric      string                 `json:"metric"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	Message     string                 `json:"message"`
	Timestamp   time.Time              `json:"timestamp"`
	Resolved    bool                   `json:"resolved"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
}

type AlertType string

const (
	AlertCPU     AlertType = "cpu"
	AlertMemory  AlertType = "memory"
	AlertDisk    AlertType = "disk"
	AlertNetwork AlertType = "network"
	AlertProcess AlertType = "process"
	AlertGPU     AlertType = "gpu"
	AlertCustom  AlertType = "custom"
)

type AlertCallback func(alert SystemAlert)

// Data storage for historical metrics
type MetricDataStore struct {
	data      map[string][]MetricPoint
	retention time.Duration
	mutex     sync.RWMutex
}

type MetricPoint struct {
	Timestamp time.Time   `json:"timestamp"`
	Value     interface{} `json:"value"`
}

// Metric collection interface
type MetricCollector interface {
	Collect(ctx context.Context) (interface{}, error)
	GetName() string
	GetInterval() time.Duration
}

type MetricSubscriber interface {
	OnMetricsCollected(metrics SystemMetrics)
	OnAlert(alert SystemAlert)
}

// Constructor
func NewSystemMonitor(config MonitorConfig, logger *slog.Logger) *SystemMonitor {
	monitor := &SystemMonitor{
		config:       config,
		logger:       logger,
		collectors:   make(map[string]MetricCollector),
		alertManager: NewAlertManager(config.AlertThresholds, logger),
		dataStore:    NewMetricDataStore(config.RetentionPeriod),
		subscribers:  make([]MetricSubscriber, 0),
		stopChan:     make(chan struct{}),
	}

	// Register default collectors
	monitor.registerDefaultCollectors()

	return monitor
}

// Core monitoring methods
func (sm *SystemMonitor) Start(ctx context.Context) error {
	sm.logger.Info("Starting system monitor",
		"collection_interval", sm.config.CollectionInterval,
		"retention_period", sm.config.RetentionPeriod)

	// Start metric collection
	sm.wg.Add(1)
	go sm.collectMetrics(ctx)

	// Start alert monitoring
	sm.wg.Add(1)
	go sm.monitorAlerts(ctx)

	// Start data cleanup
	sm.wg.Add(1)
	go sm.cleanupOldData(ctx)

	return nil
}

func (sm *SystemMonitor) Stop() {
	sm.logger.Info("Stopping system monitor")
	close(sm.stopChan)
	sm.wg.Wait()
}

func (sm *SystemMonitor) collectMetrics(ctx context.Context) {
	defer sm.wg.Done()

	ticker := time.NewTicker(sm.config.CollectionInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			metrics, err := sm.CollectCurrentMetrics(ctx)
			if err != nil {
				sm.logger.Error("Failed to collect metrics", "error", err)
				continue
			}

			// Store metrics
			sm.dataStore.Store("system_metrics", MetricPoint{
				Timestamp: metrics.Timestamp,
				Value:     metrics,
			})

			// Notify subscribers
			sm.notifySubscribers(metrics)

			// Check for alerts
			sm.checkAlerts(metrics)

		case <-sm.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (sm *SystemMonitor) CollectCurrentMetrics(ctx context.Context) (SystemMetrics, error) {
	startTime := time.Now()
	metrics := SystemMetrics{
		Timestamp: startTime,
	}

	// Collect CPU metrics
	cpuMetrics, err := sm.collectCPUMetrics(ctx)
	if err != nil {
		sm.logger.Warn("Failed to collect CPU metrics", "error", err)
	} else {
		metrics.CPU = cpuMetrics
	}

	// Collect memory metrics
	memMetrics, err := sm.collectMemoryMetrics(ctx)
	if err != nil {
		sm.logger.Warn("Failed to collect memory metrics", "error", err)
	} else {
		metrics.Memory = memMetrics
	}

	// Collect disk metrics
	if sm.config.EnableDiskMonitoring {
		diskMetrics, err := sm.collectDiskMetrics(ctx)
		if err != nil {
			sm.logger.Warn("Failed to collect disk metrics", "error", err)
		} else {
			metrics.Disk = diskMetrics
		}
	}

	// Collect network metrics
	if sm.config.EnableNetworkMonitoring {
		netMetrics, err := sm.collectNetworkMetrics(ctx)
		if err != nil {
			sm.logger.Warn("Failed to collect network metrics", "error", err)
		} else {
			metrics.Network = netMetrics
		}
	}

	// Collect process metrics
	if sm.config.EnableProcessMonitoring {
		procMetrics, err := sm.collectProcessMetrics(ctx)
		if err != nil {
			sm.logger.Warn("Failed to collect process metrics", "error", err)
		} else {
			metrics.Processes = procMetrics
		}
	}

	// Collect GPU metrics
	if sm.config.EnableGPUMonitoring {
		gpuMetrics, err := sm.collectGPUMetrics(ctx)
		if err != nil {
			sm.logger.Warn("Failed to collect GPU metrics", "error", err)
		} else {
			metrics.GPU = gpuMetrics
		}
	}

	// Collect load metrics
	loadMetrics, err := sm.collectLoadMetrics(ctx)
	if err != nil {
		sm.logger.Warn("Failed to collect load metrics", "error", err)
	} else {
		metrics.Load = loadMetrics
	}

	// Collect system info
	sysInfo, err := sm.collectSystemInfo(ctx)
	if err != nil {
		sm.logger.Warn("Failed to collect system info", "error", err)
	} else {
		metrics.System = sysInfo
	}

	// Collect application-specific metrics
	appMetrics, err := sm.collectApplicationMetrics(ctx)
	if err != nil {
		sm.logger.Warn("Failed to collect application metrics", "error", err)
	} else {
		metrics.ApplicationSpecific = appMetrics
	}

	sm.logger.Debug("Metrics collection completed",
		"duration", time.Since(startTime),
		"cpu_usage", metrics.CPU.UsagePercent,
		"memory_usage", metrics.Memory.UsedPercent)

	return metrics, nil
}

// Individual metric collection methods
func (sm *SystemMonitor) collectCPUMetrics(ctx context.Context) (CPUMetrics, error) {
	// CPU usage percentage
	cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		return CPUMetrics{}, fmt.Errorf("failed to get CPU usage: %w", err)
	}

	// Per-core CPU usage
	perCorePercent, err := cpu.PercentWithContext(ctx, time.Second, true)
	if err != nil {
		sm.logger.Warn("Failed to get per-core CPU usage", "error", err)
		perCorePercent = []float64{}
	}

	// CPU frequency
	cpuInfo, err := cpu.InfoWithContext(ctx)
	var frequency float64
	if err == nil && len(cpuInfo) > 0 {
		frequency = cpuInfo[0].Mhz
	}

	// Temperature (if available)
	var temperature float64
	if temp, err := sm.getCPUTemperature(ctx); err == nil {
		temperature = temp
	}

	// Process and thread counts
	processes, err := process.PidsWithContext(ctx)
	processCount := len(processes)
	threadCount := processCount // Simplified

	var usage float64
	if len(cpuPercent) > 0 {
		usage = cpuPercent[0]
	}

	return CPUMetrics{
		UsagePercent:    usage,
		CoreUsage:       perCorePercent,
		Frequency:       frequency,
		Temperature:     temperature,
		Processes:       processCount,
		Threads:         threadCount,
		ContextSwitches: 0, // Would need platform-specific implementation
		Interrupts:      0, // Would need platform-specific implementation
	}, nil
}

func (sm *SystemMonitor) collectMemoryMetrics(ctx context.Context) (MemoryMetrics, error) {
	vmem, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return MemoryMetrics{}, fmt.Errorf("failed to get memory info: %w", err)
	}

	swap, err := mem.SwapMemoryWithContext(ctx)
	if err != nil {
		sm.logger.Warn("Failed to get swap info", "error", err)
		swap = &mem.SwapMemoryStat{}
	}

	return MemoryMetrics{
		Total:       vmem.Total,
		Available:   vmem.Available,
		Used:        vmem.Used,
		UsedPercent: vmem.UsedPercent,
		Free:        vmem.Free,
		Buffers:     vmem.Buffers,
		Cached:      vmem.Cached,
		Swap: SwapMetrics{
			Total:       swap.Total,
			Used:        swap.Used,
			Free:        swap.Free,
			UsedPercent: swap.UsedPercent,
		},
	}, nil
}

func (sm *SystemMonitor) collectDiskMetrics(ctx context.Context) ([]DiskMetrics, error) {
	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get disk partitions: %w", err)
	}

	var diskMetrics []DiskMetrics

	for _, partition := range partitions {
		usage, err := disk.UsageWithContext(ctx, partition.Mountpoint)
		if err != nil {
			sm.logger.Warn("Failed to get disk usage", "partition", partition.Device, "error", err)
			continue
		}

		diskMetric := DiskMetrics{
			Device:      partition.Device,
			Mountpoint:  partition.Mountpoint,
			Fstype:      partition.Fstype,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
		}

		// Get I/O stats if available
		if ioStats, err := sm.getDiskIOStats(ctx, partition.Device); err == nil {
			diskMetric.IOStats = ioStats
		}

		diskMetrics = append(diskMetrics, diskMetric)
	}

	return diskMetrics, nil
}

func (sm *SystemMonitor) collectNetworkMetrics(ctx context.Context) (NetworkMetrics, error) {
	interfaces, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		return NetworkMetrics{}, fmt.Errorf("failed to get network interfaces: %w", err)
	}

	var netInterfaces []NetworkInterface
	var totalRx, totalTx uint64

	for _, iface := range interfaces {
		netInterface := NetworkInterface{
			Name:      iface.Name,
			RxBytes:   iface.BytesRecv,
			TxBytes:   iface.BytesSent,
			RxPackets: iface.PacketsRecv,
			TxPackets: iface.PacketsSent,
			RxErrors:  iface.Errin,
			TxErrors:  iface.Errout,
			RxDropped: iface.Dropin,
			TxDropped: iface.Dropout,
		}

		netInterfaces = append(netInterfaces, netInterface)
		totalRx += iface.BytesRecv
		totalTx += iface.BytesSent
	}

	// Get connection count
	connections, err := net.ConnectionsWithContext(ctx, "all")
	connectionCount := 0
	if err == nil {
		connectionCount = len(connections)
	}

	return NetworkMetrics{
		Interfaces:   netInterfaces,
		Connections:  connectionCount,
		TotalRxBytes: totalRx,
		TotalTxBytes: totalTx,
		// Rate calculations would require previous measurements
		TotalRxRate: 0,
		TotalTxRate: 0,
	}, nil
}

func (sm *SystemMonitor) collectProcessMetrics(ctx context.Context) ([]ProcessMetrics, error) {
	pids, err := process.PidsWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get process list: %w", err)
	}

	var processMetrics []ProcessMetrics

	// Limit to top processes by CPU/memory usage
	for i, pid := range pids {
		if i >= 10 { // Limit to top 10 processes
			break
		}

		proc, err := process.NewProcessWithContext(ctx, pid)
		if err != nil {
			continue
		}

		name, _ := proc.NameWithContext(ctx)
		cpuPercent, _ := proc.CPUPercentWithContext(ctx)
		memoryInfo, _ := proc.MemoryInfoWithContext(ctx)
		memoryPercent, _ := proc.MemoryPercentWithContext(ctx)
		status, _ := proc.StatusWithContext(ctx)
		numThreads, _ := proc.NumThreadsWithContext(ctx)
		createTime, _ := proc.CreateTimeWithContext(ctx)
		username, _ := proc.UsernameWithContext(ctx)

		var memoryMB float64
		if memoryInfo != nil {
			memoryMB = float64(memoryInfo.RSS) / 1024 / 1024
		}

		processMetric := ProcessMetrics{
			PID:           pid,
			Name:          name,
			CPUPercent:    cpuPercent,
			MemoryMB:      memoryMB,
			MemoryPercent: float64(memoryPercent),
			Status:        strings.Join(status, ","),
			NumThreads:    numThreads,
			CreateTime:    createTime,
			Username:      username,
		}

		processMetrics = append(processMetrics, processMetric)
	}

	return processMetrics, nil
}

func (sm *SystemMonitor) collectGPUMetrics(ctx context.Context) ([]GPUMetrics, error) {
	// This would require platform-specific implementations
	// For now, return empty slice
	return []GPUMetrics{}, nil
}

func (sm *SystemMonitor) collectLoadMetrics(ctx context.Context) (LoadMetrics, error) {
	loadAvg, err := load.AvgWithContext(ctx)
	if err != nil {
		return LoadMetrics{}, fmt.Errorf("failed to get load average: %w", err)
	}

	return LoadMetrics{
		Load1:  loadAvg.Load1,
		Load5:  loadAvg.Load5,
		Load15: loadAvg.Load15,
	}, nil
}

func (sm *SystemMonitor) collectSystemInfo(ctx context.Context) (SystemInfo, error) {
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		return SystemInfo{}, fmt.Errorf("failed to get host info: %w", err)
	}

	return SystemInfo{
		Hostname:        hostInfo.Hostname,
		Platform:        hostInfo.Platform,
		PlatformVersion: hostInfo.PlatformVersion,
		KernelVersion:   hostInfo.KernelVersion,
		Architecture:    hostInfo.KernelArch,
		Uptime:          hostInfo.Uptime,
		BootTime:        time.Unix(int64(hostInfo.BootTime), 0),
		Virtualization:  hostInfo.VirtualizationSystem,
	}, nil
}

func (sm *SystemMonitor) collectApplicationMetrics(ctx context.Context) (AppMetrics, error) {
	// Application-specific metrics would be collected here
	// This is a placeholder implementation
	return AppMetrics{
		ActiveWorkers:       runtime.NumCPU(),
		QueueDepth:          0,
		ProcessingRate:      0,
		ErrorRate:           0,
		CacheHitRate:        0,
		DatabaseConnections: 0,
		RedisConnections:    0,
		HeapSizeMB:         0,
		GoroutineCount:     runtime.NumGoroutine(),
	}, nil
}

// Helper methods for platform-specific implementations
func (sm *SystemMonitor) getCPUTemperature(ctx context.Context) (float64, error) {
	// This would need platform-specific implementation
	// For Linux, could read from /sys/class/thermal/thermal_zone*/temp
	// For macOS, could use sysctl
	// For Windows, could use WMI
	return 0, fmt.Errorf("temperature monitoring not implemented")
}

func (sm *SystemMonitor) getDiskIOStats(ctx context.Context, device string) (DiskIOStats, error) {
	// This would need platform-specific implementation
	// For Linux, could read from /proc/diskstats
	// For other platforms, would need different approaches
	return DiskIOStats{}, fmt.Errorf("disk I/O stats not implemented")
}

// Alert monitoring
func (sm *SystemMonitor) monitorAlerts(ctx context.Context) {
	defer sm.wg.Done()

	ticker := time.NewTicker(10 * time.Second) // Check alerts every 10 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sm.alertManager.ProcessPendingAlerts()

		case <-sm.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (sm *SystemMonitor) checkAlerts(metrics SystemMetrics) {
	// Check CPU usage
	if threshold, exists := sm.config.AlertThresholds["cpu_usage"]; exists {
		if metrics.CPU.UsagePercent > threshold {
			sm.alertManager.TriggerAlert(AlertCPU, "cpu_usage", metrics.CPU.UsagePercent, threshold,
				fmt.Sprintf("CPU usage is %.1f%%, above threshold of %.1f%%", metrics.CPU.UsagePercent, threshold))
		}
	}

	// Check memory usage
	if threshold, exists := sm.config.AlertThresholds["memory_usage"]; exists {
		if metrics.Memory.UsedPercent > threshold {
			sm.alertManager.TriggerAlert(AlertMemory, "memory_usage", metrics.Memory.UsedPercent, threshold,
				fmt.Sprintf("Memory usage is %.1f%%, above threshold of %.1f%%", metrics.Memory.UsedPercent, threshold))
		}
	}

	// Check disk usage
	if threshold, exists := sm.config.AlertThresholds["disk_usage"]; exists {
		for _, disk := range metrics.Disk {
			if disk.UsedPercent > threshold {
				sm.alertManager.TriggerAlert(AlertDisk, "disk_usage", disk.UsedPercent, threshold,
					fmt.Sprintf("Disk usage on %s is %.1f%%, above threshold of %.1f%%", disk.Mountpoint, disk.UsedPercent, threshold))
			}
		}
	}
}

// Data cleanup
func (sm *SystemMonitor) cleanupOldData(ctx context.Context) {
	defer sm.wg.Done()

	ticker := time.NewTicker(1 * time.Hour) // Cleanup every hour
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sm.dataStore.Cleanup()
			sm.alertManager.CleanupOldAlerts()

		case <-sm.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// Subscription management
func (sm *SystemMonitor) Subscribe(subscriber MetricSubscriber) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	sm.subscribers = append(sm.subscribers, subscriber)
}

func (sm *SystemMonitor) notifySubscribers(metrics SystemMetrics) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	for _, subscriber := range sm.subscribers {
		go subscriber.OnMetricsCollected(metrics)
	}
}

// Helper functions and constructors
func (sm *SystemMonitor) registerDefaultCollectors() {
	// Default collectors would be registered here
}

func NewAlertManager(thresholds map[string]float64, logger *slog.Logger) *AlertManager {
	return &AlertManager{
		thresholds: thresholds,
		alerts:     make([]SystemAlert, 0),
		callbacks:  make([]AlertCallback, 0),
		logger:     logger,
	}
}

func (am *AlertManager) TriggerAlert(alertType AlertType, metric string, value, threshold float64, message string) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	alert := SystemAlert{
		ID:        fmt.Sprintf("%s_%s_%d", alertType, metric, time.Now().Unix()),
		Type:      alertType,
		Severity:  am.calculateSeverity(value, threshold),
		Metric:    metric,
		Value:     value,
		Threshold: threshold,
		Message:   message,
		Timestamp: time.Now(),
		Resolved:  false,
	}

	am.alerts = append(am.alerts, alert)
	am.logger.Warn("System alert triggered", "alert", alert)

	// Notify callbacks
	for _, callback := range am.callbacks {
		go callback(alert)
	}
}

func (am *AlertManager) calculateSeverity(value, threshold float64) analytics.AlertSeverity {
	ratio := value / threshold
	switch {
	case ratio >= 2.0:
		return analytics.AlertCritical
	case ratio >= 1.5:
		return analytics.AlertSevereError
	case ratio >= 1.2:
		return analytics.AlertWarning
	default:
		return analytics.AlertInfo
	}
}

func (am *AlertManager) ProcessPendingAlerts() {
	// Process and potentially resolve alerts
}

func (am *AlertManager) CleanupOldAlerts() {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour)
	var activeAlerts []SystemAlert

	for _, alert := range am.alerts {
		if alert.Timestamp.After(cutoff) || !alert.Resolved {
			activeAlerts = append(activeAlerts, alert)
		}
	}

	am.alerts = activeAlerts
}

func NewMetricDataStore(retention time.Duration) *MetricDataStore {
	return &MetricDataStore{
		data:      make(map[string][]MetricPoint),
		retention: retention,
	}
}

func (mds *MetricDataStore) Store(key string, point MetricPoint) {
	mds.mutex.Lock()
	defer mds.mutex.Unlock()

	if _, exists := mds.data[key]; !exists {
		mds.data[key] = make([]MetricPoint, 0)
	}

	mds.data[key] = append(mds.data[key], point)
}

func (mds *MetricDataStore) Cleanup() {
	mds.mutex.Lock()
	defer mds.mutex.Unlock()

	cutoff := time.Now().Add(-mds.retention)

	for key, points := range mds.data {
		var activePoints []MetricPoint
		for _, point := range points {
			if point.Timestamp.After(cutoff) {
				activePoints = append(activePoints, point)
			}
		}
		mds.data[key] = activePoints
	}
}

// Execute system commands for enhanced monitoring
func (sm *SystemMonitor) ExecuteSystemCommand(ctx context.Context, command string) (string, error) {
	if !sm.config.IncludeSystemCommands {
		return "", fmt.Errorf("system commands are disabled")
	}

	// Validate allowed commands for security
	allowedCommands := []string{"htop", "top", "iostat", "vmstat", "netstat", "df", "free", "ps"}

	commandParts := strings.Fields(command)
	if len(commandParts) == 0 {
		return "", fmt.Errorf("empty command")
	}

	baseCommand := commandParts[0]
	allowed := false
	for _, allowedCmd := range allowedCommands {
		if baseCommand == allowedCmd {
			allowed = true
			break
		}
	}

	if !allowed {
		return "", fmt.Errorf("command not allowed: %s", baseCommand)
	}

	cmd := exec.CommandContext(ctx, commandParts[0], commandParts[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("command execution failed: %w", err)
	}

	return string(output), nil
}

// Default configuration
func DefaultMonitorConfig() MonitorConfig {
	return MonitorConfig{
		CollectionInterval:      5 * time.Second,
		RetentionPeriod:        24 * time.Hour,
		EnableProcessMonitoring: true,
		EnableNetworkMonitoring: true,
		EnableDiskMonitoring:    true,
		EnableGPUMonitoring:     false,
		IncludeSystemCommands:   true,
		AlertThresholds: map[string]float64{
			"cpu_usage":    80.0,
			"memory_usage": 85.0,
			"disk_usage":   90.0,
		},
	}
}