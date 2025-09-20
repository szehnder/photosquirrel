<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { writable } from 'svelte/store';

	// WebSocket connection for real-time updates
	let ws: WebSocket | null = null;
	let connectionStatus = writable<'connecting' | 'connected' | 'disconnected'>('disconnected');
	let lastUpdate = writable<Date | null>(null);

	// Real-time data stores
	let systemMetrics = writable<SystemMetrics | null>(null);
	let queueStatus = writable<QueueStatus | null>(null);
	let currentScan = writable<CurrentScanStatus | null>(null);
	let recentActivity = writable<ActivityEvent[]>([]);
	let alerts = writable<Alert[]>([]);

	// Dashboard configuration
	let refreshInterval = 2000; // 2 seconds
	let chartUpdateInterval = 5000; // 5 seconds
	let maxActivityEvents = 20;
	let showSystemDetails = true;
	let showQueueDetails = true;
	let showAlerts = true;

	// Chart data for historical metrics
	let cpuHistory = writable<ChartDataPoint[]>([]);
	let memoryHistory = writable<ChartDataPoint[]>([]);
	let throughputHistory = writable<ChartDataPoint[]>([]);

	interface SystemMetrics {
		cpu_usage_percent: number;
		memory_usage_percent: number;
		memory_usage_mb: number;
		disk_usage_percent: number;
		disk_free_gb: number;
		active_workers: number;
		network_io_kbps: number;
		temperature_celsius?: number;
	}

	interface QueueStatus {
		total_queued: number;
		total_processing: number;
		processing_rate: number;
		average_wait_time: number; // duration in nanoseconds
		queue_health: string;
	}

	interface CurrentScanStatus {
		scan_id: string;
		status: string;
		progress: number;
		current_file: string;
		files_processed: number;
		files_total: number;
		duplicates_found: number;
		start_time: string;
		elapsed_time: number; // duration in nanoseconds
		estimated_time_remaining: number; // duration in nanoseconds
		throughput_mbps: number;
		error_count: number;
		last_error?: string;
	}

	interface ActivityEvent {
		timestamp: string;
		type: string;
		description: string;
		data?: Record<string, any>;
		severity: 'info' | 'warning' | 'error' | 'critical';
	}

	interface Alert {
		id: string;
		type: string;
		severity: 'info' | 'warning' | 'error' | 'critical';
		title: string;
		description: string;
		timestamp: string;
		acknowledged: boolean;
		action_required: boolean;
		data?: Record<string, any>;
	}

	interface ChartDataPoint {
		timestamp: Date;
		value: number;
	}

	// Component lifecycle
	onMount(() => {
		connectWebSocket();
		setupChartUpdates();
	});

	onDestroy(() => {
		disconnectWebSocket();
	});

	// WebSocket connection management
	function connectWebSocket() {
		const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
		const wsUrl = `${protocol}//${window.location.host}/ws/dashboard`;

		connectionStatus.set('connecting');

		try {
			ws = new WebSocket(wsUrl);

			ws.onopen = () => {
				connectionStatus.set('connected');
				console.log('Dashboard WebSocket connected');

				// Subscribe to relevant message types
				ws?.send(JSON.stringify({
					type: 'subscribe',
					data: {
						type: 'metrics',
						filters: {}
					}
				}));

				ws?.send(JSON.stringify({
					type: 'subscribe',
					data: {
						type: 'progress',
						filters: {}
					}
				}));

				ws?.send(JSON.stringify({
					type: 'subscribe',
					data: {
						type: 'alert',
						filters: {}
					}
				}));
			};

			ws.onmessage = (event) => {
				handleWebSocketMessage(event);
			};

			ws.onclose = () => {
				connectionStatus.set('disconnected');
				console.log('Dashboard WebSocket disconnected');

				// Attempt to reconnect after 3 seconds
				setTimeout(() => {
					if (document.visibilityState === 'visible') {
						connectWebSocket();
					}
				}, 3000);
			};

			ws.onerror = (error) => {
				console.error('Dashboard WebSocket error:', error);
				connectionStatus.set('disconnected');
			};

		} catch (error) {
			console.error('Failed to create WebSocket connection:', error);
			connectionStatus.set('disconnected');
		}
	}

	function disconnectWebSocket() {
		if (ws) {
			ws.close();
			ws = null;
		}
	}

	function handleWebSocketMessage(event: MessageEvent) {
		try {
			const message = JSON.parse(event.data);
			lastUpdate.set(new Date());

			switch (message.type) {
				case 'metrics':
					updateMetrics(message.data);
					break;
				case 'progress':
					updateProgress(message.data);
					break;
				case 'alert':
					addAlert(message.data);
					break;
				case 'event':
					addActivityEvent(message.data);
					break;
				case 'heartbeat':
					// Update connection status
					lastUpdate.set(new Date());
					break;
			}
		} catch (error) {
			console.error('Failed to parse WebSocket message:', error);
		}
	}

	function updateMetrics(data: any) {
		if (data.system_metrics) {
			systemMetrics.set(data.system_metrics);
			addToHistory(cpuHistory, data.system_metrics.cpu_usage_percent);
			addToHistory(memoryHistory, data.system_metrics.memory_usage_percent);
		}

		if (data.queue_status) {
			queueStatus.set(data.queue_status);
		}

		if (data.current_scan) {
			currentScan.set(data.current_scan);
			if (data.current_scan.throughput_mbps) {
				addToHistory(throughputHistory, data.current_scan.throughput_mbps);
			}
		}

		if (data.recent_activity) {
			recentActivity.set(data.recent_activity.slice(-maxActivityEvents));
		}

		if (data.alerts) {
			alerts.set(data.alerts);
		}
	}

	function updateProgress(data: CurrentScanStatus) {
		currentScan.set(data);
		if (data.throughput_mbps) {
			addToHistory(throughputHistory, data.throughput_mbps);
		}
	}

	function addAlert(alert: Alert) {
		alerts.update(currentAlerts => {
			const updated = [alert, ...currentAlerts];
			return updated.slice(0, 10); // Keep only last 10 alerts
		});
	}

	function addActivityEvent(event: ActivityEvent) {
		recentActivity.update(events => {
			const updated = [event, ...events];
			return updated.slice(0, maxActivityEvents);
		});
	}

	function addToHistory(store: any, value: number) {
		store.update((history: ChartDataPoint[]) => {
			const updated = [
				...history,
				{ timestamp: new Date(), value }
			];
			// Keep only last 60 data points (5 minutes at 5-second intervals)
			return updated.slice(-60);
		});
	}

	function setupChartUpdates() {
		// This would be replaced with actual chart updates
		// For now, just log when we would update charts
		setInterval(() => {
			// Update chart visualizations
			console.log('Updating charts with latest data');
		}, chartUpdateInterval);
	}

	// UI helper functions
	function formatDuration(nanoseconds: number): string {
		const seconds = nanoseconds / 1e9;
		if (seconds < 60) return `${Math.round(seconds)}s`;
		if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
		return `${Math.round(seconds / 3600)}h`;
	}

	function formatBytes(bytes: number): string {
		const units = ['B', 'KB', 'MB', 'GB', 'TB'];
		let size = bytes;
		let unitIndex = 0;

		while (size >= 1024 && unitIndex < units.length - 1) {
			size /= 1024;
			unitIndex++;
		}

		return `${size.toFixed(1)} ${units[unitIndex]}`;
	}

	function formatRate(rate: number): string {
		if (rate >= 1000000) return `${(rate / 1000000).toFixed(1)}M/s`;
		if (rate >= 1000) return `${(rate / 1000).toFixed(1)}K/s`;
		return `${rate.toFixed(1)}/s`;
	}

	function getStatusColor(status: string): string {
		switch (status.toLowerCase()) {
			case 'healthy':
			case 'good':
			case 'completed':
				return 'text-green-600';
			case 'warning':
			case 'degraded':
				return 'text-yellow-600';
			case 'error':
			case 'critical':
			case 'failed':
				return 'text-red-600';
			case 'processing':
			case 'scanning':
				return 'text-blue-600';
			default:
				return 'text-gray-600';
		}
	}

	function getSeverityColor(severity: string): string {
		switch (severity) {
			case 'critical':
				return 'bg-red-100 text-red-800 border-red-200';
			case 'error':
				return 'bg-red-50 text-red-700 border-red-200';
			case 'warning':
				return 'bg-yellow-50 text-yellow-700 border-yellow-200';
			case 'info':
			default:
				return 'bg-blue-50 text-blue-700 border-blue-200';
		}
	}

	function acknowledgeAlert(alertId: string) {
		alerts.update(currentAlerts =>
			currentAlerts.map(alert =>
				alert.id === alertId ? { ...alert, acknowledged: true } : alert
			)
		);

		// Send acknowledgment to server
		ws?.send(JSON.stringify({
			type: 'acknowledge_alert',
			data: { alert_id: alertId }
		}));
	}
</script>

<div class="real-time-dashboard">
	<!-- Header with connection status -->
	<div class="dashboard-header">
		<h2 class="dashboard-title">Real-Time Dashboard</h2>
		<div class="connection-status">
			<div class="status-indicator" class:connected={$connectionStatus === 'connected'} class:connecting={$connectionStatus === 'connecting'} class:disconnected={$connectionStatus === 'disconnected'}></div>
			<span class="status-text">
				{#if $connectionStatus === 'connected'}
					Connected
				{:else if $connectionStatus === 'connecting'}
					Connecting...
				{:else}
					Disconnected
				{/if}
			</span>
			{#if $lastUpdate}
				<span class="last-update">
					Last update: {$lastUpdate.toLocaleTimeString()}
				</span>
			{/if}
		</div>
	</div>

	<div class="dashboard-grid">
		<!-- Current Scan Status -->
		{#if $currentScan}
			<div class="dashboard-card scan-status">
				<h3 class="card-title">Current Scan</h3>
				<div class="scan-info">
					<div class="scan-progress">
						<div class="progress-bar">
							<div class="progress-fill" style="width: {$currentScan.progress * 100}%"></div>
							<span class="progress-text">{Math.round($currentScan.progress * 100)}%</span>
						</div>
					</div>

					<div class="scan-details">
						<div class="detail-item">
							<span class="label">Status:</span>
							<span class="value {getStatusColor($currentScan.status)}">{$currentScan.status}</span>
						</div>
						<div class="detail-item">
							<span class="label">Files:</span>
							<span class="value">{$currentScan.files_processed.toLocaleString()} / {$currentScan.files_total.toLocaleString()}</span>
						</div>
						<div class="detail-item">
							<span class="label">Duplicates:</span>
							<span class="value">{$currentScan.duplicates_found.toLocaleString()}</span>
						</div>
						<div class="detail-item">
							<span class="label">Throughput:</span>
							<span class="value">{$currentScan.throughput_mbps.toFixed(1)} MB/s</span>
						</div>
						<div class="detail-item">
							<span class="label">ETA:</span>
							<span class="value">{formatDuration($currentScan.estimated_time_remaining)}</span>
						</div>
					</div>

					{#if $currentScan.current_file}
						<div class="current-file">
							<span class="label">Processing:</span>
							<span class="filename">{$currentScan.current_file}</span>
						</div>
					{/if}

					{#if $currentScan.error_count > 0}
						<div class="error-info">
							<span class="error-count">{$currentScan.error_count} error(s)</span>
							{#if $currentScan.last_error}
								<span class="last-error">{$currentScan.last_error}</span>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		{/if}

		<!-- System Metrics -->
		{#if $systemMetrics && showSystemDetails}
			<div class="dashboard-card system-metrics">
				<h3 class="card-title">System Resources</h3>
				<div class="metrics-grid">
					<div class="metric-item">
						<div class="metric-header">
							<span class="metric-label">CPU Usage</span>
							<span class="metric-value">{$systemMetrics.cpu_usage_percent.toFixed(1)}%</span>
						</div>
						<div class="metric-bar">
							<div class="bar-fill cpu" style="width: {$systemMetrics.cpu_usage_percent}%"></div>
						</div>
					</div>

					<div class="metric-item">
						<div class="metric-header">
							<span class="metric-label">Memory Usage</span>
							<span class="metric-value">{$systemMetrics.memory_usage_percent.toFixed(1)}%</span>
						</div>
						<div class="metric-bar">
							<div class="bar-fill memory" style="width: {$systemMetrics.memory_usage_percent}%"></div>
						</div>
						<div class="metric-detail">
							{formatBytes($systemMetrics.memory_usage_mb * 1024 * 1024)} used
						</div>
					</div>

					<div class="metric-item">
						<div class="metric-header">
							<span class="metric-label">Disk Usage</span>
							<span class="metric-value">{$systemMetrics.disk_usage_percent.toFixed(1)}%</span>
						</div>
						<div class="metric-bar">
							<div class="bar-fill disk" style="width: {$systemMetrics.disk_usage_percent}%"></div>
						</div>
						<div class="metric-detail">
							{$systemMetrics.disk_free_gb.toFixed(1)} GB free
						</div>
					</div>

					<div class="metric-item">
						<div class="metric-header">
							<span class="metric-label">Active Workers</span>
							<span class="metric-value">{$systemMetrics.active_workers}</span>
						</div>
					</div>

					<div class="metric-item">
						<div class="metric-header">
							<span class="metric-label">Network I/O</span>
							<span class="metric-value">{formatRate($systemMetrics.network_io_kbps * 1024)}</span>
						</div>
					</div>

					{#if $systemMetrics.temperature_celsius}
						<div class="metric-item">
							<div class="metric-header">
								<span class="metric-label">Temperature</span>
								<span class="metric-value">{$systemMetrics.temperature_celsius.toFixed(1)}°C</span>
							</div>
						</div>
					{/if}
				</div>
			</div>
		{/if}

		<!-- Queue Status -->
		{#if $queueStatus && showQueueDetails}
			<div class="dashboard-card queue-status">
				<h3 class="card-title">Processing Queues</h3>
				<div class="queue-info">
					<div class="queue-summary">
						<div class="queue-stat">
							<span class="stat-label">Queued</span>
							<span class="stat-value">{$queueStatus.total_queued.toLocaleString()}</span>
						</div>
						<div class="queue-stat">
							<span class="stat-label">Processing</span>
							<span class="stat-value">{$queueStatus.total_processing.toLocaleString()}</span>
						</div>
						<div class="queue-stat">
							<span class="stat-label">Rate</span>
							<span class="stat-value">{formatRate($queueStatus.processing_rate)}</span>
						</div>
					</div>

					<div class="queue-health">
						<span class="health-label">Queue Health:</span>
						<span class="health-status {getStatusColor($queueStatus.queue_health)}">
							{$queueStatus.queue_health}
						</span>
					</div>

					<div class="wait-time">
						<span class="wait-label">Avg. Wait Time:</span>
						<span class="wait-value">{formatDuration($queueStatus.average_wait_time)}</span>
					</div>
				</div>
			</div>
		{/if}

		<!-- Alerts -->
		{#if $alerts.length > 0 && showAlerts}
			<div class="dashboard-card alerts">
				<h3 class="card-title">Active Alerts</h3>
				<div class="alerts-list">
					{#each $alerts as alert}
						<div class="alert-item {getSeverityColor(alert.severity)}" class:acknowledged={alert.acknowledged}>
							<div class="alert-header">
								<span class="alert-title">{alert.title}</span>
								<span class="alert-severity">{alert.severity}</span>
								{#if !alert.acknowledged}
									<button class="ack-button" on:click={() => acknowledgeAlert(alert.id)}>
										Acknowledge
									</button>
								{/if}
							</div>
							<div class="alert-description">{alert.description}</div>
							<div class="alert-timestamp">
								{new Date(alert.timestamp).toLocaleString()}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Recent Activity -->
		{#if $recentActivity.length > 0}
			<div class="dashboard-card activity">
				<h3 class="card-title">Recent Activity</h3>
				<div class="activity-list">
					{#each $recentActivity as event}
						<div class="activity-item {getSeverityColor(event.severity)}">
							<div class="activity-header">
								<span class="activity-type">{event.type}</span>
								<span class="activity-time">
									{new Date(event.timestamp).toLocaleTimeString()}
								</span>
							</div>
							<div class="activity-description">{event.description}</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	</div>
</div>

<style>
	.real-time-dashboard {
		padding: 1.5rem;
		background: var(--color-background);
		min-height: 100vh;
	}

	.dashboard-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 2rem;
		padding-bottom: 1rem;
		border-bottom: 2px solid var(--color-border);
	}

	.dashboard-title {
		font-size: 1.875rem;
		font-weight: 700;
		color: var(--color-text);
		margin: 0;
	}

	.connection-status {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		font-size: 0.875rem;
	}

	.status-indicator {
		width: 0.75rem;
		height: 0.75rem;
		border-radius: 50%;
		transition: background-color 0.3s ease;
	}

	.status-indicator.connected {
		background-color: #10b981;
		animation: pulse 2s infinite;
	}

	.status-indicator.connecting {
		background-color: #f59e0b;
		animation: pulse 1s infinite;
	}

	.status-indicator.disconnected {
		background-color: #ef4444;
	}

	@keyframes pulse {
		0%, 100% { opacity: 1; }
		50% { opacity: 0.5; }
	}

	.status-text {
		font-weight: 500;
		color: var(--color-text);
	}

	.last-update {
		color: var(--color-text-secondary);
		font-size: 0.75rem;
	}

	.dashboard-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
		gap: 1.5rem;
	}

	.dashboard-card {
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: 0.5rem;
		padding: 1.5rem;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
	}

	.card-title {
		font-size: 1.125rem;
		font-weight: 600;
		color: var(--color-text);
		margin: 0 0 1rem 0;
		padding-bottom: 0.5rem;
		border-bottom: 1px solid var(--color-border);
	}

	/* Scan Status Styles */
	.scan-status {
		grid-column: span 2;
	}

	.progress-bar {
		position: relative;
		width: 100%;
		height: 2rem;
		background: var(--color-background);
		border-radius: 0.5rem;
		overflow: hidden;
		margin-bottom: 1rem;
	}

	.progress-fill {
		height: 100%;
		background: linear-gradient(90deg, #3b82f6, #1d4ed8);
		transition: width 0.3s ease;
		border-radius: 0.5rem;
	}

	.progress-text {
		position: absolute;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		font-weight: 600;
		color: var(--color-text);
		font-size: 0.875rem;
	}

	.scan-details {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 0.75rem;
		margin-bottom: 1rem;
	}

	.detail-item {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.label {
		font-size: 0.875rem;
		color: var(--color-text-secondary);
		font-weight: 500;
	}

	.value {
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--color-text);
	}

	.current-file {
		background: var(--color-background);
		padding: 0.75rem;
		border-radius: 0.375rem;
		margin-bottom: 1rem;
	}

	.filename {
		font-family: monospace;
		font-size: 0.75rem;
		color: var(--color-text);
		word-break: break-all;
		display: block;
		margin-top: 0.25rem;
	}

	.error-info {
		background: #fef2f2;
		border: 1px solid #fecaca;
		color: #dc2626;
		padding: 0.75rem;
		border-radius: 0.375rem;
	}

	.error-count {
		font-weight: 600;
		display: block;
		margin-bottom: 0.25rem;
	}

	.last-error {
		font-size: 0.875rem;
		font-family: monospace;
	}

	/* System Metrics Styles */
	.metrics-grid {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.metric-item {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}

	.metric-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.metric-label {
		font-size: 0.875rem;
		color: var(--color-text-secondary);
		font-weight: 500;
	}

	.metric-value {
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--color-text);
	}

	.metric-bar {
		width: 100%;
		height: 0.5rem;
		background: var(--color-background);
		border-radius: 0.25rem;
		overflow: hidden;
	}

	.bar-fill {
		height: 100%;
		transition: width 0.3s ease;
		border-radius: 0.25rem;
	}

	.bar-fill.cpu { background: linear-gradient(90deg, #10b981, #059669); }
	.bar-fill.memory { background: linear-gradient(90deg, #3b82f6, #1d4ed8); }
	.bar-fill.disk { background: linear-gradient(90deg, #f59e0b, #d97706); }

	.metric-detail {
		font-size: 0.75rem;
		color: var(--color-text-secondary);
	}

	/* Queue Status Styles */
	.queue-summary {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 1rem;
		margin-bottom: 1rem;
	}

	.queue-stat {
		text-align: center;
		padding: 0.75rem;
		background: var(--color-background);
		border-radius: 0.375rem;
	}

	.stat-label {
		display: block;
		font-size: 0.75rem;
		color: var(--color-text-secondary);
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		margin-bottom: 0.25rem;
	}

	.stat-value {
		font-size: 1.25rem;
		font-weight: 700;
		color: var(--color-text);
	}

	.queue-health,
	.wait-time {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 0.5rem 0;
	}

	.health-label,
	.wait-label {
		font-size: 0.875rem;
		color: var(--color-text-secondary);
		font-weight: 500;
	}

	.health-status,
	.wait-value {
		font-size: 0.875rem;
		font-weight: 600;
	}

	/* Alerts Styles */
	.alerts-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.alert-item {
		padding: 0.75rem;
		border-radius: 0.375rem;
		border: 1px solid;
		transition: opacity 0.3s ease;
	}

	.alert-item.acknowledged {
		opacity: 0.6;
	}

	.alert-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 0.5rem;
	}

	.alert-title {
		font-weight: 600;
		font-size: 0.875rem;
	}

	.alert-severity {
		font-size: 0.75rem;
		text-transform: uppercase;
		font-weight: 500;
		letter-spacing: 0.05em;
	}

	.ack-button {
		background: var(--color-primary);
		color: var(--color-primary-text);
		border: none;
		padding: 0.25rem 0.5rem;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		cursor: pointer;
		transition: background-color 0.2s ease;
	}

	.ack-button:hover {
		background: var(--color-primary-dark);
	}

	.alert-description {
		font-size: 0.875rem;
		margin-bottom: 0.5rem;
	}

	.alert-timestamp {
		font-size: 0.75rem;
		opacity: 0.7;
	}

	/* Activity Styles */
	.activity-list {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		max-height: 300px;
		overflow-y: auto;
	}

	.activity-item {
		padding: 0.5rem;
		border-radius: 0.25rem;
		border: 1px solid;
		font-size: 0.875rem;
	}

	.activity-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 0.25rem;
	}

	.activity-type {
		font-weight: 600;
		text-transform: capitalize;
	}

	.activity-time {
		font-size: 0.75rem;
		opacity: 0.7;
	}

	.activity-description {
		font-size: 0.8rem;
	}

	/* Color utilities */
	.text-green-600 { color: #059669; }
	.text-yellow-600 { color: #d97706; }
	.text-red-600 { color: #dc2626; }
	.text-blue-600 { color: #2563eb; }
	.text-gray-600 { color: #4b5563; }

	.bg-red-100 { background-color: #fef2f2; }
	.bg-red-50 { background-color: #fef2f2; }
	.bg-yellow-50 { background-color: #fffbeb; }
	.bg-blue-50 { background-color: #eff6ff; }

	.text-red-800 { color: #991b1b; }
	.text-red-700 { color: #b91c1c; }
	.text-yellow-700 { color: #a16207; }
	.text-blue-700 { color: #1d4ed8; }

	.border-red-200 { border-color: #fecaca; }
	.border-yellow-200 { border-color: #fde68a; }
	.border-blue-200 { border-color: #bfdbfe; }

	/* Responsive adjustments */
	@media (max-width: 768px) {
		.dashboard-grid {
			grid-template-columns: 1fr;
		}

		.scan-status {
			grid-column: span 1;
		}

		.scan-details {
			grid-template-columns: 1fr;
		}

		.queue-summary {
			grid-template-columns: 1fr;
		}
	}
</style>