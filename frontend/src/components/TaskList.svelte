<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { currentTasks, taskFilters } from '../lib/queue-store';
  import { formatDuration, formatTimestamp, getStatusColor, getStatusIcon } from '../lib/queue-api';
  import type { TaskListItem } from '../lib/queue-api';

  export let queueName: string;
  export let status: string;
  export let loading: boolean = false;

  const dispatch = createEventDispatcher<{
    selectTask: string;
    retryTask: string;
    cancelTask: string;
    deleteTask: string;
  }>();

  let searchInput = '';
  let sortBy = 'created_at';
  let selectedTasks = new Set<string>();
  let virtualList: HTMLElement;
  let scrollTop = 0;

  // Virtual scrolling parameters
  const itemHeight = 80;
  const overscan = 5;
  let containerHeight = 0;
  let visibleStart = 0;
  let visibleEnd = 0;

  $: tasks = $currentTasks;
  $: filters = $taskFilters;

  // Calculate visible range for virtual scrolling
  $: {
    if (containerHeight > 0) {
      const visibleCount = Math.ceil(containerHeight / itemHeight);
      visibleStart = Math.max(0, Math.floor(scrollTop / itemHeight) - overscan);
      visibleEnd = Math.min(tasks.length, visibleStart + visibleCount + overscan * 2);
    }
  }

  $: visibleTasks = tasks.slice(visibleStart, visibleEnd);
  $: totalHeight = tasks.length * itemHeight;

  function updateSearch() {
    taskFilters.update(f => ({ ...f, search: searchInput, page: 1 }));
  }

  function updateSort() {
    taskFilters.update(f => ({ ...f, sort: sortBy, page: 1 }));
  }

  function handleScroll(event: Event) {
    const target = event.target as HTMLElement;
    scrollTop = target.scrollTop;
  }

  function toggleTaskSelection(taskId: string) {
    if (selectedTasks.has(taskId)) {
      selectedTasks.delete(taskId);
    } else {
      selectedTasks.add(taskId);
    }
    selectedTasks = selectedTasks; // Trigger reactivity
  }

  function selectAllVisible() {
    visibleTasks.forEach(task => selectedTasks.add(task.id));
    selectedTasks = selectedTasks;
  }

  function clearSelection() {
    selectedTasks.clear();
    selectedTasks = selectedTasks;
  }

  function bulkRetry() {
    selectedTasks.forEach(taskId => dispatch('retryTask', taskId));
    clearSelection();
  }

  function bulkCancel() {
    if (confirm(`Cancel ${selectedTasks.size} selected tasks?`)) {
      selectedTasks.forEach(taskId => dispatch('cancelTask', taskId));
      clearSelection();
    }
  }

  function bulkDelete() {
    if (confirm(`Delete ${selectedTasks.size} selected tasks?`)) {
      selectedTasks.forEach(taskId => dispatch('deleteTask', taskId));
      clearSelection();
    }
  }

  function getRelativeTime(timestamp: string): string {
    const date = new Date(timestamp);
    const now = new Date();
    const diff = now.getTime() - date.getTime();

    const seconds = Math.floor(diff / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    const days = Math.floor(hours / 24);

    if (days > 0) return `${days}d ago`;
    if (hours > 0) return `${hours}h ago`;
    if (minutes > 0) return `${minutes}m ago`;
    return `${seconds}s ago`;
  }

  onMount(() => {
    // Set initial search and sort from store
    searchInput = filters.search;
    sortBy = filters.sort;
  });
</script>

<div class="task-list">
  <!-- Toolbar -->
  <div class="task-toolbar">
    <div class="search-controls">
      <input
        type="text"
        placeholder="Search tasks..."
        bind:value={searchInput}
        on:input={updateSearch}
        class="search-input"
      />
      <select bind:value={sortBy} on:change={updateSort} class="sort-select">
        <option value="created_at">Created</option>
        <option value="updated_at">Updated</option>
        <option value="priority">Priority</option>
        <option value="retry_count">Retries</option>
        <option value="type">Type</option>
      </select>
    </div>

    <div class="bulk-actions">
      {#if selectedTasks.size > 0}
        <span class="selection-count">{selectedTasks.size} selected</span>
        <button class="bulk-button secondary" on:click={clearSelection}>
          Clear
        </button>
        {#if status === 'failed'}
          <button class="bulk-button primary" on:click={bulkRetry}>
            Retry
          </button>
        {/if}
        {#if status === 'pending' || status === 'processing'}
          <button class="bulk-button warning" on:click={bulkCancel}>
            Cancel
          </button>
        {/if}
        {#if status === 'completed' || status === 'failed'}
          <button class="bulk-button danger" on:click={bulkDelete}>
            Delete
          </button>
        {/if}
      {:else}
        <button class="bulk-button secondary" on:click={selectAllVisible}>
          Select All
        </button>
      {/if}
    </div>
  </div>

  <!-- Loading state -->
  {#if loading}
    <div class="loading-state">
      <div class="spinner"></div>
      <span>Loading tasks...</span>
    </div>
  {:else if tasks.length === 0}
    <div class="empty-state">
      <div class="empty-icon">📝</div>
      <h3>No {status} tasks</h3>
      <p>No tasks found matching your criteria.</p>
    </div>
  {:else}
    <!-- Virtual list container -->
    <div
      class="virtual-list"
      bind:this={virtualList}
      bind:clientHeight={containerHeight}
      on:scroll={handleScroll}
    >
      <div class="virtual-spacer" style="height: {totalHeight}px">
        <div class="visible-items" style="transform: translateY({visibleStart * itemHeight}px)">
          {#each visibleTasks as task (task.id)}
            <div class="task-item" class:selected={selectedTasks.has(task.id)}>
              <div class="task-checkbox">
                <input
                  type="checkbox"
                  checked={selectedTasks.has(task.id)}
                  on:change={() => toggleTaskSelection(task.id)}
                />
              </div>

              <div class="task-content" on:click={() => dispatch('selectTask', task.id)}>
                <div class="task-header">
                  <div class="task-id">{task.id}</div>
                  <div class="task-status {getStatusColor(task.status)}">
                    <span class="status-icon">{getStatusIcon(task.status)}</span>
                    {task.status}
                  </div>
                </div>

                <div class="task-info">
                  <div class="task-type">{task.type}</div>
                  <div class="task-priority">Priority: {task.priority}</div>
                  {#if task.retry_count > 0}
                    <div class="task-retries">Retries: {task.retry_count}/{task.max_retries}</div>
                  {/if}
                </div>

                <div class="task-footer">
                  <div class="task-time">
                    Created {getRelativeTime(task.created_at)}
                  </div>
                  {#if task.error}
                    <div class="task-error" title={task.error}>
                      Error: {task.error.substring(0, 50)}...
                    </div>
                  {/if}
                </div>
              </div>

              <div class="task-actions">
                {#if status === 'failed'}
                  <button
                    class="action-button retry"
                    on:click|stopPropagation={() => dispatch('retryTask', task.id)}
                    title="Retry task"
                  >
                    🔄
                  </button>
                {/if}
                {#if status === 'pending' || status === 'processing'}
                  <button
                    class="action-button cancel"
                    on:click|stopPropagation={() => dispatch('cancelTask', task.id)}
                    title="Cancel task"
                  >
                    ⏹️
                  </button>
                {/if}
                {#if status === 'completed' || status === 'failed'}
                  <button
                    class="action-button delete"
                    on:click|stopPropagation={() => dispatch('deleteTask', task.id)}
                    title="Delete task"
                  >
                    🗑️
                  </button>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .task-list {
    flex: 1;
    display: flex;
    flex-direction: column;
    background: white;
    min-height: 0;
  }

  :global(.dark-theme) .task-list {
    background: #111827;
  }

  .task-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 1rem;
    border-bottom: 1px solid #e2e8f0;
    gap: 1rem;
  }

  :global(.dark-theme) .task-toolbar {
    border-bottom: 1px solid #374151;
  }

  .search-controls {
    display: flex;
    gap: 0.5rem;
    flex: 1;
    max-width: 400px;
  }

  .search-input {
    flex: 1;
    padding: 0.5rem 0.75rem;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    font-size: 0.875rem;
  }

  :global(.dark-theme) .search-input {
    background: #1f2937;
    border-color: #374151;
    color: #f9fafb;
  }

  .search-input:focus {
    outline: none;
    border-color: #3b82f6;
    ring: 2px;
    ring-color: rgba(59, 130, 246, 0.1);
  }

  .sort-select {
    padding: 0.5rem 0.75rem;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    background: white;
  }

  :global(.dark-theme) .sort-select {
    background: #1f2937;
    border-color: #374151;
    color: #f9fafb;
  }

  .bulk-actions {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .selection-count {
    font-size: 0.875rem;
    color: #64748b;
  }

  :global(.dark-theme) .selection-count {
    color: #9ca3af;
  }

  .bulk-button {
    padding: 0.5rem 0.75rem;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  .bulk-button.secondary {
    background: white;
    color: #374151;
  }

  :global(.dark-theme) .bulk-button.secondary {
    background: #374151;
    color: #e5e7eb;
    border-color: #4b5563;
  }

  .bulk-button.primary {
    background: #3b82f6;
    color: white;
    border-color: #3b82f6;
  }

  .bulk-button.warning {
    background: #f59e0b;
    color: white;
    border-color: #f59e0b;
  }

  .bulk-button.danger {
    background: #ef4444;
    color: white;
    border-color: #ef4444;
  }

  .bulk-button:hover {
    opacity: 0.9;
  }

  .loading-state {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1rem;
    color: #64748b;
  }

  :global(.dark-theme) .loading-state {
    color: #9ca3af;
  }

  .spinner {
    width: 32px;
    height: 32px;
    border: 3px solid #e2e8f0;
    border-top: 3px solid #3b82f6;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  :global(.dark-theme) .spinner {
    border: 3px solid #374151;
    border-top: 3px solid #3b82f6;
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .empty-state {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    color: #64748b;
  }

  :global(.dark-theme) .empty-state {
    color: #9ca3af;
  }

  .empty-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    opacity: 0.5;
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

  .virtual-list {
    flex: 1;
    overflow-y: auto;
  }

  .virtual-spacer {
    position: relative;
  }

  .visible-items {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
  }

  .task-item {
    display: flex;
    align-items: center;
    height: 80px;
    padding: 0.75rem;
    border-bottom: 1px solid #f1f5f9;
    transition: background 0.2s;
    gap: 0.75rem;
  }

  :global(.dark-theme) .task-item {
    border-bottom: 1px solid #374151;
  }

  .task-item:hover {
    background: #f8fafc;
  }

  :global(.dark-theme) .task-item:hover {
    background: #1f2937;
  }

  .task-item.selected {
    background: #eff6ff;
    border-color: #bfdbfe;
  }

  :global(.dark-theme) .task-item.selected {
    background: #1e3a5f;
    border-color: #2563eb;
  }

  .task-checkbox {
    flex-shrink: 0;
  }

  .task-content {
    flex: 1;
    cursor: pointer;
    min-width: 0;
  }

  .task-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 0.5rem;
  }

  .task-id {
    font-family: monospace;
    font-size: 0.875rem;
    color: #374151;
    font-weight: 500;
  }

  :global(.dark-theme) .task-id {
    color: #d1d5db;
  }

  .task-status {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.25rem 0.5rem;
    border-radius: 0.375rem;
    font-size: 0.75rem;
    font-weight: 500;
  }

  .status-icon {
    font-size: 0.875rem;
  }

  .task-info {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-bottom: 0.5rem;
    font-size: 0.875rem;
    color: #64748b;
  }

  :global(.dark-theme) .task-info {
    color: #9ca3af;
  }

  .task-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 0.75rem;
    color: #9ca3af;
  }

  :global(.dark-theme) .task-footer {
    color: #6b7280;
  }

  .task-error {
    color: #dc2626;
    max-width: 200px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .task-actions {
    display: flex;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .action-button {
    width: 32px;
    height: 32px;
    border: none;
    border-radius: 0.375rem;
    background: #f1f5f9;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
    font-size: 0.875rem;
  }

  :global(.dark-theme) .action-button {
    background: #374151;
  }

  .action-button:hover {
    background: #e2e8f0;
  }

  :global(.dark-theme) .action-button:hover {
    background: #4b5563;
  }

  .action-button.retry:hover {
    background: #dbeafe;
  }

  :global(.dark-theme) .action-button.retry:hover {
    background: #1e40af;
  }

  .action-button.cancel:hover {
    background: #fef3c7;
  }

  :global(.dark-theme) .action-button.cancel:hover {
    background: #92400e;
  }

  .action-button.delete:hover {
    background: #fecaca;
  }

  :global(.dark-theme) .action-button.delete:hover {
    background: #991b1b;
  }

  /* Responsive design */
  @media (max-width: 768px) {
    .task-toolbar {
      flex-direction: column;
      align-items: stretch;
      gap: 0.75rem;
    }

    .search-controls {
      max-width: none;
    }

    .task-info {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.25rem;
    }

    .task-footer {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.25rem;
    }
  }
</style>