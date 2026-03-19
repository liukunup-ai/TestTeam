// WebSocket Message Types

export type MessageType = 
  | 'request' 
  | 'response' 
  | 'notification' 
  | 'heartbeat';

export interface BaseMessage {
  type: MessageType;
  id: string;
}

export interface RequestMessage extends BaseMessage {
  type: 'request';
  method: string;
  params?: Record<string, unknown>;
  payload?: unknown;
}

export interface ResponseMessage extends BaseMessage {
  type: 'response';
  method: string;
  payload?: unknown;
  error?: {
    code: number;
    message: string;
    data?: unknown;
  };
}

export interface NotificationMessage extends BaseMessage {
  type: 'notification';
  method: string;
  payload?: unknown;
}

export interface HeartbeatMessage extends BaseMessage {
  type: 'heartbeat';
  timestamp: number;
}

export type WebSocketMessage = 
  | RequestMessage 
  | ResponseMessage 
  | NotificationMessage 
  | HeartbeatMessage;

// Connection state types
export type ConnectionStatus = 'disconnected' | 'connecting' | 'connected' | 'reconnecting';

// Event handlers
export interface WebSocketEvents {
  onMessage: (message: WebSocketMessage) => void;
  onConnected: () => void;
  onDisconnected: () => void;
  onError: (error: Event) => void;
}

// Configuration
export interface WebSocketConfig {
  url: string;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
  heartbeatInterval?: number;
  reconnect?: boolean;
}
