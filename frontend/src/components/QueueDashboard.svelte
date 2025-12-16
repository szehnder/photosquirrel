<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { QueueAPI } from '../lib/queue-api';
  import { getQueueWebSocket } from '../lib/websocket';
  import { getQueueStore, queueStore, taskFilters, selectedQueueInfo, totalTaskCounts } from '../lib/queue-store';
  import { GetRuntimeConfig } from '../../wailsjs/go/app/App';
  import QueueOverview from './QueueOverview.svelte';
  import QueueList from './QueueList.svelte';
  import TaskList from './TaskList.svelte';
  import TaskDetails from './TaskDetails.svelte';

  // Allow hiding the overview section
  export let showOverview = true;
  // Allow hiding the main queue management content (for overview-only mode)
  export let hideMainContent = false;

  // Initialize API and WebSocket with default configuration
  const api = new QueueAPI();
  const ws = getQueueWebSocket();
  const store = getQueueStore(api, ws);

  // Runtime configuration
  let runtimeConfig: any = null;
  let configLoaded = false;

  let selectedTab = 'pending';
  let showTaskDetails = false;

  // Subscribe to store changes
  $: queues = Object.values($queueStore.queues);
  $: selectedQueue = $queueStore.selectedQueue;
  $: selectedTask = $queueStore.selectedTask;
  $: loading = $queueStore.loading;
  $: error = $queueStore.error;
  $: connected = $queueStore.connected;

  // Tab counts for selected queue
  $: tabCounts = $selectedQueueInfo ? {
    pending: $selectedQueueInfo.metrics.pending_count,
    processing: $selectedQueueInfo.metrics.processing_count,
    completed: $selectedQueueInfo.metrics.completed_count,
    failed: $selectedQueueInfo.metrics.failed_count,
  } : { pending: 0, processing: 0, completed: 0, failed: 0 };

  onMount(async () => {
    try {
      // Load runtime configuration first
      runtimeConfig = await GetRuntimeConfig();
      configLoaded = true;

      // Update API and WebSocket URLs based on runtime configuration
      if (runtimeConfig.queue_monitoring_enabled && runtimeConfig.queue_monitoring_port) {
        const httpBaseUrl = `http://localhost:${runtimeConfig.queue_monitoring_port}`;
        const wsUrl = runtimeConfig.queue_websocket_url;

        // Update API base URL
        api.updateBaseUrl(httpBaseUrl);

        // Update WebSocket URL
        ws.updateConfiguration(wsUrl);
      }

      // Connect WebSocket and load initial data
      store.connect();
      await store.loadQueues();
    } catch (error) {
      console.error('Failed to load runtime configuration:', error);
      // Fall back to default configuration
      store.connect();
      await store.loadQueues();
    }
  });

  onDestroy(() => {
    store.disconnect();
  });

  function handleTabChange(tab: string) {
    selectedTab = tab;
    store.updateFilters({ status: tab, page: 1 });
  }

  function handleTaskSelect(taskId: string) {
    store.selectTask(taskId);
    showTaskDetails = true;
  }

  function closeTaskDetails() {
    showTaskDetails = false;
    store.selectTask('');
  }

  function handleRetryTask(taskId: string) {
    if (selectedQueue) {
      store.retryTask(selectedQueue, taskId);
    }
  }

  function handleCancelTask(taskId: string) {
    if (selectedQueue) {
      store.cancelTask(selectedQueue, taskId);
    }
  }

  function handleDeleteTask(taskId: string) {
    if (selectedQueue) {
      store.deleteTask(selectedQueue, taskId);
    }
  }

  function handleClearQueue(status: 'completed' | 'failed') {
    if (selectedQueue && confirm(`Clear all ${status} tasks from ${selectedQueue}?`)) {
      store.clearQueue(selectedQueue, status);
    }
  }

  function dismissError() {
    store.clearError();
  }
</script>

<div class="queue-dashboard" class:overview-mode={hideMainContent}>
  <!-- Header -->
  <div class="dashboard-header" class:overview-only={hideMainContent}>
    {#if !hideMainContent}
    <div class="header-content">
      <h1>Queue Monitor</h1>
      <div class="connection-status" class:connected>
        <div class="status-indicator"></div>
        <span>
          {#if !configLoaded}
            Loading config...
          {:else if connected}
            Connected {runtimeConfig?.queue_monitoring_port !== 8081 ? `(port ${runtimeConfig?.queue_monitoring_port})` : ''}
          {:else}
            Disconnected
          {/if}
        </span>
      </div>
    </div>
    {/if}

    <!-- Global metrics overview -->
    {#if showOverview}
      <QueueOverview {queues} totalCounts={$totalTaskCounts} />
    {/if}
  </div>

  <!-- Error notification -->
  {#if error && !hideMainContent}
    <div class="error-notification">
      <span class="error-icon">⚠️</span>
      <span class="error-message">{error}</span>
      <button class="error-dismiss" on:click={dismissError}>✕</button>
    </div>
  {/if}

  <!-- Main content -->
  {#if !hideMainContent}
  <div class="dashboard-content">
    <!-- Queue sidebar -->
    <div class="queue-sidebar">
      <QueueList
        {queues}
        {selectedQueue}
        {loading}
        on:selectQueue={(e) => store.selectQueue(e.detail)}
      />
    </div>

    <!-- Task view -->
    <div class="task-view">
      {#if selectedQueue}
        <!-- Status tabs -->
        <div class="status-tabs">
          <button
            class="tab"
            class:active={selectedTab === 'pending'}
            on:click={() => handleTabChange('pending')}
          >
            ⏳ Pending ({tabCounts.pending})
          </button>
          <button
            class="tab"
            class:active={selectedTab === 'processing'}
            on:click={() => handleTabChange('processing')}
          >
            ⚡ Processing ({tabCounts.processing})
          </button>
          <button
            class="tab"
            class:active={selectedTab === 'completed'}
            on:click={() => handleTabChange('completed')}
          >
            ✅ Completed ({tabCounts.completed})
          </button>
          <button
            class="tab"
            class:active={selectedTab === 'failed'}
            on:click={() => handleTabChange('failed')}
          >
            ❌ Failed ({tabCounts.failed})
          </button>

          <!-- Actions -->
          <div class="tab-actions">
            {#if selectedTab === 'completed' || selectedTab === 'failed'}
              <button
                class="clear-button"
                on:click={() => handleClearQueue(selectedTab)}
                disabled={tabCounts[selectedTab] === 0}
              >
                Clear All
              </button>
            {/if}
          </div>
        </div>

        <!-- Task list -->
        <TaskList
          queueName={selectedQueue}
          status={selectedTab}
          {loading}
          on:selectTask={(e) => handleTaskSelect(e.detail)}
          on:retryTask={(e) => handleRetryTask(e.detail)}
          on:cancelTask={(e) => handleCancelTask(e.detail)}
          on:deleteTask={(e) => handleDeleteTask(e.detail)}
        />
      {:else}
        <div class="no-queue-selected">
          <div class="empty-state">
            <h3>No Queue Selected</h3>
            <p>Select a queue from the sidebar to view tasks</p>
          </div>
        </div>
      {/if}
    </div>
  </div>
  {/if}

  <!-- Task details modal -->
  {#if showTaskDetails && selectedTask && selectedQueue && !hideMainContent}
    <TaskDetails
      queueName={selectedQueue}
      taskId={selectedTask}
      {api}
      on:close={closeTaskDetails}
      on:retryTask={(e) => handleRetryTask(e.detail)}
      on:cancelTask={(e) => handleCancelTask(e.detail)}
      on:deleteTask={(e) => handleDeleteTask(e.detail)}
    />
  {/if}
</div>

<style>
  .queue-dashboard {
    height: 100vh;
    display: flex;
    flex-direction: column;
    background: #f8fafc;
  }

  :global(.dark-theme) .queue-dashboard {
    background: #111827;
  }

  .dashboard-header {
    background: white;
    border-bottom: 1px solid #e2e8f0;
    padding: 1rem 1.5rem;
    flex-shrink: 0;
  }

  :global(.dark-theme) .dashboard-header {
    background: #1f2937;
    border-bottom: 1px solid #374151;
  }

  .dashboard-header.overview-only {
    padding: 0;
    border-bottom: none;
    background: transparent;
  }

  .queue-dashboard.overview-mode {
    background: transparent;
  }

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }

  .header-content h1 {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .header-content h1 {
    color: #f9fafb;
  }

  .connection-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    background: #fee2e2;
    color: #dc2626;
  }

  .connection-status.connected {
    background: #dcfce7;
    color: #16a34a;
  }

  .status-indicator {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentColor;
  }

  .error-notification {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1.5rem;
    background: #fef2f2;
    border-bottom: 1px solid #fecaca;
    color: #dc2626;
  }

  .error-dismiss {
    margin-left: auto;
    background: none;
    border: none;
    color: inherit;
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 0.25rem;
  }

  .error-dismiss:hover {
    background: #fecaca;
  }

  .dashboard-content {
    flex: 1;
    display: flex;
    min-height: 0;
  }

  .queue-sidebar {
    width: 280px;
    flex-shrink: 0;
    background: white;
    border-right: 1px solid #e2e8f0;
  }

  :global(.dark-theme) .queue-sidebar {
    background: #1f2937;
    border-right: 1px solid #374151;
  }

  .task-view {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .status-tabs {
    display: flex;
    align-items: center;
    background: white;
    border-bottom: 1px solid #e2e8f0;
    padding: 0 1rem;
  }

  :global(.dark-theme) .status-tabs {
    background: #1f2937;
    border-bottom: 1px solid #374151;
  }

  .tab {
    padding: 0.75rem 1rem;
    border: none;
    background: none;
    color: #64748b;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
    font-size: 0.875rem;
    font-weight: 500;
  }

  :global(.dark-theme) .tab {
    color: #9ca3af;
  }

  .tab:hover {
    color: #334155;
    background: #f8fafc;
  }

  :global(.dark-theme) .tab:hover {
    color: #e5e7eb;
    background: #374151;
  }

  .tab.active {
    color: #3b82f6;
    border-bottom-color: #3b82f6;
  }

  .tab-actions {
    margin-left: auto;
  }

  .clear-button {
    padding: 0.5rem 1rem;
    background: #ef4444;
    color: white;
    border: none;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    cursor: pointer;
    transition: background 0.2s;
  }

  .clear-button:hover:not(:disabled) {
    background: #dc2626;
  }

  .clear-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .no-queue-selected {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    background: white;
  }

  :global(.dark-theme) .no-queue-selected {
    background: #111827;
  }

  .empty-state {
    text-align: center;
    color: #64748b;
  }

  :global(.dark-theme) .empty-state {
    color: #9ca3af;
  }

  .empty-state h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.125rem;
    font-weight: 600;
  }

  .empty-state p {
    margin: 0;
    font-size: 0.875rem;
  }

  /* Responsive design */
  @media (max-width: 768px) {
    .dashboard-content {
      flex-direction: column;
    }

    .queue-sidebar {
      width: 100%;
      height: 200px;
      border-right: none;
      border-bottom: 1px solid #e2e8f0;
    }

    .status-tabs {
      flex-wrap: wrap;
      gap: 0.5rem;
    }

    .tab {
      font-size: 0.75rem;
      padding: 0.5rem 0.75rem;
    }
  }
</style>