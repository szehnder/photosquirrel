// Svelte store for queue state management
import { writable, derived, get } from 'svelte/store';
import type {
  QueueMetrics,
  QueueInfo,
  TaskListItem,
  TaskListResponse,
  QueueAPI
} from './queue-api';
import type {
  QueueWebSocket,
  TaskUpdateMessage,
  QueueUpdateMessage
} from './websocket';

// Store interfaces
export interface QueueStoreState {
  queues: Record<string, QueueInfo>;
  tasks: Record<string, TaskListItem[]>;
  selectedQueue: string | null;
  selectedTask: string | null;
  loading: boolean;
  error: string | null;
  connected: boolean;
  lastUpdate: number;
}

export interface TaskFilters {
  status: string;
  search: string;
  sort: string;
  page: number;
  limit: number;
}

// Initial state
const initialState: QueueStoreState = {
  queues: {},
  tasks: {},
  selectedQueue: null,
  selectedTask: null,
  loading: false,
  error: null,
  connected: false,
  lastUpdate: 0,
};

const initialFilters: TaskFilters = {
  status: 'pending',
  search: '',
  sort: 'created_at',
  page: 1,
  limit: 50,
};

// Create stores
export const queueStore = writable<QueueStoreState>(initialState);
export const taskFilters = writable<TaskFilters>(initialFilters);

// Derived stores
export const selectedQueueInfo = derived(
  [queueStore, taskFilters],
  ([$queueStore, $taskFilters]) => {
    if (!$queueStore.selectedQueue) return null;
    return $queueStore.queues[$queueStore.selectedQueue] || null;
  }
);

export const currentTasks = derived(
  [queueStore, taskFilters],
  ([$queueStore, $taskFilters]) => {
    if (!$queueStore.selectedQueue) return [];
    const key = `${$queueStore.selectedQueue}-${$taskFilters.status}`;
    return $queueStore.tasks[key] || [];
  }
);

export const totalQueueCount = derived(
  queueStore,
  ($queueStore) => Object.keys($queueStore.queues).length
);

export const totalTaskCounts = derived(
  queueStore,
  ($queueStore) => {
    let pending = 0, processing = 0, completed = 0, failed = 0;

    Object.values($queueStore.queues).forEach(queue => {
      pending += queue.metrics.pending_count;
      processing += queue.metrics.processing_count;
      completed += queue.metrics.completed_count;
      failed += queue.metrics.failed_count;
    });

    return { pending, processing, completed, failed };
  }
);

// Store actions
export class QueueStore {
  private api: QueueAPI;
  private ws: QueueWebSocket;

  constructor(api: QueueAPI, ws: QueueWebSocket) {
    this.api = api;
    this.ws = ws;
    this.setupWebSocketHandlers();
  }

  private setupWebSocketHandlers(): void {
    this.ws.onConnect(() => {
      queueStore.update(state => ({ ...state, connected: true, error: null }));
    });

    this.ws.onDisconnect(() => {
      queueStore.update(state => ({ ...state, connected: false }));
    });

    this.ws.onError(() => {
      queueStore.update(state => ({
        ...state,
        connected: false,
        error: 'WebSocket connection error'
      }));
    });

    this.ws.onMetricsUpdate((metrics) => {
      this.updateMetrics(metrics);
    });

    this.ws.onTaskUpdate((update) => {
      this.handleTaskUpdate(update);
    });

    this.ws.onQueueUpdate((update) => {
      this.handleQueueUpdate(update);
    });
  }

  async loadQueues(): Promise<void> {
    queueStore.update(state => ({ ...state, loading: true, error: null }));

    try {
      const response = await this.api.getQueues();

      const queues: Record<string, QueueInfo> = {};
      response.queues.forEach(queue => {
        queues[queue.name] = queue;
      });

      queueStore.update(state => ({
        ...state,
        queues,
        loading: false,
        lastUpdate: Date.now(),
      }));

      // Auto-select first queue if none selected
      const currentState = get(queueStore);
      if (!currentState.selectedQueue && response.queues.length > 0) {
        this.selectQueue(response.queues[0].name);
      }

    } catch (error) {
      queueStore.update(state => ({
        ...state,
        loading: false,
        error: error instanceof Error ? error.message : 'Failed to load queues',
      }));
    }
  }

  async loadTasks(queueName?: string): Promise<void> {
    const currentState = get(queueStore);
    const currentFilters = get(taskFilters);
    const targetQueue = queueName || currentState.selectedQueue;

    if (!targetQueue) return;

    queueStore.update(state => ({ ...state, loading: true }));

    try {
      const response = await this.api.getQueueTasks(
        targetQueue,
        currentFilters.status,
        currentFilters.page,
        currentFilters.limit,
        currentFilters.search || undefined,
        currentFilters.sort
      );

      const key = `${targetQueue}-${currentFilters.status}`;

      queueStore.update(state => ({
        ...state,
        tasks: {
          ...state.tasks,
          [key]: response.tasks,
        },
        loading: false,
      }));

    } catch (error) {
      queueStore.update(state => ({
        ...state,
        loading: false,
        error: error instanceof Error ? error.message : 'Failed to load tasks',
      }));
    }
  }

  selectQueue(queueName: string): void {
    queueStore.update(state => ({
      ...state,
      selectedQueue: queueName,
      selectedTask: null,
    }));

    // Load tasks for the selected queue
    this.loadTasks(queueName);
  }

  selectTask(taskId: string): void {
    queueStore.update(state => ({
      ...state,
      selectedTask: taskId,
    }));
  }

  updateFilters(newFilters: Partial<TaskFilters>): void {
    taskFilters.update(filters => ({ ...filters, ...newFilters }));

    // Reload tasks with new filters
    const currentState = get(queueStore);
    if (currentState.selectedQueue) {
      this.loadTasks(currentState.selectedQueue);
    }
  }

  private updateMetrics(metrics: Record<string, QueueMetrics>): void {
    queueStore.update(state => {
      const updatedQueues = { ...state.queues };

      Object.entries(metrics).forEach(([queueName, queueMetrics]) => {
        if (updatedQueues[queueName]) {
          updatedQueues[queueName] = {
            ...updatedQueues[queueName],
            metrics: queueMetrics,
          };
        }
      });

      return {
        ...state,
        queues: updatedQueues,
        lastUpdate: Date.now(),
      };
    });
  }

  private handleTaskUpdate(update: TaskUpdateMessage): void {
    // Refresh tasks for the affected queue
    if (get(queueStore).selectedQueue === update.queue_name) {
      this.loadTasks(update.queue_name);
    }
  }

  private handleQueueUpdate(update: QueueUpdateMessage): void {
    // Refresh queue list and tasks
    this.loadQueues();

    if (get(queueStore).selectedQueue === update.queue_name) {
      this.loadTasks(update.queue_name);
    }
  }

  // Task actions
  async retryTask(queueName: string, taskId: string): Promise<void> {
    try {
      await this.api.retryTask(queueName, taskId);
      // Task update will be handled by WebSocket
    } catch (error) {
      queueStore.update(state => ({
        ...state,
        error: error instanceof Error ? error.message : 'Failed to retry task',
      }));
    }
  }

  async cancelTask(queueName: string, taskId: string): Promise<void> {
    try {
      await this.api.cancelTask(queueName, taskId);
      // Task update will be handled by WebSocket
    } catch (error) {
      queueStore.update(state => ({
        ...state,
        error: error instanceof Error ? error.message : 'Failed to cancel task',
      }));
    }
  }

  async deleteTask(queueName: string, taskId: string): Promise<void> {
    try {
      await this.api.deleteTask(queueName, taskId);
      // Task update will be handled by WebSocket
    } catch (error) {
      queueStore.update(state => ({
        ...state,
        error: error instanceof Error ? error.message : 'Failed to delete task',
      }));
    }
  }

  async clearQueue(queueName: string, status: 'completed' | 'failed'): Promise<void> {
    try {
      await this.api.clearQueue(queueName, status);
      // Queue update will be handled by WebSocket
    } catch (error) {
      queueStore.update(state => ({
        ...state,
        error: error instanceof Error ? error.message : 'Failed to clear queue',
      }));
    }
  }

  clearError(): void {
    queueStore.update(state => ({ ...state, error: null }));
  }

  connect(): void {
    this.ws.connect();
  }

  disconnect(): void {
    this.ws.disconnect();
  }
}

// Export singleton instance
let queueStoreInstance: QueueStore | null = null;

export function getQueueStore(api: QueueAPI, ws: QueueWebSocket): QueueStore {
  if (!queueStoreInstance) {
    queueStoreInstance = new QueueStore(api, ws);
  }
  return queueStoreInstance;
}