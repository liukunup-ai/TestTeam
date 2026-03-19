import { useState, useEffect } from 'react';
import { ChatWindow } from '../components/Chat/ChatWindow';
import { initWebSocket, getWebSocket } from '../api/websocket';
import type { ChatMessage } from '../components/Chat/types';

export function Dashboard() {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    // Initialize WebSocket connection
    const ws = initWebSocket({
      url: `ws://localhost:8080/ws`,
      reconnect: true,
      reconnectInterval: 3000,
      maxReconnectAttempts: 5,
    });

    ws.connect()
      .then(() => {
        setIsConnected(true);
      })
      .catch((err) => {
        console.error('Failed to connect:', err);
        setIsConnected(false);
      });

    // Listen for messages
    const unsubscribe = ws.onMessage((msg) => {
      if (msg.type === 'response') {
        const newMessage: ChatMessage = {
          id: msg.id || Date.now().toString(),
          content: JSON.stringify(msg.payload || msg),
          sender: 'assistant',
          timestamp: Date.now(),
        };
        setMessages((prev) => [...prev, newMessage]);
      }
    });

    return () => {
      unsubscribe();
      ws.disconnect();
    };
  }, []);

  const handleSendMessage = (content: string) => {
    const ws = getWebSocket();
    if (!ws) return;

    // Add user message
    const userMessage: ChatMessage = {
      id: Date.now().toString(),
      content,
      sender: 'user',
      timestamp: Date.now(),
    };
    setMessages((prev) => [...prev, userMessage]);

    // Send to backend via WebSocket
    ws.notify('message', {}, { content });
  };

  return (
    <div className="h-full">
      <ChatWindow
        messages={messages}
        onSendMessage={handleSendMessage}
        isConnected={isConnected}
      />
    </div>
  );
}
