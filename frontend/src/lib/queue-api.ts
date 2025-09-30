// Queue monitoring API client
export interface QueueMetrics {
  pending_count: number;
  processing_count: number;
  completed_count: number;
  failed_count: number;
  total_processed: number;
  average_latency: number; // duration in nanoseconds
  last_updated: string;
  task_type_metrics: Record<string, TaskTypeMetrics>;
}

export interface TaskTypeMetrics {
  processed: number;
  succeeded: number;
  failed: number;
  average_latency: number;
  last_processed: string;
}

export interface TaskListItem {
  id: string;
  type: string;
  status: string;
  priority: number;
  retry_count: number;
  max_retries: number;
  created_at: string;
  updated_at: string;
  scheduled_at?: string;
  error?: string;
  payload?: Record<string, any>;
}

export interface TaskListResponse {
  tasks: TaskListItem[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
  status: string;
  queue_name: string;
}

export interface QueueInfo {
  name: string;
  metrics: QueueMetrics;
  running: boolean;
  concurrency?: number; // Number of concurrent workers for this queue
  max_concurrency?: number; // Maximum allowed concurrent workers
}

export interface QueuesResponse {
  queues: QueueInfo[];
  total_queues: number;
  timestamp: number;
}

export interface ActionResponse {
  status: string;
  message: string;
  task_id?: string;
  count?: number;
}

export class QueueAPI {
  private baseUrl: string;

  constructor(baseUrl: string = 'http://localhost:8081') {
    this.baseUrl = baseUrl;
  }

  // Update the base URL for dynamic port support
  updateBaseUrl(baseUrl: string): void {
    if (baseUrl !== this.baseUrl) {
      console.log(`Updating QueueAPI base URL from ${this.baseUrl} to ${baseUrl}`);
      this.baseUrl = baseUrl;
    }
  }

  getBaseUrl(): string {
    return this.baseUrl;
  }

  private async fetchJSON<T>(path: string, options?: RequestInit): Promise<T> {
    const url = `${this.baseUrl}${path}`;
    const response = await fetch(url, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...options?.headers,
      },
    });

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    return response.json();
  }

  // Queue Management
  async getQueues(): Promise<QueuesResponse> {
    return this.fetchJSON<QueuesResponse>('/api/queues');
  }

  async getQueueTasks(
    queueName: string,
    status: string = 'pending',
    page: number = 1,
    limit: number = 50,
    search?: string,
    sort?: string
  ): Promise<TaskListResponse> {
    const params = new URLSearchParams({
      status,
      page: page.toString(),
      limit: limit.toString(),
    });

    if (search) params.append('search', search);
    if (sort) params.append('sort', sort);

    return this.fetchJSON<TaskListResponse>(`/api/queues/${queueName}/tasks?${params}`);
  }

  async getTaskDetails(queueName: string, taskId: string): Promise<TaskListItem> {
    return this.fetchJSON<TaskListItem>(`/api/queues/${queueName}/task/${taskId}`);
  }

  // Task Actions
  async retryTask(queueName: string, taskId: string): Promise<ActionResponse> {
    return this.fetchJSON<ActionResponse>(`/api/queues/${queueName}/task/${taskId}/retry`, {
      method: 'POST',
    });
  }

  async cancelTask(queueName: string, taskId: string): Promise<ActionResponse> {
    return this.fetchJSON<ActionResponse>(`/api/queues/${queueName}/task/${taskId}/cancel`, {
      method: 'POST',
    });
  }

  async deleteTask(queueName: string, taskId: string): Promise<ActionResponse> {
    return this.fetchJSON<ActionResponse>(`/api/queues/${queueName}/task/${taskId}`, {
      method: 'DELETE',
    });
  }

  async clearQueue(queueName: string, status: 'completed' | 'failed'): Promise<ActionResponse> {
    return this.fetchJSON<ActionResponse>(`/api/queues/${queueName}/clear`, {
      method: 'POST',
      body: JSON.stringify({ status }),
    });
  }

  // Metrics
  async getMetrics(): Promise<string> {
    const response = await fetch(`${this.baseUrl}/api/metrics`);
    return response.text();
  }

  async getStats(): Promise<{ metrics: Record<string, QueueMetrics>; timestamp: number }> {
    return this.fetchJSON<{ metrics: Record<string, QueueMetrics>; timestamp: number }>('/api/stats');
  }
}

// Helper functions
export function formatDuration(nanoseconds: number): string {
  if (nanoseconds < 1000) return `${nanoseconds}ns`;

  const microseconds = nanoseconds / 1000;
  if (microseconds < 1000) return `${microseconds.toFixed(1)}μs`;

  const milliseconds = microseconds / 1000;
  if (milliseconds < 1000) return `${milliseconds.toFixed(1)}ms`;

  const seconds = milliseconds / 1000;
  if (seconds < 60) return `${seconds.toFixed(1)}s`;

  const minutes = seconds / 60;
  if (minutes < 60) return `${minutes.toFixed(1)}m`;

  const hours = minutes / 60;
  return `${hours.toFixed(1)}h`;
}

export function formatTimestamp(timestamp: string): string {
  return new Date(timestamp).toLocaleString();
}

export function getStatusColor(status: string): string {
  switch (status) {
    case 'pending':
      return 'text-blue-600 bg-blue-100';
    case 'processing':
      return 'text-yellow-600 bg-yellow-100';
    case 'completed':
      return 'text-green-600 bg-green-100';
    case 'failed':
      return 'text-red-600 bg-red-100';
    case 'retrying':
      return 'text-orange-600 bg-orange-100';
    default:
      return 'text-gray-600 bg-gray-100';
  }
}

export function getStatusIcon(status: string): string {
  switch (status) {
    case 'pending':
      return '⏳';
    case 'processing':
      return '⚡';
    case 'completed':
      return '✅';
    case 'failed':
      return '❌';
    case 'retrying':
      return '🔄';
    default:
      return '❓';
  }
}