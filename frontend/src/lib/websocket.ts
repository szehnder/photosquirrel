// WebSocket client for real-time queue updates
import type { QueueMetrics } from './queue-api';

export interface WebSocketMessage {
  type: string;
  timestamp: number;
  data: any;
}

export interface TaskUpdateMessage {
  queue_name: string;
  task_id: string;
  action: string;
  status?: string;
}

export interface QueueUpdateMessage {
  queue_name: string;
  action: string;
  data?: Record<string, any>;
}

export type MessageHandler = (message: WebSocketMessage) => void;
export type MetricsHandler = (metrics: Record<string, QueueMetrics>) => void;
export type TaskUpdateHandler = (update: TaskUpdateMessage) => void;
export type QueueUpdateHandler = (update: QueueUpdateMessage) => void;

export class QueueWebSocket {
  private ws: WebSocket | null = null;
  private url: string;
  private baseUrl: string;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 10;
  private reconnectDelay = 1000; // Start with 1 second
  private maxReconnectDelay = 30000; // Max 30 seconds
  private reconnectTimeout: number | null = null;
  private isManualClose = false;
  private configRetryAttempts = 0;
  private maxConfigRetryAttempts = 5;

  // Event handlers
  private messageHandlers: MessageHandler[] = [];
  private metricsHandlers: MetricsHandler[] = [];
  private taskUpdateHandlers: TaskUpdateHandler[] = [];
  private queueUpdateHandlers: QueueUpdateHandler[] = [];
  private connectHandlers: (() => void)[] = [];
  private disconnectHandlers: (() => void)[] = [];
  private errorHandlers: ((error: Event) => void)[] = [];

  constructor(baseUrl: string = 'ws://localhost:8081') {
    this.baseUrl = baseUrl;
    this.url = `${baseUrl}/api/ws`;
  }

  connect(): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      return; // Already connected
    }

    this.isManualClose = false;
    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log('Queue WebSocket connected');
      this.reconnectAttempts = 0;
      this.reconnectDelay = 1000;
      this.connectHandlers.forEach(handler => handler());
    };

    this.ws.onmessage = (event) => {
      try {
        const message: WebSocketMessage = JSON.parse(event.data);
        this.handleMessage(message);
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    this.ws.onclose = (event) => {
      console.log('Queue WebSocket disconnected:', event.code, event.reason);
      this.disconnectHandlers.forEach(handler => handler());

      if (!this.isManualClose && this.reconnectAttempts < this.maxReconnectAttempts) {
        this.scheduleReconnect();
      }
    };

    this.ws.onerror = (error) => {
      console.error('Queue WebSocket error:', error);
      this.errorHandlers.forEach(handler => handler(error));
    };
  }

  disconnect(): void {
    this.isManualClose = true;

    if (this.reconnectTimeout) {
      clearTimeout(this.reconnectTimeout);
      this.reconnectTimeout = null;
    }

    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  private scheduleReconnect(): void {
    this.reconnectAttempts++;

    // Try to refresh configuration every few attempts
    if (this.reconnectAttempts % 3 === 0 && this.configRetryAttempts < this.maxConfigRetryAttempts) {
      this.configRetryAttempts++;
      console.log(`Attempting to refresh configuration (attempt ${this.configRetryAttempts})`);
      this.refreshConfiguration().then(() => {
        this.connect();
      }).catch(() => {
        // If config refresh fails, continue with normal reconnection
        this.scheduleNormalReconnect();
      });
    } else {
      this.scheduleNormalReconnect();
    }
  }

  private scheduleNormalReconnect(): void {
    const delay = Math.min(
      this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1),
      this.maxReconnectDelay
    );

    console.log(`Reconnecting to queue WebSocket in ${delay}ms (attempt ${this.reconnectAttempts})`);

    this.reconnectTimeout = window.setTimeout(() => {
      this.connect();
    }, delay);
  }

  private async refreshConfiguration(): Promise<void> {
    try {
      // Use Wails runtime to get updated configuration
      const { GetRuntimeConfig } = await import('../../wailsjs/go/app/App');
      const config = await GetRuntimeConfig();

      if (config.queue_websocket_url && config.queue_websocket_url !== this.url) {
        console.log(`Updating WebSocket URL from ${this.url} to ${config.queue_websocket_url}`);
        this.url = config.queue_websocket_url;

        // Extract base URL for future use
        const wsUrl = new URL(config.queue_websocket_url);
        this.baseUrl = `${wsUrl.protocol}//${wsUrl.host}`;

        // Reset reconnection attempts since we have new configuration
        this.reconnectAttempts = 0;
        this.configRetryAttempts = 0;
      }
    } catch (error) {
      console.error('Failed to refresh WebSocket configuration:', error);
      throw error;
    }
  }

  // Public method to update configuration
  updateConfiguration(websocketUrl: string): void {
    if (websocketUrl !== this.url) {
      console.log(`Updating WebSocket configuration from ${this.url} to ${websocketUrl}`);
      this.url = websocketUrl;

      const wsUrl = new URL(websocketUrl);
      this.baseUrl = `${wsUrl.protocol}//${wsUrl.host}`;

      // Reset retry counters
      this.reconnectAttempts = 0;
      this.configRetryAttempts = 0;

      // Reconnect with new configuration
      if (this.ws && !this.isManualClose) {
        this.disconnect();
        setTimeout(() => this.connect(), 1000);
      }
    }
  }

  private handleMessage(message: WebSocketMessage): void {
    // Call generic message handlers
    this.messageHandlers.forEach(handler => handler(message));

    // Handle specific message types
    switch (message.type) {
      case 'metrics_update':
        this.metricsHandlers.forEach(handler =>
          handler(message.data as Record<string, QueueMetrics>)
        );
        break;

      case 'task_update':
        this.taskUpdateHandlers.forEach(handler =>
          handler(message.data as TaskUpdateMessage)
        );
        break;

      case 'queue_update':
        this.queueUpdateHandlers.forEach(handler =>
          handler(message.data as QueueUpdateMessage)
        );
        break;

      case 'welcome':
        console.log('Queue WebSocket welcome:', message.data);
        break;

      default:
        console.log('Unknown queue WebSocket message type:', message.type);
    }
  }

  // Event subscription methods
  onMessage(handler: MessageHandler): void {
    this.messageHandlers.push(handler);
  }

  onMetricsUpdate(handler: MetricsHandler): void {
    this.metricsHandlers.push(handler);
  }

  onTaskUpdate(handler: TaskUpdateHandler): void {
    this.taskUpdateHandlers.push(handler);
  }

  onQueueUpdate(handler: QueueUpdateHandler): void {
    this.queueUpdateHandlers.push(handler);
  }

  onConnect(handler: () => void): void {
    this.connectHandlers.push(handler);
  }

  onDisconnect(handler: () => void): void {
    this.disconnectHandlers.push(handler);
  }

  onError(handler: (error: Event) => void): void {
    this.errorHandlers.push(handler);
  }

  // Unsubscribe methods
  offMessage(handler: MessageHandler): void {
    const index = this.messageHandlers.indexOf(handler);
    if (index > -1) {
      this.messageHandlers.splice(index, 1);
    }
  }

  offMetricsUpdate(handler: MetricsHandler): void {
    const index = this.metricsHandlers.indexOf(handler);
    if (index > -1) {
      this.metricsHandlers.splice(index, 1);
    }
  }

  offTaskUpdate(handler: TaskUpdateHandler): void {
    const index = this.taskUpdateHandlers.indexOf(handler);
    if (index > -1) {
      this.taskUpdateHandlers.splice(index, 1);
    }
  }

  offQueueUpdate(handler: QueueUpdateHandler): void {
    const index = this.queueUpdateHandlers.indexOf(handler);
    if (index > -1) {
      this.queueUpdateHandlers.splice(index, 1);
    }
  }

  offConnect(handler: () => void): void {
    const index = this.connectHandlers.indexOf(handler);
    if (index > -1) {
      this.connectHandlers.splice(index, 1);
    }
  }

  offDisconnect(handler: () => void): void {
    const index = this.disconnectHandlers.indexOf(handler);
    if (index > -1) {
      this.disconnectHandlers.splice(index, 1);
    }
  }

  offError(handler: (error: Event) => void): void {
    const index = this.errorHandlers.indexOf(handler);
    if (index > -1) {
      this.errorHandlers.splice(index, 1);
    }
  }

  // Status getters
  get isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  get isConnecting(): boolean {
    return this.ws?.readyState === WebSocket.CONNECTING;
  }

  get readyState(): number | undefined {
    return this.ws?.readyState;
  }
}

// Singleton instance
let queueWebSocket: QueueWebSocket | null = null;

export function getQueueWebSocket(): QueueWebSocket {
  if (!queueWebSocket) {
    queueWebSocket = new QueueWebSocket();
  }
  return queueWebSocket;
}