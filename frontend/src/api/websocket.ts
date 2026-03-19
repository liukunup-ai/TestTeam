import { useWebSocketStore } from './websocketStore';
import type { 
  WebSocketMessage, 
  WebSocketConfig, 
  RequestMessage, 
  HeartbeatMessage,
  ResponseMessage 
} from './types';

// Generate unique ID for messages
const generateId = (): string => {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
};

class WebSocketClient {
  private ws: WebSocket | null = null;
  private config: Required<WebSocketConfig>;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private messageHandlers: Set<(message: WebSocketMessage) => void> = new Set();
  private pendingRequests: Map<string, {
    resolve: (value: WebSocketMessage) => void;
    reject: (reason: Error) => void;
    timeout: ReturnType<typeof setTimeout>;
  }> = new Map();

  constructor(config: WebSocketConfig) {
    this.config = {
      url: config.url,
      reconnectInterval: config.reconnectInterval ?? 3000,
      maxReconnectAttempts: config.maxReconnectAttempts ?? 5,
      heartbeatInterval: config.heartbeatInterval ?? 30000,
      reconnect: config.reconnect ?? true,
    };
  }

  // Connect to WebSocket server
  connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      const store = useWebSocketStore.getState();
      
      if (this.ws?.readyState === WebSocket.OPEN) {
        resolve();
        return;
      }

      store.setStatus('connecting');

      try {
        this.ws = new WebSocket(this.config.url);

        this.ws.onopen = () => {
          console.log('[WebSocket] Connected');
          store.setStatus('connected');
          store.resetReconnectAttempts();
          this.startHeartbeat();
          resolve();
        };

        this.ws.onmessage = (event) => {
          this.handleMessage(event.data);
        };

        this.ws.onclose = (event) => {
          console.log('[WebSocket] Disconnected', event.code, event.reason);
          this.stopHeartbeat();
          store.setStatus('disconnected');
          
          if (this.config.reconnect && !event.wasClean) {
            this.scheduleReconnect();
          }
        };

        this.ws.onerror = (error) => {
          console.error('[WebSocket] Error', error);
          if (store.status === 'connecting') {
            reject(error);
          }
        };
      } catch (error) {
        store.setStatus('disconnected');
        reject(error);
      }
    });
  }

  // Disconnect from WebSocket server
  disconnect(): void {
    this.stopHeartbeat();
    this.cancelReconnect();
    
    if (this.ws) {
      this.ws.close(1000, 'Client disconnect');
      this.ws = null;
    }
    
    useWebSocketStore.getState().setStatus('disconnected');
    
    // Reject all pending requests
    this.pendingRequests.forEach(({ reject }) => {
      reject(new Error('WebSocket disconnected'));
    });
    this.pendingRequests.clear();
  }

  // Send a request and wait for response
  send<T = unknown>(method: string, params?: Record<string, unknown>, payload?: unknown): Promise<T> {
    return new Promise((resolve, reject) => {
      const store = useWebSocketStore.getState();
      
      if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
        reject(new Error('WebSocket not connected'));
        return;
      }

      const id = generateId();
      const message: RequestMessage = {
        type: 'request',
        id,
        method,
        params,
        payload,
      };

      // Set up timeout
      const timeout = setTimeout(() => {
        this.pendingRequests.delete(id);
        reject(new Error(`Request ${method} timeout`));
      }, 30000);

      // Store pending request
      this.pendingRequests.set(id, {
        resolve: (response) => resolve((response as ResponseMessage).payload as T),
        reject,
        timeout,
      });

      this.ws.send(JSON.stringify(message));

      // Update store
      store.setLastMessage(message);
    });
  }

  // Send a notification (no response expected)
  notify(method: string, params?: Record<string, unknown>, payload?: unknown): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      console.warn('[WebSocket] Cannot send notification - not connected');
      return;
    }

    const message: RequestMessage = {
      type: 'request',
      id: generateId(),
      method,
      params,
      payload,
    };

    this.ws.send(JSON.stringify(message));
    useWebSocketStore.getState().setLastMessage(message);
  }

  // Subscribe to messages
  onMessage(handler: (message: WebSocketMessage) => void): () => void {
    this.messageHandlers.add(handler);
    return () => {
      this.messageHandlers.delete(handler);
    };
  }

    // Handle incoming messages
  private handleMessage(data: string): void {
    try {
      const message: WebSocketMessage = JSON.parse(data);
      const store = useWebSocketStore.getState();
      
      store.setLastMessage(message);

      // Handle response to a pending request
      if (message.type === 'response') {
        const pending = this.pendingRequests.get(message.id);
        if (pending) {
          clearTimeout(pending.timeout);
          this.pendingRequests.delete(message.id);
          
          if (message.error) {
            pending.reject(new Error(message.error.message));
          } else {
            pending.resolve(message);
          }
        }
      }

      // Notify all handlers
      this.messageHandlers.forEach((handler) => {
        try {
          handler(message);
        } catch (error) {
          console.error('[WebSocket] Message handler error', error);
        }
      });
    } catch (error) {
      console.error('[WebSocket] Failed to parse message', error);
    }
  }

  // Start heartbeat
  private startHeartbeat(): void {
    this.stopHeartbeat();
    
    this.heartbeatTimer = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        const heartbeat: HeartbeatMessage = {
          type: 'heartbeat',
          id: generateId(),
          timestamp: Date.now(),
        };
        this.ws.send(JSON.stringify(heartbeat));
      }
    }, this.config.heartbeatInterval);
  }

  // Stop heartbeat
  private stopHeartbeat(): void {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  // Schedule reconnection
  private scheduleReconnect(): void {
    const store = useWebSocketStore.getState();
    const { maxReconnectAttempts } = this.config;

    if (store.reconnectAttempts >= maxReconnectAttempts) {
      console.error('[WebSocket] Max reconnection attempts reached');
      return;
    }

    store.setStatus('reconnecting');
    store.incrementReconnectAttempts();

    const delay = this.config.reconnectInterval * Math.pow(2, store.reconnectAttempts - 1);
    console.log(`[WebSocket] Reconnecting in ${delay}ms (attempt ${store.reconnectAttempts})`);

    this.reconnectTimer = setTimeout(() => {
      this.connect().catch((error) => {
        console.error('[WebSocket] Reconnection failed', error);
      });
    }, delay);
  }

  // Cancel reconnection
  private cancelReconnect(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }
}

// Singleton instance
let wsClient: WebSocketClient | null = null;

// Initialize WebSocket client
export const initWebSocket = (config: WebSocketConfig): WebSocketClient => {
  wsClient = new WebSocketClient(config);
  return wsClient;
};

// Get WebSocket client instance
export const getWebSocket = (): WebSocketClient | null => {
  return wsClient;
};

// Hook for using WebSocket in components
export const useWebSocket = (): WebSocketClient | null => {
  return wsClient;
};

export { WebSocketClient };
