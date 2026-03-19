// Chat Component Types

export interface ChatMessage {
  id: string;
  content: string;
  sender: 'user' | 'assistant';
  timestamp: number;
  isLoading?: boolean;
}

export interface ChatWindowProps {
  messages: ChatMessage[];
  onSendMessage: (content: string) => void;
  isConnected?: boolean;
}

export interface MessageBubbleProps {
  message: ChatMessage;
}

export interface InputAreaProps {
  onSend: (content: string) => void;
  disabled?: boolean;
  placeholder?: string;
}
