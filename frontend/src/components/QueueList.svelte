<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { GetOrderedQueueInfo } from '../../wailsjs/go/app/App';
  import { app } from '../../wailsjs/go/models';
  import { createEventDispatcher } from 'svelte';

  export let selectedQueue: string | null;
  export let loading: boolean = false;

  let queueInfo: app.QueueInfo[] = [];
  let refreshInterval: number | null = null;

  const dispatch = createEventDispatcher<{
    selectQueue: string;
  }>();

  onMount(async () => {
    await loadQueueInfo();
    refreshInterval = setInterval(loadQueueInfo, 2000) as unknown as number;
  });

  onDestroy(() => {
    if (refreshInterval) {
      clearInterval(refreshInterval);
    }
  });

  async function loadQueueInfo() {
    try {
      queueInfo = await GetOrderedQueueInfo();
    } catch (e) {
      console.error('Failed to load queue info:', e);
    }
  }

  function formatCount(count: number): string {
    if (count >= 1000) return `${(count / 1000).toFixed(1)}k`;
    return count.toString();
  }

  function getQueueHealth(queue: app.QueueInfo): 'healthy' | 'warning' | 'error' | 'offline' {
    if (!queue.is_running) return 'offline';

    const metrics = queue.metrics;
    if (!metrics) return 'offline';

    const { failed_count, completed_count, processing_count } = metrics;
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
</script>

<div class="queue-list">
  <div class="queue-list-header">
    <h2>Queues</h2>
    {#if loading}
      <div class="loading-spinner"></div>
    {:else}
      <div class="queue-count">{queueInfo.length}</div>
    {/if}
  </div>

  <div class="queue-items">
    {#if loading && queueInfo.length === 0}
      <div class="loading-state">
        <div class="loading-placeholder"></div>
        <div class="loading-placeholder"></div>
        <div class="loading-placeholder"></div>
      </div>
    {:else if queueInfo.length === 0}
      <div class="empty-state">
        <div class="empty-icon">📋</div>
        <p>No queues found</p>
      </div>
    {:else}
      {#each queueInfo as queue (queue.id)}
        <div
          class="queue-item"
          class:selected={selectedQueue === queue.id}
          class:offline={!queue.is_running}
          on:click={() => dispatch('selectQueue', queue.id)}
        >
          <div class="queue-header">
            <div class="queue-name">
              <span class="queue-title">{queue.display_name}</span>
              <div class="queue-status">
                <span class="status-indicator" style="color: {getHealthColor(getQueueHealth(queue))}">
                  {getHealthIcon(getQueueHealth(queue))}
                </span>
                <span class="status-text">
                  {queue.is_running ? 'Running' : 'Stopped'}
                </span>
              </div>
            </div>
          </div>

          <div class="queue-metrics">
            <div class="metric-row">
              <div class="metric">
                <span class="metric-label">Pending</span>
                <span class="metric-value pending">{formatCount(queue.metrics?.pending_count || 0)}</span>
              </div>
              <div class="metric">
                <span class="metric-label">Processing</span>
                <span class="metric-value processing">{formatCount(queue.metrics?.processing_count || 0)}</span>
              </div>
            </div>
            <div class="metric-row">
              <div class="metric">
                <span class="metric-label">Completed</span>
                <span class="metric-value completed">{formatCount(queue.metrics?.completed_count || 0)}</span>
              </div>
              <div class="metric">
                <span class="metric-label">Failed</span>
                <span class="metric-value failed">{formatCount(queue.metrics?.failed_count || 0)}</span>
              </div>
            </div>
            <div class="worker-info">
              <span class="worker-label">Workers:</span>
              <span class="worker-count">{queue.worker_count}</span>
            </div>
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .queue-list {
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 0.5rem;
    overflow: hidden;
    height: 100%;
    display: flex;
    flex-direction: column;
  }

  :global(.dark-theme) .queue-list {
    background: #1a1a1a;
    border-color: #404040;
  }

  .queue-list-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem;
    border-bottom: 1px solid #e2e8f0;
    background: #f8fafc;
  }

  :global(.dark-theme) .queue-list-header {
    background: #2d2d2d;
    border-bottom-color: #404040;
  }

  .queue-list-header h2 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .queue-list-header h2 {
    color: #e5e7eb;
  }

  .queue-count {
    background: #9333ea;
    color: white;
    padding: 0.125rem 0.5rem;
    border-radius: 1rem;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .loading-spinner {
    width: 1rem;
    height: 1rem;
    border: 2px solid #e2e8f0;
    border-top-color: #9333ea;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .queue-items {
    overflow-y: auto;
    flex: 1;
  }

  .queue-item {
    padding: 0.75rem;
    border-bottom: 1px solid #f1f5f9;
    cursor: pointer;
    transition: all 0.15s;
  }

  .queue-item:hover {
    background: #f8fafc;
  }

  .queue-item.selected {
    background: #faf5ff;
    border-left: 3px solid #9333ea;
  }

  .queue-item.offline {
    opacity: 0.6;
  }

  :global(.dark-theme) .queue-item {
    border-bottom-color: #2d2d2d;
  }

  :global(.dark-theme) .queue-item:hover {
    background: #2d2d2d;
  }

  :global(.dark-theme) .queue-item.selected {
    background: #312e81;
    border-left-color: #c4b5fd;
  }

  .queue-header {
    margin-bottom: 0.5rem;
  }

  .queue-name {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .queue-title {
    font-weight: 600;
    color: #1a202c;
    font-size: 0.875rem;
  }

  :global(.dark-theme) .queue-title {
    color: #e5e7eb;
  }

  .queue-status {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  .status-indicator {
    font-size: 0.625rem;
  }

  .status-text {
    font-size: 0.75rem;
    color: #64748b;
  }

  :global(.dark-theme) .status-text {
    color: #9ca3af;
  }

  .queue-metrics {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .metric-row {
    display: flex;
    gap: 0.5rem;
  }

  .metric {
    flex: 1;
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.25rem 0.5rem;
    background: #f8fafc;
    border-radius: 0.25rem;
  }

  :global(.dark-theme) .metric {
    background: #111827;
  }

  .metric-label {
    font-size: 0.75rem;
    color: #64748b;
  }

  :global(.dark-theme) .metric-label {
    color: #9ca3af;
  }

  .metric-value {
    font-weight: 600;
    font-size: 0.875rem;
  }

  .metric-value.pending {
    color: #3b82f6;
  }

  .metric-value.processing {
    color: #f59e0b;
  }

  .metric-value.completed {
    color: #10b981;
  }

  .metric-value.failed {
    color: #ef4444;
  }

  .worker-info {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.25rem 0.5rem;
    background: #f1f5f9;
    border-radius: 0.25rem;
  }

  :global(.dark-theme) .worker-info {
    background: #1f2937;
  }

  .worker-label {
    font-size: 0.75rem;
    color: #64748b;
  }

  :global(.dark-theme) .worker-label {
    color: #9ca3af;
  }

  .worker-count {
    font-weight: 600;
    font-size: 0.875rem;
    color: #1a202c;
  }

  :global(.dark-theme) .worker-count {
    color: #f3f4f6;
  }

  .loading-state {
    padding: 1rem;
  }

  .loading-placeholder {
    height: 4rem;
    background: linear-gradient(90deg, #f1f5f9 25%, #e2e8f0 50%, #f1f5f9 75%);
    background-size: 200% 100%;
    animation: loading 1.5s infinite;
    border-radius: 0.375rem;
    margin-bottom: 0.5rem;
  }

  @keyframes loading {
    0% { background-position: 200% 0; }
    100% { background-position: -200% 0; }
  }

  .empty-state {
    padding: 2rem;
    text-align: center;
    color: #64748b;
  }

  .empty-icon {
    font-size: 3rem;
    margin-bottom: 0.5rem;
  }

  .empty-state p {
    margin: 0;
    font-size: 0.875rem;
  }
</style>
