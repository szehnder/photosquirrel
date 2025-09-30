<script lang="ts">
  import type { QueueInfo } from '../lib/queue-api';
  import { formatDuration } from '../lib/queue-api';

  export let queues: QueueInfo[];
  export let totalCounts: {
    pending: number;
    processing: number;
    completed: number;
    failed: number;
  };

  $: totalTasks = totalCounts.pending + totalCounts.processing + totalCounts.completed + totalCounts.failed;
  $: processingRate = calculateProcessingRate();
  $: healthScore = calculateHealthScore();
  $: totalConcurrency = queues.reduce((sum, queue) => sum + (queue.concurrency || 1), 0);
  $: activeQueues = queues.filter(q => q.running).length;

  function calculateProcessingRate(): number {
    // Calculate tasks processed in the last update interval
    const completedAndFailed = totalCounts.completed + totalCounts.failed;
    return completedAndFailed;
  }

  function calculateHealthScore(): number {
    if (totalTasks === 0) return 100;

    const successRate = totalCounts.completed / (totalCounts.completed + totalCounts.failed || 1);
    const processingRatio = totalCounts.processing / totalTasks;
    const failureRatio = totalCounts.failed / totalTasks;

    // Health score based on success rate, active processing, and failure rate
    let score = successRate * 60; // Max 60 points for success rate
    score += Math.min(processingRatio * 30, 30); // Max 30 points for active processing
    score -= failureRatio * 40; // Subtract for failures

    return Math.max(0, Math.min(100, score));
  }

  function getHealthColor(score: number): string {
    if (score >= 80) return 'text-green-600';
    if (score >= 60) return 'text-yellow-600';
    if (score >= 40) return 'text-orange-600';
    return 'text-red-600';
  }

  function getHealthIcon(score: number): string {
    if (score >= 80) return '🟢';
    if (score >= 60) return '🟡';
    if (score >= 40) return '🟠';
    return '🔴';
  }

  function formatNumber(num: number): string {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  }

  function getCircularProgress(current: number, total: number): {
    circumference: number;
    offset: number;
    percentage: number;
  } {
    const radius = 18;
    const circumference = 2 * Math.PI * radius;
    const percentage = total > 0 ? (current / total) * 100 : 0;
    const offset = circumference - (percentage / 100) * circumference;

    return { circumference, offset, percentage };
  }
</script>

<div class="queue-overview">
  <!-- System Health -->
  <div class="overview-card health-card">
    <div class="card-header">
      <h3>System Health</h3>
      <div class="health-indicator {getHealthColor(healthScore)}">
        <span class="health-icon">{getHealthIcon(healthScore)}</span>
        <span class="health-score">{healthScore.toFixed(0)}%</span>
      </div>
    </div>
    <div class="card-content">
      <div class="health-metrics">
        <div class="metric">
          <span class="metric-label">Active Queues</span>
          <span class="metric-value">{activeQueues}/{queues.length}</span>
        </div>
        <div class="metric">
          <span class="metric-label">Total Workers</span>
          <span class="metric-value">{totalConcurrency}</span>
        </div>
        <div class="metric">
          <span class="metric-label">Processing Rate</span>
          <span class="metric-value">{formatNumber(processingRate)}/min</span>
        </div>
      </div>
    </div>
  </div>

  <!-- Task Counts -->
  <div class="overview-card">
    <div class="card-header">
      <h3>Task Status</h3>
      <div class="total-count">{formatNumber(totalTasks)} total</div>
    </div>
    <div class="card-content">
      <div class="status-grid">
        <div class="status-item pending">
          <div class="status-circle">
            <svg class="circle-progress" width="40" height="40">
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#e2e8f0"
                stroke-width="4"
              />
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#3b82f6"
                stroke-width="4"
                stroke-dasharray="{getCircularProgress(totalCounts.pending, totalTasks).circumference}"
                stroke-dashoffset="{getCircularProgress(totalCounts.pending, totalTasks).offset}"
                transform="rotate(-90 20 20)"
              />
            </svg>
            <span class="circle-text">⏳</span>
          </div>
          <div class="status-details">
            <div class="status-count">{formatNumber(totalCounts.pending)}</div>
            <div class="status-label">Pending</div>
          </div>
        </div>

        <div class="status-item processing">
          <div class="status-circle">
            <svg class="circle-progress" width="40" height="40">
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#e2e8f0"
                stroke-width="4"
              />
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#f59e0b"
                stroke-width="4"
                stroke-dasharray="{getCircularProgress(totalCounts.processing, totalTasks).circumference}"
                stroke-dashoffset="{getCircularProgress(totalCounts.processing, totalTasks).offset}"
                transform="rotate(-90 20 20)"
              />
            </svg>
            <span class="circle-text">⚡</span>
          </div>
          <div class="status-details">
            <div class="status-count">{formatNumber(totalCounts.processing)}</div>
            <div class="status-label">Processing</div>
          </div>
        </div>

        <div class="status-item completed">
          <div class="status-circle">
            <svg class="circle-progress" width="40" height="40">
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#e2e8f0"
                stroke-width="4"
              />
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#10b981"
                stroke-width="4"
                stroke-dasharray="{getCircularProgress(totalCounts.completed, totalTasks).circumference}"
                stroke-dashoffset="{getCircularProgress(totalCounts.completed, totalTasks).offset}"
                transform="rotate(-90 20 20)"
              />
            </svg>
            <span class="circle-text">✅</span>
          </div>
          <div class="status-details">
            <div class="status-count">{formatNumber(totalCounts.completed)}</div>
            <div class="status-label">Completed</div>
          </div>
        </div>

        <div class="status-item failed">
          <div class="status-circle">
            <svg class="circle-progress" width="40" height="40">
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#e2e8f0"
                stroke-width="4"
              />
              <circle
                cx="20"
                cy="20"
                r="18"
                fill="none"
                stroke="#ef4444"
                stroke-width="4"
                stroke-dasharray="{getCircularProgress(totalCounts.failed, totalTasks).circumference}"
                stroke-dashoffset="{getCircularProgress(totalCounts.failed, totalTasks).offset}"
                transform="rotate(-90 20 20)"
              />
            </svg>
            <span class="circle-text">❌</span>
          </div>
          <div class="status-details">
            <div class="status-count">{formatNumber(totalCounts.failed)}</div>
            <div class="status-label">Failed</div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- Queue Performance -->
  <div class="overview-card performance-card">
    <div class="card-header">
      <h3>Queue Performance</h3>
    </div>
    <div class="card-content">
      <div class="performance-list">
        {#each queues as queue}
          <div class="performance-item">
            <div class="queue-info">
              <div class="queue-name">{queue.name}</div>
              <div class="queue-status" class:running={queue.running}>
                {queue.running ? 'Running' : 'Stopped'}
              </div>
            </div>
            <div class="queue-metrics">
              <div class="metric-small">
                <span class="metric-value">{queue.metrics.pending_count + queue.metrics.processing_count}</span>
                <span class="metric-label">Active</span>
              </div>
              <div class="metric-small">
                <span class="metric-value">{queue.concurrency || 1}</span>
                <span class="metric-label">Workers</span>
              </div>
              <div class="metric-small">
                <span class="metric-value">{formatDuration(queue.metrics.average_latency)}</span>
                <span class="metric-label">Avg Time</span>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>
  </div>
</div>

<style>
  .queue-overview {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .queue-overview .overview-card:last-child {
    grid-column: 1 / -1;
  }

  .overview-card {
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 0.5rem;
    overflow: hidden;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  :global(.dark-theme) .overview-card {
    background: #1a1a1a;
    border-color: #404040;
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #f1f5f9;
    background: #f8fafc;
  }

  :global(.dark-theme) .card-header {
    background: #2d2d2d;
    border-bottom-color: #404040;
  }

  .card-header h3 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: #1a202c;
  }

  :global(.dark-theme) .card-header h3 {
    color: #e5e7eb;
  }

  .card-content {
    padding: 1rem 1.25rem;
  }

  .health-card {
    border-left: 4px solid #10b981;
  }

  .health-indicator {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: 600;
  }

  .health-icon {
    font-size: 1.125rem;
  }

  .total-count {
    font-size: 0.875rem;
    color: #64748b;
    font-weight: 500;
  }

  .health-metrics {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 0.75rem;
  }

  .metric {
    text-align: center;
  }

  .metric-label {
    display: block;
    font-size: 0.75rem;
    color: #64748b;
    margin-bottom: 0.25rem;
  }

  .metric-value {
    font-size: 1.125rem;
    font-weight: 600;
    color: #1a202c;
  }

  .status-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 1rem;
  }

  .status-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .status-circle {
    position: relative;
    flex-shrink: 0;
  }

  .circle-progress {
    transform: rotate(-90deg);
  }

  .circle-text {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 0.875rem;
  }

  .status-details {
    min-width: 0;
  }

  .status-count {
    font-size: 1.25rem;
    font-weight: 600;
    color: #1a202c;
    line-height: 1;
  }

  .status-label {
    font-size: 0.75rem;
    color: #64748b;
    margin-top: 0.125rem;
  }

  .performance-list {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  .performance-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0.5rem;
    background: #f8fafc;
    border-radius: 0.375rem;
    min-width: 100px;
    flex: 1;
    text-align: center;
  }

  .queue-info {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    margin-bottom: 0.5rem;
  }

  .queue-name {
    font-weight: 500;
    color: #1a202c;
  }

  .queue-status {
    font-size: 0.75rem;
    color: #ef4444;
  }

  .queue-status.running {
    color: #10b981;
  }

  .queue-metrics {
    display: flex;
    gap: 0.75rem;
    justify-content: center;
  }

  .metric-small {
    text-align: center;
  }

  .metric-small .metric-value {
    display: block;
    font-size: 0.875rem;
    font-weight: 600;
    color: #1a202c;
    line-height: 1;
  }

  .metric-small .metric-label {
    font-size: 0.625rem;
    color: #64748b;
    margin-top: 0.125rem;
  }

  /* Responsive adjustments */
  @media (max-width: 768px) {
    .queue-overview {
      grid-template-columns: 1fr;
    }

    .queue-overview .overview-card:last-child {
      grid-column: 1;
    }

    .status-grid {
      grid-template-columns: 1fr;
    }

    .health-metrics {
      grid-template-columns: repeat(2, 1fr);
    }

    .performance-list {
      flex-direction: column;
    }

    .performance-item {
      min-width: auto;
    }
  }

  @media (max-width: 480px) {
    .health-metrics {
      grid-template-columns: 1fr;
      gap: 0.5rem;
    }

    .queue-metrics {
      flex-direction: column;
      gap: 0.25rem;
    }

    .metric-small {
      display: flex;
      justify-content: space-between;
      align-items: center;
      text-align: left;
    }

    .metric-small .metric-value {
      order: 2;
    }

    .metric-small .metric-label {
      order: 1;
    }
  }
</style>