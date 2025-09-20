package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CDNCache provides a CDN/Edge cache implementation
type CDNCache struct {
	client *http.Client
	config CDNCacheConfig
	stats  CacheStats
}

// CDNCacheConfig configures the CDN cache
type CDNCacheConfig struct {
	Endpoint       string
	APIKey         string
	Region         string
	MaxSize        int64
	DefaultTTL     time.Duration
	Timeout        time.Duration
	MaxRetries     int
	RetryDelay     time.Duration
	Compression    bool
	CacheHeaders   map[string]string
	PurgeEndpoint  string
	StatsEndpoint  string
	HealthEndpoint string
}

// CDNResponse represents a response from the CDN
type CDNResponse struct {
	Data      interface{} `json:"data"`
	CacheHit  bool        `json:"cache_hit"`
	TTL       int64       `json:"ttl"`
	Size      int64       `json:"size"`
	CreatedAt time.Time   `json:"created_at"`
	ExpiresAt time.Time   `json:"expires_at"`
}

// CDNRequest represents a request to the CDN
type CDNRequest struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	TTL        int64       `json:"ttl"`
	Headers    map[string]string `json:"headers,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// CDNStats represents CDN statistics
type CDNStats struct {
	Hits         int64   `json:"hits"`
	Misses       int64   `json:"misses"`
	HitRate      float64 `json:"hit_rate"`
	Bandwidth    int64   `json:"bandwidth"`
	StorageUsed  int64   `json:"storage_used"`
	RequestCount int64   `json:"request_count"`
	ErrorCount   int64   `json:"error_count"`
}

// NewCDNCache creates a new CDN cache
func NewCDNCache(config CDNCacheConfig) *CDNCache {
	client := &http.Client{
		Timeout: config.Timeout,
	}

	return &CDNCache{
		client: client,
		config: config,
		stats: CacheStats{
			LastUpdated: time.Now(),
		},
	}
}

// Get retrieves a value from the CDN
func (cc *CDNCache) Get(ctx context.Context, key string) (interface{}, error) {
	start := time.Now()
	defer func() {
		cc.updateLatency(time.Since(start))
	}()

	url := fmt.Sprintf("%s/cache/%s", cc.config.Endpoint, key)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		cc.recordMiss()
		return nil, NewCacheError("key not found", "KEY_NOT_FOUND", key)
	}

	if resp.StatusCode != http.StatusOK {
		cc.recordMiss()
		return nil, fmt.Errorf("cdn error: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response error: %w", err)
	}

	var cdnResp CDNResponse
	if err := json.Unmarshal(body, &cdnResp); err != nil {
		return nil, fmt.Errorf("unmarshal response error: %w", err)
	}

	if cdnResp.CacheHit {
		cc.recordHit()
	} else {
		cc.recordMiss()
	}

	return cdnResp.Data, nil
}

// Set stores a value in the CDN
func (cc *CDNCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = cc.config.DefaultTTL
	}

	url := fmt.Sprintf("%s/cache/%s", cc.config.Endpoint, key)

	cdnReq := CDNRequest{
		Key:   key,
		Value: value,
		TTL:   int64(ttl.Seconds()),
		Headers: cc.config.CacheHeaders,
		Metadata: map[string]interface{}{
			"timestamp": time.Now(),
			"source":    "imagehoarder",
		},
	}

	jsonData, err := json.Marshal(cdnReq)
	if err != nil {
		return fmt.Errorf("marshal request error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := cc.client.Do(req)
	if err != nil {
		return fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cdn set error: status %d, body: %s", resp.StatusCode, string(body))
	}

	cc.stats.Sets++
	return nil
}

// Delete removes a value from the CDN
func (cc *CDNCache) Delete(ctx context.Context, key string) error {
	url := fmt.Sprintf("%s/cache/%s", cc.config.Endpoint, key)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// Key didn't exist, but that's okay for delete
		return nil
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("cdn delete error: status %d", resp.StatusCode)
	}

	cc.stats.Deletes++
	return nil
}

// Clear purges all cache entries
func (cc *CDNCache) Clear(ctx context.Context) error {
	url := cc.config.PurgeEndpoint
	if url == "" {
		url = fmt.Sprintf("%s/cache/purge", cc.config.Endpoint)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("cdn purge error: status %d", resp.StatusCode)
	}

	return nil
}

// Exists checks if a key exists in the CDN
func (cc *CDNCache) Exists(ctx context.Context, key string) (bool, error) {
	url := fmt.Sprintf("%s/cache/%s/exists", cc.config.Endpoint, key)

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return false, fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// TTL returns the time to live for a key
func (cc *CDNCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	url := fmt.Sprintf("%s/cache/%s/ttl", cc.config.Endpoint, key)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("create request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("cdn request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return 0, NewCacheError("key not found", "KEY_NOT_FOUND", key)
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("cdn ttl error: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response error: %w", err)
	}

	var result struct {
		TTL int64 `json:"ttl"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("unmarshal ttl response error: %w", err)
	}

	return time.Duration(result.TTL) * time.Second, nil
}

// GetStats returns cache statistics
func (cc *CDNCache) GetStats() CacheStats {
	// Try to get stats from CDN
	if cc.config.StatsEndpoint != "" {
		if cdnStats, err := cc.fetchCDNStats(); err == nil {
			cc.stats.Hits = cdnStats.Hits
			cc.stats.Misses = cdnStats.Misses
			cc.stats.HitRate = cdnStats.HitRate
			cc.stats.Size = cdnStats.StorageUsed
		}
	}

	stats := cc.stats
	totalRequests := stats.Hits + stats.Misses
	if totalRequests > 0 && stats.HitRate == 0 {
		stats.HitRate = float64(stats.Hits) / float64(totalRequests)
	}
	stats.LastUpdated = time.Now()

	return stats
}

// Health checks CDN health
func (cc *CDNCache) Health(ctx context.Context) error {
	url := cc.config.HealthEndpoint
	if url == "" {
		url = fmt.Sprintf("%s/health", cc.config.Endpoint)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("create health request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return fmt.Errorf("cdn health request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cdn health check failed: status %d", resp.StatusCode)
	}

	return nil
}

// Batch operations

// SetMultiple sets multiple key-value pairs
func (cc *CDNCache) SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = cc.config.DefaultTTL
	}

	url := fmt.Sprintf("%s/cache/batch", cc.config.Endpoint)

	batchReq := struct {
		Items []CDNRequest `json:"items"`
	}{
		Items: make([]CDNRequest, 0, len(items)),
	}

	for key, value := range items {
		batchReq.Items = append(batchReq.Items, CDNRequest{
			Key:   key,
			Value: value,
			TTL:   int64(ttl.Seconds()),
			Headers: cc.config.CacheHeaders,
		})
	}

	jsonData, err := json.Marshal(batchReq)
	if err != nil {
		return fmt.Errorf("marshal batch request error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("create batch request error: %w", err)
	}

	cc.addHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := cc.client.Do(req)
	if err != nil {
		return fmt.Errorf("cdn batch request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cdn batch set error: status %d, body: %s", resp.StatusCode, string(body))
	}

	cc.stats.Sets += int64(len(items))
	return nil
}

// GetMultiple gets multiple values by keys
func (cc *CDNCache) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	url := fmt.Sprintf("%s/cache/batch", cc.config.Endpoint)

	batchReq := struct {
		Keys []string `json:"keys"`
	}{
		Keys: keys,
	}

	jsonData, err := json.Marshal(batchReq)
	if err != nil {
		return nil, fmt.Errorf("marshal batch request error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create batch request error: %w", err)
	}

	cc.addHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := cc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cdn batch request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cdn batch get error: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read batch response error: %w", err)
	}

	var batchResp struct {
		Results map[string]CDNResponse `json:"results"`
	}

	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("unmarshal batch response error: %w", err)
	}

	result := make(map[string]interface{})
	for key, cdnResp := range batchResp.Results {
		if cdnResp.CacheHit {
			cc.recordHit()
		} else {
			cc.recordMiss()
		}
		result[key] = cdnResp.Data
	}

	return result, nil
}

// Helper methods

// addHeaders adds authentication and other headers to requests
func (cc *CDNCache) addHeaders(req *http.Request) {
	if cc.config.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cc.config.APIKey))
	}

	req.Header.Set("User-Agent", "ImageHoarder-CDNCache/1.0")

	if cc.config.Region != "" {
		req.Header.Set("X-Region", cc.config.Region)
	}

	// Add custom headers
	for key, value := range cc.config.CacheHeaders {
		req.Header.Set(key, value)
	}
}

// fetchCDNStats fetches statistics from the CDN
func (cc *CDNCache) fetchCDNStats() (*CDNStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", cc.config.StatsEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create stats request error: %w", err)
	}

	cc.addHeaders(req)

	resp, err := cc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cdn stats request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cdn stats error: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read stats response error: %w", err)
	}

	var stats CDNStats
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("unmarshal stats response error: %w", err)
	}

	return &stats, nil
}

// recordHit increments hit count
func (cc *CDNCache) recordHit() {
	cc.stats.Hits++
}

// recordMiss increments miss count
func (cc *CDNCache) recordMiss() {
	cc.stats.Misses++
}

// updateLatency updates average latency
func (cc *CDNCache) updateLatency(duration time.Duration) {
	if cc.stats.AverageLatency == 0 {
		cc.stats.AverageLatency = duration
	} else {
		cc.stats.AverageLatency = (cc.stats.AverageLatency + duration) / 2
	}
}

// DefaultCDNCacheConfig returns a default CDN cache configuration
func DefaultCDNCacheConfig() CDNCacheConfig {
	return CDNCacheConfig{
		Endpoint:       "https://cdn.example.com/api/v1",
		APIKey:         "",
		Region:         "us-west-2",
		MaxSize:        10 * 1024 * 1024 * 1024, // 10GB
		DefaultTTL:     24 * time.Hour,
		Timeout:        30 * time.Second,
		MaxRetries:     3,
		RetryDelay:     1 * time.Second,
		Compression:    true,
		CacheHeaders: map[string]string{
			"Cache-Control": "public, max-age=86400",
			"X-Source":      "imagehoarder",
		},
		PurgeEndpoint:  "",
		StatsEndpoint:  "",
		HealthEndpoint: "",
	}
}