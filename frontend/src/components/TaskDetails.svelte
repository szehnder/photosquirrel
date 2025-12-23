<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { formatTimestamp, formatDuration, getStatusColor, getStatusIcon, type QueueAPI, type TaskListItem } from '../lib/queue-api';

  export let queueName: string;
  export let taskId: string;
  export let api: QueueAPI;

  const dispatch = createEventDispatcher<{
    close: void;
    retryTask: string;
    cancelTask: string;
    deleteTask: string;
  }>();

  let task: TaskListItem | null = null;
  let loading = true;
  let error: string | null = null;
  let showRawPayload = false;

  onMount(async () => {
    await loadTaskDetails();
  });

  async function loadTaskDetails() {
    loading = true;
    error = null;

    try {
      task = await api.getTaskDetails(queueName, taskId);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to load task details';
    } finally {
      loading = false;
    }
  }

  function handleClose() {
    dispatch('close');
  }

  function handleAction(action: string) {
    dispatch(action as any, taskId);
    handleClose();
  }

  function copyToClipboard(text: string) {
    navigator.clipboard.writeText(text).then(() => {
      // Could show a toast notification here
    });
  }

  function formatPayload(payload: any): string {
    if (!payload) return 'No payload';
    return JSON.stringify(payload, null, 2);
  }

  function getTaskDuration(): string {
    if (!task) return 'Unknown';

    const created = new Date(task.created_at);
    const updated = new Date(task.updated_at);
    const duration = updated.getTime() - created.getTime();

    return formatDuration(duration * 1000000); // Convert ms to ns for formatDuration
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      handleClose();
    }
  }
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="modal-overlay" on:click={handleClose}>
  <div class="modal-content" on:click|stopPropagation>
    <div class="modal-header">
      <div class="header-title">
        <h2>Task Details</h2>
        {#if task}
          <div class="task-status-badge {getStatusColor(task.status)}">
            <span class="status-icon">{getStatusIcon(task.status)}</span>
            {task.status}
          </div>
        {/if}
      </div>
      <button class="close-button" on:click={handleClose}>✕</button>
    </div>

    <div class="modal-body">
      {#if loading}
        <div class="loading-state">
          <div class="spinner"></div>
          <p>Loading task details...</p>
        </div>
      {:else if error}
        <div class="error-state">
          <div class="error-icon">⚠️</div>
          <p>{error}</p>
          <button class="retry-button" on:click={loadTaskDetails}>
            Retry
          </button>
        </div>
      {:else if task}
        <div class="task-details">
          <!-- Basic Information -->
          <div class="details-section">
            <h3>Basic Information</h3>
            <div class="info-grid">
              <div class="info-item">
                <label>Task ID</label>
                <div class="value-with-copy">
                  <code class="task-id">{task.id}</code>
                  <button class="copy-button" on:click={() => copyToClipboard(task.id)} title="Copy ID">
                    📋
                  </button>
                </div>
              </div>
              <div class="info-item">
                <label>Type</label>
                <span class="task-type">{task.type}</span>
              </div>
              <div class="info-item">
                <label>Queue</label>
                <span>{queueName}</span>
              </div>
              <div class="info-item">
                <label>Priority</label>
                <span class="priority">{task.priority}</span>
              </div>
            </div>
          </div>

          <!-- Timing Information -->
          <div class="details-section">
            <h3>Timing</h3>
            <div class="info-grid">
              <div class="info-item">
                <label>Created</label>
                <span title={task.created_at}>{formatTimestamp(task.created_at)}</span>
              </div>
              <div class="info-item">
                <label>Updated</label>
                <span title={task.updated_at}>{formatTimestamp(task.updated_at)}</span>
              </div>
              {#if task.scheduled_at}
                <div class="info-item">
                  <label>Scheduled</label>
                  <span title={task.scheduled_at}>{formatTimestamp(task.scheduled_at)}</span>
                </div>
              {/if}
              <div class="info-item">
                <label>Duration</label>
                <span>{getTaskDuration()}</span>
              </div>
            </div>
          </div>

          <!-- Retry Information -->
          {#if task.retry_count > 0 || task.max_retries > 0}
            <div class="details-section">
              <h3>Retry Information</h3>
              <div class="info-grid">
                <div class="info-item">
                  <label>Retry Count</label>
                  <span class="retry-count">{task.retry_count}</span>
                </div>
                <div class="info-item">
                  <label>Max Retries</label>
                  <span>{task.max_retries}</span>
                </div>
                <div class="info-item">
                  <label>Remaining</label>
                  <span class="retries-remaining">
                    {Math.max(0, task.max_retries - task.retry_count)}
                  </span>
                </div>
              </div>
            </div>
          {/if}

          <!-- Error Information -->
          {#if task.error}
            <div class="details-section error-section">
              <h3>Error Details</h3>
              <div class="error-content">
                <pre class="error-message">{task.error}</pre>
                <button class="copy-button" on:click={() => copyToClipboard(task.error)} title="Copy error">
                  📋 Copy Error
                </button>
              </div>
            </div>
          {/if}

          <!-- Payload Information -->
          {#if task.payload}
            <div class="details-section">
              <div class="section-header">
                <h3>Payload</h3>
                <div class="payload-controls">
                  <button
                    class="toggle-button"
                    class:active={showRawPayload}
                    on:click={() => showRawPayload = !showRawPayload}
                  >
                    {showRawPayload ? 'Pretty' : 'Raw'}
                  </button>
                  <button class="copy-button" on:click={() => copyToClipboard(formatPayload(task.payload))}>
                    📋 Copy
                  </button>
                </div>
              </div>

              {#if showRawPayload}
                <pre class="payload-raw">{formatPayload(task.payload)}</pre>
              {:else}
                <div class="payload-pretty">
                  {#each Object.entries(task.payload) as [key, value]}
                    <div class="payload-item">
                      <label>{key}</label>
                      <span class="payload-value">
                        {typeof value === 'object' ? JSON.stringify(value) : value}
                      </span>
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          {/if}
        </div>
      {/if}
    </div>

    {#if task && !loading && !error}
      <div class="modal-footer">
        <div class="action-buttons">
          {#if task.status === 'failed'}
            <button class="action-button retry" on:click={() => handleAction('retryTask')}>
              🔄 Retry
            </button>
          {/if}
          {#if task.status === 'pending'}
            <button class="action-button cancel" on:click={() => handleAction('cancelTask')}>
              ⏹️ Cancel
            </button>
          {/if}
          {#if task.status === 'completed' || task.status === 'failed'}
            <button class="action-button delete" on:click={() => handleAction('deleteTask')}>
              🗑️ Delete
            </button>
          {/if}
        </div>
        <button class="close-button-secondary" on:click={handleClose}>
          Close
        </button>
      </div>
    {/if}
  </div>
</div>

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 1rem;
  }

  .modal-content {
    background: white;
    border-radius: 0.75rem;
    max-width: 800px;
    width: 100%;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
  }

  :global(.dark-theme) .modal-content {
    background: #1f2937;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem;
    border-bottom: 1px solid #e2e8f0;
  }

  :global(.dark-theme) .modal-header {
    border-bottom: 1px solid #374151;
  }

  .header-title {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .header-title h2 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .header-title h2 {
    color: #f9fafb;
  }

  .task-status-badge {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.375rem 0.75rem;
    border-radius: 0.5rem;
    font-size: 0.875rem;
    font-weight: 500;
  }

  .status-icon {
    font-size: 1rem;
  }

  .close-button {
    background: none;
    border: none;
    font-size: 1.25rem;
    color: #64748b;
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 0.375rem;
    transition: all 0.2s;
  }

  :global(.dark-theme) .close-button {
    color: #9ca3af;
  }

  .close-button:hover {
    background: #f1f5f9;
    color: #374151;
  }

  :global(.dark-theme) .close-button:hover {
    background: #374151;
    color: #e5e7eb;
  }

  .modal-body {
    flex: 1;
    overflow-y: auto;
    padding: 0;
  }

  .loading-state, .error-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem 2rem;
    color: #64748b;
  }

  :global(.dark-theme) .loading-state,
  :global(.dark-theme) .error-state {
    color: #9ca3af;
  }

  .spinner {
    width: 32px;
    height: 32px;
    border: 3px solid #e2e8f0;
    border-top: 3px solid #3b82f6;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 1rem;
  }

  :global(.dark-theme) .spinner {
    border: 3px solid #374151;
    border-top: 3px solid #3b82f6;
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .error-icon {
    font-size: 2rem;
    margin-bottom: 1rem;
  }

  .retry-button {
    margin-top: 1rem;
    padding: 0.5rem 1rem;
    background: #3b82f6;
    color: white;
    border: none;
    border-radius: 0.375rem;
    cursor: pointer;
  }

  .task-details {
    padding: 1.5rem 2rem;
  }

  .details-section {
    margin-bottom: 2rem;
  }

  .details-section:last-child {
    margin-bottom: 0;
  }

  .details-section h3 {
    margin: 0 0 1rem 0;
    font-size: 1rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .details-section h3 {
    color: #f9fafb;
  }

  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }

  .payload-controls {
    display: flex;
    gap: 0.5rem;
  }

  .info-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1rem;
  }

  .info-item {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .info-item label {
    font-size: 0.75rem;
    font-weight: 500;
    color: #64748b;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  :global(.dark-theme) .info-item label {
    color: #9ca3af;
  }

  .value-with-copy {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .task-id {
    font-family: monospace;
    background: #f1f5f9;
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
    font-size: 0.875rem;
    word-break: break-all;
  }

  :global(.dark-theme) .task-id {
    background: #374151;
    color: #f3f4f6;
  }

  .task-type {
    background: #eff6ff;
    color: #1d4ed8;
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
    font-size: 0.875rem;
    font-weight: 500;
  }

  :global(.dark-theme) .task-type {
    background: #1e3a8a;
    color: #bfdbfe;
  }

  .priority {
    font-weight: 600;
    color: #7c3aed;
  }

  .retry-count {
    font-weight: 600;
    color: #dc2626;
  }

  .retries-remaining {
    font-weight: 600;
    color: #059669;
  }

  .copy-button {
    background: #f1f5f9;
    border: 1px solid #d1d5db;
    border-radius: 0.25rem;
    padding: 0.25rem 0.5rem;
    font-size: 0.75rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  :global(.dark-theme) .copy-button {
    background: #374151;
    border-color: #4b5563;
    color: #e5e7eb;
  }

  .copy-button:hover {
    background: #e2e8f0;
  }

  :global(.dark-theme) .copy-button:hover {
    background: #4b5563;
  }

  .toggle-button {
    background: #f1f5f9;
    border: 1px solid #d1d5db;
    border-radius: 0.25rem;
    padding: 0.25rem 0.5rem;
    font-size: 0.75rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  :global(.dark-theme) .toggle-button {
    background: #374151;
    border-color: #4b5563;
    color: #e5e7eb;
  }

  .toggle-button.active {
    background: #3b82f6;
    color: white;
    border-color: #3b82f6;
  }

  .error-section {
    border-left: 4px solid #ef4444;
    padding-left: 1rem;
    background: #fef2f2;
    padding: 1rem;
    border-radius: 0.5rem;
  }

  :global(.dark-theme) .error-section {
    background: #7f1d1d;
  }

  .error-content {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .error-message {
    background: #7f1d1d;
    color: #fef2f2;
    padding: 1rem;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    white-space: pre-wrap;
    word-wrap: break-word;
    margin: 0;
  }

  .payload-raw {
    background: #1f2937;
    color: #f9fafb;
    padding: 1rem;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    white-space: pre-wrap;
    word-wrap: break-word;
    margin: 0;
    overflow-x: auto;
  }

  .payload-pretty {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 0.375rem;
    padding: 1rem;
  }

  :global(.dark-theme) .payload-pretty {
    background: #111827;
    border-color: #374151;
  }

  .payload-item {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    margin-bottom: 0.75rem;
  }

  .payload-item:last-child {
    margin-bottom: 0;
  }

  .payload-item label {
    font-size: 0.75rem;
    font-weight: 500;
    color: #64748b;
  }

  :global(.dark-theme) .payload-item label {
    color: #9ca3af;
  }

  .payload-value {
    font-family: monospace;
    font-size: 0.875rem;
    color: #374151;
    word-break: break-word;
  }

  :global(.dark-theme) .payload-value {
    color: #d1d5db;
  }

  .modal-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem;
    border-top: 1px solid #e2e8f0;
    background: #f8fafc;
  }

  :global(.dark-theme) .modal-footer {
    border-top: 1px solid #374151;
    background: #111827;
  }

  .action-buttons {
    display: flex;
    gap: 0.5rem;
  }

  .action-button {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 0.375rem;
    font-size: 0.875rem;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s;
  }

  .action-button.retry {
    background: #3b82f6;
    color: white;
  }

  .action-button.cancel {
    background: #f59e0b;
    color: white;
  }

  .action-button.delete {
    background: #ef4444;
    color: white;
  }

  .action-button:hover {
    opacity: 0.9;
  }

  .close-button-secondary {
    padding: 0.5rem 1rem;
    background: white;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    color: #374151;
    cursor: pointer;
    transition: all 0.2s;
  }

  :global(.dark-theme) .close-button-secondary {
    background: #374151;
    border-color: #4b5563;
    color: #e5e7eb;
  }

  .close-button-secondary:hover {
    background: #f9fafb;
  }

  :global(.dark-theme) .close-button-secondary:hover {
    background: #4b5563;
  }

  /* Responsive design */
  @media (max-width: 768px) {
    .modal-overlay {
      padding: 0.5rem;
    }

    .modal-header {
      padding: 1rem;
    }

    .header-title {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.5rem;
    }

    .task-details {
      padding: 1rem;
    }

    .info-grid {
      grid-template-columns: 1fr;
    }

    .modal-footer {
      padding: 1rem;
      flex-direction: column;
      gap: 1rem;
    }

    .action-buttons {
      width: 100%;
      justify-content: center;
    }
  }
</style>