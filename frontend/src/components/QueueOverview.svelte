<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { GetOrderedQueueInfo, ScaleQueueWorkers } from '../../wailsjs/go/app/App';
  import { app } from '../../wailsjs/go/models';
  import QueueInfoModal from './QueueInfoModal.svelte';

  let queueInfo: app.QueueInfo[] = [];
  let loading = true;
  let error: string | null = null;
  let refreshInterval: number | null = null;

  // Info modal state
  let showInfoModal = false;
  let selectedQueueName = '';
  let selectedQueueDescription = '';

  onMount(async () => {
    await loadQueueInfo();
    // Refresh every 2 seconds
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
      error = null;
    } catch (e) {
      console.error('Failed to load queue info:', e);
      error = e instanceof Error ? e.message : String(e);
    } finally {
      loading = false;
    }
  }

  async function adjustWorkers(queueID: string, delta: number) {
    try {
      await ScaleQueueWorkers(queueID, delta);
      // Immediately refresh to show new count
      await loadQueueInfo();
    } catch (e) {
      console.error('Failed to scale workers:', e);
      error = e instanceof Error ? e.message : String(e);
    }
  }

  function showInfo(queue: app.QueueInfo) {
    selectedQueueName = queue.display_name;
    selectedQueueDescription = queue.description;
    showInfoModal = true;
  }

  function formatNumber(num: number): string {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  }

  function getStatusColor(pending: number, processing: number, failed: number): string {
    if (failed > 0 && failed / (pending + processing + failed) > 0.1) return '#ef4444';
    if (processing > 0) return '#f59e0b';
    if (pending > 0) return '#3b82f6';
    return '#10b981';
  }
</script>

<div class="queue-overview">
  {#if loading}
    <div class="loading-state">Loading queue information...</div>
  {:else if error}
    <div class="error-state">Error: {error}</div>
  {:else}
    {#each queueInfo as queue (queue.id)}
      <div class="queue-card">
        <div class="queue-header">
          <div class="queue-title-row">
            <h3 class="queue-title">{queue.display_name}</h3>
            <button class="info-btn" on:click={() => showInfo(queue)} title="Learn more">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </button>
          </div>
          <div class="status-indicator" class:running={queue.is_running}>
            {queue.is_running ? 'Running' : 'Stopped'}
          </div>
        </div>

        <div class="queue-body">
          <!-- Task counts -->
          <div class="task-counts">
            <div class="task-count pending">
              <span class="count-label">Pending</span>
              <span class="count-value">{formatNumber(queue.metrics?.pending_count || 0)}</span>
            </div>
            <div class="task-count processing">
              <span class="count-label">Processing</span>
              <span class="count-value">{formatNumber(queue.metrics?.processing_count || 0)}</span>
            </div>
            <div class="task-count completed">
              <span class="count-label">Completed</span>
              <span class="count-value">{formatNumber(queue.metrics?.completed_count || 0)}</span>
            </div>
            <div class="task-count failed">
              <span class="count-label">Failed</span>
              <span class="count-value">{formatNumber(queue.metrics?.failed_count || 0)}</span>
            </div>
          </div>

          <!-- Worker controls -->
          <div class="worker-controls">
            <span class="worker-label">Workers:</span>
            <button
              class="worker-btn"
              on:click={() => adjustWorkers(queue.id, -1)}
              disabled={queue.worker_count <= 0}
              title="Remove worker"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
              </svg>
            </button>
            <span class="worker-count">{queue.worker_count}</span>
            <button
              class="worker-btn"
              on:click={() => adjustWorkers(queue.id, 1)}
              title="Add worker"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
              </svg>
            </button>
          </div>

          <!-- Progress bar -->
          {#if queue.metrics && (queue.metrics.pending_count + queue.metrics.processing_count > 0)}
            <div class="progress-container">
              <div
                class="progress-bar"
                style="background-color: {getStatusColor(
                  queue.metrics.pending_count,
                  queue.metrics.processing_count,
                  queue.metrics.failed_count
                )}"
              />
            </div>
          {/if}
        </div>
      </div>
    {/each}
  {/if}
</div>

<QueueInfoModal
  bind:isOpen={showInfoModal}
  queueName={selectedQueueName}
  description={selectedQueueDescription}
/>

<style>
  .queue-overview {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .queue-card {
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 0.75rem;
    overflow: hidden;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    transition: all 0.2s;
  }

  .queue-card:hover {
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
    transform: translateY(-2px);
  }

  :global(.dark-theme) .queue-card {
    background: #1f2937;
    border-color: #374151;
  }

  .queue-header {
    padding: 0.75rem;
    background: #f8fafc;
    border-bottom: 1px solid #e2e8f0;
    color: #1a202c;
  }

  :global(.dark-theme) .queue-header {
    background: #111827;
    border-bottom-color: #374151;
    color: #f3f4f6;
  }

  .queue-title-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
  }

  .queue-title {
    margin: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }

  .info-btn {
    background: transparent;
    border: 1px solid #e2e8f0;
    border-radius: 0.375rem;
    padding: 0.25rem;
    cursor: pointer;
    color: #64748b;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.15s;
  }

  .info-btn:hover {
    background: #f8fafc;
    border-color: #9333ea;
    color: #9333ea;
  }

  :global(.dark-theme) .info-btn {
    border-color: #374151;
    color: #9ca3af;
  }

  :global(.dark-theme) .info-btn:hover {
    background: #1f2937;
    border-color: #c4b5fd;
    color: #c4b5fd;
  }

  .status-indicator {
    display: inline-block;
    padding: 0.125rem 0.5rem;
    border-radius: 0.375rem;
    font-size: 0.6875rem;
    font-weight: 500;
    background: rgba(239, 68, 68, 0.1);
    color: #ef4444;
  }

  .status-indicator.running {
    background: rgba(16, 185, 129, 0.1);
    color: #10b981;
  }

  .queue-body {
    padding: 0.75rem;
  }

  .task-counts {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 0.5rem;
    margin-bottom: 0.75rem;
  }

  .task-count {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .count-label {
    font-size: 0.75rem;
    color: #64748b;
    font-weight: 500;
  }

  :global(.dark-theme) .count-label {
    color: #9ca3af;
  }

  .count-value {
    font-size: 1.125rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .count-value {
    color: #f3f4f6;
  }

  .task-count.pending .count-value {
    color: #3b82f6;
  }

  .task-count.processing .count-value {
    color: #f59e0b;
  }

  .task-count.completed .count-value {
    color: #10b981;
  }

  .task-count.failed .count-value {
    color: #ef4444;
  }

  .worker-controls {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    padding: 0.5rem;
    background: #f8fafc;
    border-radius: 0.375rem;
    margin-bottom: 0.25rem;
  }

  :global(.dark-theme) .worker-controls {
    background: #111827;
  }

  .worker-label {
    font-size: 0.875rem;
    font-weight: 500;
    color: #64748b;
  }

  :global(.dark-theme) .worker-label {
    color: #9ca3af;
  }

  .worker-btn {
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 0.375rem;
    padding: 0.25rem;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.15s;
    color: #64748b;
  }

  .worker-btn:hover:not(:disabled) {
    background: #f8fafc;
    border-color: #9333ea;
    color: #9333ea;
  }

  .worker-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  :global(.dark-theme) .worker-btn {
    background: #1f2937;
    border-color: #374151;
    color: #9ca3af;
  }

  :global(.dark-theme) .worker-btn:hover:not(:disabled) {
    background: #111827;
    border-color: #c4b5fd;
    color: #c4b5fd;
  }

  .worker-count {
    min-width: 2rem;
    text-align: center;
    font-weight: 600;
    font-size: 1.125rem;
    color: #1a202c;
  }

  :global(.dark-theme) .worker-count {
    color: #f3f4f6;
  }

  .progress-container {
    height: 4px;
    background: #e2e8f0;
    border-radius: 2px;
    overflow: hidden;
  }

  :global(.dark-theme) .progress-container {
    background: #374151;
  }

  .progress-bar {
    height: 100%;
    width: 100%;
    border-radius: 2px;
    animation: pulse 2s ease-in-out infinite;
  }

  @keyframes pulse {
    0%, 100% {
      opacity: 1;
    }
    50% {
      opacity: 0.7;
    }
  }

  .loading-state, .error-state {
    grid-column: 1 / -1;
    padding: 2rem;
    text-align: center;
    color: #64748b;
  }

  .error-state {
    color: #ef4444;
  }

  @media (max-width: 640px) {
    .queue-overview {
      grid-template-columns: 1fr;
    }

    .task-counts {
      grid-template-columns: repeat(2, 1fr);
    }
  }
</style>
