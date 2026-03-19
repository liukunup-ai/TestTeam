import { create } from 'zustand';
import type { ConnectionStatus, WebSocketMessage } from './types';

interface WebSocketState {
  // Connection state
  status: ConnectionStatus;
  isConnected: boolean;
  reconnectAttempts: number;
  lastMessage: WebSocketMessage | null;
  lastMessageTime: number | null;
  
  // Actions
  setStatus: (status: ConnectionStatus) => void;
  setReconnectAttempts: (attempts: number) => void;
  incrementReconnectAttempts: () => void;
  resetReconnectAttempts: () => void;
  setLastMessage: (message: WebSocketMessage) => void;
}

export const useWebSocketStore = create<WebSocketState>((set) => ({
  // Initial state
  status: 'disconnected',
  isConnected: false,
  reconnectAttempts: 0,
  lastMessage: null,
  lastMessageTime: null,
  
  // Actions
  setStatus: (status) => set({ 
    status, 
    isConnected: status === 'connected' 
  }),
  
  setReconnectAttempts: (attempts) => set({ reconnectAttempts: attempts }),
  
  incrementReconnectAttempts: () => set((state) => ({ 
    reconnectAttempts: state.reconnectAttempts + 1 
  })),
  
  resetReconnectAttempts: () => set({ reconnectAttempts: 0 }),
  
  setLastMessage: (message) => set({ 
    lastMessage: message, 
    lastMessageTime: Date.now() 
  }),
}));
