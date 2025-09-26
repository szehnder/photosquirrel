<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import type { QueueInfo } from '../lib/queue-api';

  export let queues: QueueInfo[];
  export let selectedQueue: string | null;
  export let loading: boolean = false;

  const dispatch = createEventDispatcher<{
    selectQueue: string;
  }>();

  function getQueueHealth(queue: QueueInfo): 'healthy' | 'warning' | 'error' | 'offline' {
    if (!queue.running) return 'offline';

    const { failed_count, completed_count, processing_count } = queue.metrics;
    const total = failed_count + completed_count + processing_count;

    if (total === 0) return 'healthy';

    const failureRate = failed_count / total;
    if (failureRate > 0.2) return 'error';
    if (failureRate > 0.1) return 'warning';

    return 'healthy';
  }

  function getHealthColor(health: string): string {
    switch (health) {
      case 'healthy': return '#10b981';
      case 'warning': return '#f59e0b';
      case 'error': return '#ef4444';
      case 'offline': return '#6b7280';
      default: return '#6b7280';
    }
  }

  function getHealthIcon(health: string): string {
    switch (health) {
      case 'healthy': return '🟢';
      case 'warning': return '🟡';
      case 'error': return '🔴';
      case 'offline': return '⚫';
      default: return '⚫';
    }
  }

  function formatCount(count: number): string {
    if (count >= 1000) return `${(count / 1000).toFixed(1)}k`;
    return count.toString();
  }
</script>

<div class="queue-list">
  <div class="queue-list-header">
    <h2>Queues</h2>
    {#if loading}
      <div class="loading-spinner"></div>
    {:else}
      <div class="queue-count">{queues.length}</div>
    {/if}
  </div>

  <div class="queue-items">
    {#if loading && queues.length === 0}
      <div class="loading-state">
        <div class="loading-placeholder"></div>
        <div class="loading-placeholder"></div>
        <div class="loading-placeholder"></div>
      </div>
    {:else if queues.length === 0}
      <div class="empty-state">
        <div class="empty-icon">📋</div>
        <p>No queues found</p>
      </div>
    {:else}
      {#each queues as queue (queue.name)}
        <div
          class="queue-item"
          class:selected={selectedQueue === queue.name}
          class:offline={!queue.running}
          on:click={() => dispatch('selectQueue', queue.name)}
        >
          <div class="queue-header">
            <div class="queue-name">
              <span class="queue-title">{queue.name}</span>
              <div class="queue-status">
                <span class="status-indicator" style="color: {getHealthColor(getQueueHealth(queue))}">
                  {getHealthIcon(getQueueHealth(queue))}
                </span>
                <span class="status-text">
                  {queue.running ? 'Running' : 'Stopped'}
                </span>
              </div>
            </div>
          </div>

          <div class="queue-metrics">
            <div class="metric-row">
              <div class="metric">
                <span class="metric-value pending">{formatCount(queue.metrics.pending_count)}</span>
                <span class="metric-label">Pending</span>
              </div>
              <div class="metric">
                <span class="metric-value processing">{formatCount(queue.metrics.processing_count)}</span>
                <span class="metric-label">Active</span>
              </div>
            </div>
            <div class="metric-row">
              <div class="metric">
                <span class="metric-value completed">{formatCount(queue.metrics.completed_count)}</span>
                <span class="metric-label">Done</span>
              </div>
              <div class="metric">
                <span class="metric-value failed">{formatCount(queue.metrics.failed_count)}</span>
                <span class="metric-label">Failed</span>
              </div>
            </div>
          </div>

          {#if queue.metrics.total_processed > 0}
            <div class="queue-progress">
              <div class="progress-bar">
                <div
                  class="progress-fill"
                  style="width: {Math.min(100, (queue.metrics.completed_count / queue.metrics.total_processed) * 100)}%"
                ></div>
              </div>
              <div class="progress-text">
                {Math.round((queue.metrics.completed_count / queue.metrics.total_processed) * 100)}% success
              </div>
            </div>
          {/if}

          <!-- Task type breakdown (if available) -->
          {#if queue.metrics.task_type_metrics && Object.keys(queue.metrics.task_type_metrics).length > 0}
            <div class="task-types">
              {#each Object.entries(queue.metrics.task_type_metrics) as [type, metrics]}
                <div class="task-type" title="{type}: {metrics.processed} processed">
                  <span class="task-type-name">{type}</span>
                  <span class="task-type-count">{metrics.processed}</span>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/each}
    {/if}
  </div>

  <!-- Refresh button -->
  <div class="queue-actions">
    <button class="refresh-button" disabled={loading} title="Refresh queues">
      <span class="refresh-icon" class:spinning={loading}>🔄</span>
      Refresh
    </button>
  </div>
</div>

<style>
  .queue-list {
    height: 100%;
    display: flex;
    flex-direction: column;
    background: white;
  }

  .queue-list-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem;
    border-bottom: 1px solid #e2e8f0;
  }

  .queue-list-header h2 {
    margin: 0;
    font-size: 1.125rem;
    font-weight: 600;
    color: #1a202c;
  }

  .queue-count {
    background: #3b82f6;
    color: white;
    padding: 0.25rem 0.5rem;
    border-radius: 1rem;
    font-size: 0.75rem;
    font-weight: 600;
    min-width: 1.5rem;
    text-align: center;
  }

  .loading-spinner {
    width: 16px;
    height: 16px;
    border: 2px solid #e2e8f0;
    border-top: 2px solid #3b82f6;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .queue-items {
    flex: 1;
    overflow-y: auto;
    padding: 0.5rem;
  }

  .loading-state {
    padding: 1rem;
  }

  .loading-placeholder {
    height: 80px;
    background: #f1f5f9;
    border-radius: 0.5rem;
    margin-bottom: 0.5rem;
    animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }

  @keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 2rem 1rem;
    color: #64748b;
  }

  .empty-icon {
    font-size: 2rem;
    margin-bottom: 0.5rem;
    opacity: 0.5;
  }

  .empty-state p {
    margin: 0;
    font-size: 0.875rem;
  }

  .queue-item {
    padding: 1rem;
    border: 1px solid #e2e8f0;
    border-radius: 0.5rem;
    margin-bottom: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    background: white;
  }

  .queue-item:hover {
    border-color: #cbd5e1;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  }

  .queue-item.selected {
    border-color: #3b82f6;
    background: #eff6ff;
    box-shadow: 0 0 0 1px rgba(59, 130, 246, 0.1);
  }

  .queue-item.offline {
    opacity: 0.7;
    background: #f8fafc;
  }

  .queue-header {
    margin-bottom: 0.75rem;
  }

  .queue-name {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .queue-title {
    font-weight: 600;
    color: #1a202c;
    font-size: 0.875rem;
  }

  .queue-status {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  .status-indicator {
    font-size: 0.75rem;
  }

  .status-text {
    font-size: 0.75rem;
    color: #64748b;
  }

  .queue-metrics {
    margin-bottom: 0.75rem;
  }

  .metric-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
  }

  .metric-row:last-child {
    margin-bottom: 0;
  }

  .metric {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .metric-value {
    font-weight: 600;
    font-size: 0.875rem;
  }

  .metric-value.pending { color: #3b82f6; }
  .metric-value.processing { color: #f59e0b; }
  .metric-value.completed { color: #10b981; }
  .metric-value.failed { color: #ef4444; }

  .metric-label {
    font-size: 0.75rem;
    color: #64748b;
  }

  .queue-progress {
    margin-bottom: 0.75rem;
  }

  .progress-bar {
    height: 4px;
    background: #e2e8f0;
    border-radius: 2px;
    overflow: hidden;
    margin-bottom: 0.25rem;
  }

  .progress-fill {
    height: 100%;
    background: #10b981;
    transition: width 0.3s ease;
  }

  .progress-text {
    font-size: 0.75rem;
    color: #64748b;
    text-align: center;
  }

  .task-types {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem;
  }

  .task-type {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.125rem 0.375rem;
    background: #f1f5f9;
    border-radius: 0.25rem;
    font-size: 0.625rem;
  }

  .task-type-name {
    color: #64748b;
  }

  .task-type-count {
    color: #374151;
    font-weight: 500;
  }

  .queue-actions {
    padding: 1rem;
    border-top: 1px solid #e2e8f0;
  }

  .refresh-button {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    padding: 0.5rem;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    background: white;
    color: #374151;
    font-size: 0.875rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  .refresh-button:hover:not(:disabled) {
    background: #f9fafb;
    border-color: #9ca3af;
  }

  .refresh-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .refresh-icon {
    transition: transform 0.5s ease;
  }

  .refresh-icon.spinning {
    animation: spin 1s linear infinite;
  }

  /* Responsive adjustments */
  @media (max-width: 768px) {
    .queue-list {
      height: auto;
      max-height: 200px;
    }

    .queue-items {
      display: flex;
      gap: 0.5rem;
      overflow-x: auto;
      overflow-y: visible;
      padding: 0.5rem;
    }

    .queue-item {
      min-width: 200px;
      margin-bottom: 0;
    }

    .metric-row {
      grid-template-columns: 1fr;
      gap: 0.25rem;
    }
  }
</style>