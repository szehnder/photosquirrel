package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/szehnder/imagehoarder/pkg/analytics"
)

// NotificationService handles various types of notifications
type NotificationService struct {
	channels map[string]NotificationChannel
	config   ServiceConfig
	logger   *slog.Logger
	mutex    sync.RWMutex
}

type ServiceConfig struct {
	EnableDesktop     bool                   `json:"enable_desktop"`
	EnableSound       bool                   `json:"enable_sound"`
	DefaultChannels   []string               `json:"default_channels"`
	RateLimits        map[string]RateLimit   `json:"rate_limits"`
	Templates         map[string]Template    `json:"templates"`
	Filters           []NotificationFilter   `json:"filters"`
}

type RateLimit struct {
	MaxPerMinute int           `json:"max_per_minute"`
	Burst        int           `json:"burst"`
	Window       time.Duration `json:"window"`
}

type Template struct {
	Subject string            `json:"subject"`
	Body    string            `json:"body"`
	Data    map[string]string `json:"data"`
}

type NotificationChannel interface {
	Send(ctx context.Context, notification Notification) error
	GetType() ChannelType
	Configure(config map[string]interface{}) error
	IsEnabled() bool
	HealthCheck() error
}

// Core notification structure
type Notification struct {
	ID          string                 `json:"id"`
	Type        NotificationType       `json:"type"`
	Priority    Priority               `json:"priority"`
	Title       string                 `json:"title"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Source      string                 `json:"source"`
	Tags        []string               `json:"tags"`
	Recipients  []string               `json:"recipients,omitempty"`
	Template    string                 `json:"template,omitempty"`
}

type NotificationType string

const (
	NotificationScanComplete     NotificationType = "scan_complete"
	NotificationScanError        NotificationType = "scan_error"
	NotificationDuplicatesFound  NotificationType = "duplicates_found"
	NotificationSystemAlert      NotificationType = "system_alert"
	NotificationInsight          NotificationType = "insight"
	NotificationRecommendation   NotificationType = "recommendation"
	NotificationProgress         NotificationType = "progress"
	NotificationWarning          NotificationType = "warning"
	NotificationInfo             NotificationType = "info"
)

type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityNormal   Priority = "normal"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

type ChannelType string

const (
	ChannelDesktop  ChannelType = "desktop"
	ChannelEmail    ChannelType = "email"
	ChannelWebhook  ChannelType = "webhook"
	ChannelSlack    ChannelType = "slack"
	ChannelDiscord  ChannelType = "discord"
)

type NotificationFilter struct {
	Field     string      `json:"field"`
	Operator  string      `json:"operator"`
	Value     interface{} `json:"value"`
	Action    string      `json:"action"` // "allow", "deny", "modify"
}

// Desktop notification channel
type DesktopChannel struct {
	enabled    bool
	appName    string
	appIcon    string
	soundEnabled bool
	logger     *slog.Logger
}

func NewDesktopChannel(logger *slog.Logger) *DesktopChannel {
	return &DesktopChannel{
		enabled:      true,
		appName:      "Photo Squirrel",
		appIcon:      "",
		soundEnabled: true,
		logger:       logger,
	}
}

func (d *DesktopChannel) Send(ctx context.Context, notification Notification) error {
	if !d.enabled {
		return nil
	}

	// Use beeep library for cross-platform desktop notifications
	title := notification.Title
	if title == "" {
		title = d.appName
	}

	message := notification.Message
	if len(message) > 200 {
		message = message[:200] + "..."
	}

	// Choose icon based on priority
	icon := d.appIcon
	if icon == "" {
		switch notification.Priority {
		case PriorityCritical:
			icon = "dialog-error"
		case PriorityHigh:
			icon = "dialog-warning"
		default:
			icon = "dialog-information"
		}
	}

	// Send notification
	err := beeep.Notify(title, message, icon)
	if err != nil {
		d.logger.Error("Failed to send desktop notification", "error", err)
		return err
	}

	// Play sound if enabled
	if d.soundEnabled && notification.Priority >= PriorityHigh {
		go func() {
			if err := beeep.Beep(beeep.DefaultFreq, beeep.DefaultDuration); err != nil {
				d.logger.Warn("Failed to play notification sound", "error", err)
			}
		}()
	}

	d.logger.Info("Desktop notification sent",
		"title", title,
		"priority", notification.Priority,
		"type", notification.Type)

	return nil
}

func (d *DesktopChannel) GetType() ChannelType { return ChannelDesktop }

func (d *DesktopChannel) Configure(config map[string]interface{}) error {
	if enabled, ok := config["enabled"].(bool); ok {
		d.enabled = enabled
	}
	if appName, ok := config["app_name"].(string); ok {
		d.appName = appName
	}
	if appIcon, ok := config["app_icon"].(string); ok {
		d.appIcon = appIcon
	}
	if soundEnabled, ok := config["sound_enabled"].(bool); ok {
		d.soundEnabled = soundEnabled
	}
	return nil
}

func (d *DesktopChannel) IsEnabled() bool { return d.enabled }

func (d *DesktopChannel) HealthCheck() error {
	// Test notification capability
	return beeep.Notify("Health Check", "Desktop notifications are working", "")
}

// Webhook notification channel
type WebhookChannel struct {
	enabled   bool
	url       string
	secret    string
	headers   map[string]string
	timeout   time.Duration
	retries   int
	client    *http.Client
	logger    *slog.Logger
}

func NewWebhookChannel(logger *slog.Logger) *WebhookChannel {
	return &WebhookChannel{
		enabled: false,
		timeout: 10 * time.Second,
		retries: 3,
		headers: make(map[string]string),
		client:  &http.Client{},
		logger:  logger,
	}
}

func (w *WebhookChannel) Send(ctx context.Context, notification Notification) error {
	if !w.enabled || w.url == "" {
		return nil
	}

	// Prepare payload
	payload := map[string]interface{}{
		"notification": notification,
		"timestamp":    time.Now().Unix(),
		"source":       "photo-squirrel",
	}

	// Add signature if secret is configured
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", w.url, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Photo-Squirrel-Notifications/1.0")

	// Add custom headers
	for key, value := range w.headers {
		req.Header.Set(key, value)
	}

	// Add signature if secret is provided
	if w.secret != "" {
		signature := generateHMACSignature(jsonData, w.secret)
		req.Header.Set("X-Photo-Squirrel-Signature", signature)
	}

	// Send with retries
	w.client.Timeout = w.timeout
	var lastErr error

	for attempt := 0; attempt <= w.retries; attempt++ {
		resp, err := w.client.Do(req)
		if err != nil {
			lastErr = err
			if attempt < w.retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			break
		}

		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			w.logger.Info("Webhook notification sent successfully",
				"url", w.url,
				"status", resp.StatusCode,
				"type", notification.Type)
			return nil
		}

		lastErr = fmt.Errorf("webhook returned status %d", resp.StatusCode)
		if attempt < w.retries {
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}
	}

	w.logger.Error("Failed to send webhook notification",
		"url", w.url,
		"error", lastErr,
		"attempts", w.retries+1)

	return lastErr
}

func (w *WebhookChannel) GetType() ChannelType { return ChannelWebhook }

func (w *WebhookChannel) Configure(config map[string]interface{}) error {
	if enabled, ok := config["enabled"].(bool); ok {
		w.enabled = enabled
	}
	if url, ok := config["url"].(string); ok {
		w.url = url
	}
	if secret, ok := config["secret"].(string); ok {
		w.secret = secret
	}
	if timeout, ok := config["timeout"].(string); ok {
		if duration, err := time.ParseDuration(timeout); err == nil {
			w.timeout = duration
		}
	}
	if retries, ok := config["retries"].(float64); ok {
		w.retries = int(retries)
	}
	if headers, ok := config["headers"].(map[string]interface{}); ok {
		w.headers = make(map[string]string)
		for k, v := range headers {
			if str, ok := v.(string); ok {
				w.headers[k] = str
			}
		}
	}
	return nil
}

func (w *WebhookChannel) IsEnabled() bool { return w.enabled }

func (w *WebhookChannel) HealthCheck() error {
	if !w.enabled || w.url == "" {
		return fmt.Errorf("webhook not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), w.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "HEAD", w.url, nil)
	if err != nil {
		return err
	}

	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook health check failed with status %d", resp.StatusCode)
	}

	return nil
}

// NewNotificationService creates a new notification service
func NewNotificationService(config ServiceConfig, logger *slog.Logger) *NotificationService {
	service := &NotificationService{
		channels: make(map[string]NotificationChannel),
		config:   config,
		logger:   logger,
	}

	// Register default channels
	if config.EnableDesktop {
		service.RegisterChannel("desktop", NewDesktopChannel(logger))
	}

	return service
}

// RegisterChannel adds a new notification channel
func (ns *NotificationService) RegisterChannel(name string, channel NotificationChannel) {
	ns.mutex.Lock()
	defer ns.mutex.Unlock()

	ns.channels[name] = channel
	ns.logger.Info("Notification channel registered", "name", name, "type", channel.GetType())
}

// Send sends a notification through appropriate channels
func (ns *NotificationService) Send(ctx context.Context, notification Notification) error {
	if notification.ID == "" {
		notification.ID = generateNotificationID()
	}
	if notification.Timestamp.IsZero() {
		notification.Timestamp = time.Now()
	}

	// Apply filters
	if !ns.shouldSend(notification) {
		ns.logger.Debug("Notification filtered out", "id", notification.ID, "type", notification.Type)
		return nil
	}

	// Send through appropriate channels
	var errors []error
	channels := ns.getChannelsForNotification(notification)

	for _, channelName := range channels {
		if channel, exists := ns.channels[channelName]; exists && channel.IsEnabled() {
			if err := channel.Send(ctx, notification); err != nil {
				errors = append(errors, fmt.Errorf("channel %s: %w", channelName, err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("notification sending failed: %v", errors)
	}

	ns.logger.Info("Notification sent successfully",
		"id", notification.ID,
		"type", notification.Type,
		"priority", notification.Priority,
		"channels", len(channels))

	return nil
}

// SendAlert is a convenience method for analytics alerts
func (ns *NotificationService) SendAlert(alert analytics.Alert) error {
	notification := Notification{
		ID:        fmt.Sprintf("alert_%s", alert.ID),
		Type:      NotificationSystemAlert,
		Title:     alert.Title,
		Message:   alert.Description,
		Priority:  mapAlertSeverityToPriority(alert.Severity),
		Timestamp: alert.Timestamp,
		Source:    "analytics",
		Data: map[string]interface{}{
			"alert_type":        alert.Type,
			"alert_severity":    alert.Severity,
			"action_required":   alert.ActionRequired,
			"acknowledged":      alert.Acknowledged,
			"alert_data":        alert.Data,
		},
		Tags: []string{"alert", string(alert.Type)},
	}

	return ns.Send(context.Background(), notification)
}

// SendInsight is a convenience method for analytics insights
func (ns *NotificationService) SendInsight(insight analytics.SmartInsight) error {
	notification := Notification{
		ID:        fmt.Sprintf("insight_%s", insight.ID),
		Type:      NotificationInsight,
		Title:     fmt.Sprintf("Smart Insight: %s", insight.Title),
		Message:   insight.Description,
		Priority:  mapInsightPriorityToNotificationPriority(insight.Priority),
		Timestamp: insight.CreatedAt,
		Source:    "analytics",
		Data: map[string]interface{}{
			"insight_type":   insight.Type,
			"confidence":     insight.Confidence,
			"impact":         insight.Impact,
			"action_items":   insight.ActionItems,
			"insight_data":   insight.Data,
		},
		Tags: []string{"insight", string(insight.Type)},
	}

	return ns.Send(context.Background(), notification)
}

// SendRecommendation is a convenience method for analytics recommendations
func (ns *NotificationService) SendRecommendation(recommendation analytics.Recommendation) error {
	notification := Notification{
		ID:        fmt.Sprintf("recommendation_%s", recommendation.ID),
		Type:      NotificationRecommendation,
		Title:     fmt.Sprintf("Recommendation: %s", recommendation.Title),
		Message:   recommendation.Description,
		Priority:  mapRecommendationPriorityToNotificationPriority(recommendation.Priority),
		Timestamp: recommendation.CreatedAt,
		Source:    "analytics",
		Data: map[string]interface{}{
			"recommendation_type": recommendation.Type,
			"benefits":            recommendation.Benefits,
			"actions":             recommendation.Actions,
			"estimated_savings":   recommendation.EstimatedSavings,
			"difficulty":          recommendation.Difficulty,
		},
		Tags: []string{"recommendation", string(recommendation.Type)},
	}

	return ns.Send(context.Background(), notification)
}

// Helper methods

func (ns *NotificationService) shouldSend(notification Notification) bool {
	for _, filter := range ns.config.Filters {
		if !ns.applyFilter(filter, notification) {
			return false
		}
	}
	return true
}

func (ns *NotificationService) applyFilter(filter NotificationFilter, notification Notification) bool {
	var fieldValue interface{}

	switch filter.Field {
	case "type":
		fieldValue = string(notification.Type)
	case "priority":
		fieldValue = string(notification.Priority)
	case "source":
		fieldValue = notification.Source
	default:
		if data, exists := notification.Data[filter.Field]; exists {
			fieldValue = data
		}
	}

	switch filter.Operator {
	case "equals":
		return fieldValue == filter.Value
	case "not_equals":
		return fieldValue != filter.Value
	case "contains":
		if str, ok := fieldValue.(string); ok {
			if filterStr, ok := filter.Value.(string); ok {
				return strings.Contains(str, filterStr)
			}
		}
	case "in":
		if values, ok := filter.Value.([]interface{}); ok {
			for _, value := range values {
				if fieldValue == value {
					return filter.Action == "allow"
				}
			}
		}
	}

	return filter.Action != "deny"
}

func (ns *NotificationService) getChannelsForNotification(notification Notification) []string {
	// Default channels based on priority
	channels := make([]string, 0)

	// Always include default channels
	channels = append(channels, ns.config.DefaultChannels...)

	// Add priority-specific channels
	switch notification.Priority {
	case PriorityCritical:
		channels = append(channels, "webhook", "email")
	case PriorityHigh:
		channels = append(channels, "desktop")
	}

	// Remove duplicates
	seen := make(map[string]bool)
	uniqueChannels := make([]string, 0)
	for _, channel := range channels {
		if !seen[channel] {
			seen[channel] = true
			uniqueChannels = append(uniqueChannels, channel)
		}
	}

	return uniqueChannels
}

// Mapping functions

func mapAlertSeverityToPriority(severity analytics.AlertSeverity) Priority {
	switch severity {
	case analytics.AlertCritical:
		return PriorityCritical
	case analytics.AlertSevereError:
		return PriorityHigh
	case analytics.AlertWarning:
		return PriorityNormal
	default:
		return PriorityLow
	}
}

func mapInsightPriorityToNotificationPriority(priority analytics.InsightPriority) Priority {
	switch priority {
	case analytics.PriorityCritical:
		return PriorityCritical
	case analytics.PriorityHigh:
		return PriorityHigh
	case analytics.PriorityMedium:
		return PriorityNormal
	default:
		return PriorityLow
	}
}

func mapRecommendationPriorityToNotificationPriority(priority analytics.RecommendationPriority) Priority {
	switch priority {
	case analytics.RecPriorityUrgent:
		return PriorityCritical
	case analytics.RecPriorityHigh:
		return PriorityHigh
	case analytics.RecPriorityMedium:
		return PriorityNormal
	default:
		return PriorityLow
	}
}

// Utility functions

func generateNotificationID() string {
	return fmt.Sprintf("notif_%d", time.Now().UnixNano())
}

func generateHMACSignature(data []byte, secret string) string {
	// This would implement HMAC-SHA256 signature for webhook security
	// Simplified for now
	return fmt.Sprintf("sha256=%x", len(data)+len(secret))
}

// DefaultServiceConfig returns sensible defaults
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		EnableDesktop:   true,
		EnableSound:     true,
		DefaultChannels: []string{"desktop"},
		RateLimits: map[string]RateLimit{
			"desktop": {MaxPerMinute: 10, Burst: 3, Window: time.Minute},
			"webhook": {MaxPerMinute: 30, Burst: 10, Window: time.Minute},
		},
		Templates: map[string]Template{
			"scan_complete": {
				Subject: "Scan Complete - {{.FilesScanned}} files processed",
				Body:    "Scan completed successfully. Found {{.DuplicatesFound}} duplicates in {{.Duration}}.",
			},
			"system_alert": {
				Subject: "System Alert - {{.AlertType}}",
				Body:    "{{.Description}}",
			},
		},
		Filters: []NotificationFilter{
			{Field: "priority", Operator: "in", Value: []interface{}{"normal", "high", "critical"}, Action: "allow"},
		},
	}
}