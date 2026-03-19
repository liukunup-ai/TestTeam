import type { MessageBubbleProps } from './types';

export function MessageBubble({ message }: MessageBubbleProps) {
  const isUser = message.sender === 'user';
  const time = new Date(message.timestamp).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
  });

  return (
    <div
      className={`flex w-full animate-fade-in ${isUser ? 'justify-end' : 'justify-start'}`}
      style={{ animationDuration: '0.3s' }}
    >
      <div
        className={`max-w-[75%] px-4 py-3 rounded-2xl shadow-sm ${
          isUser
            ? 'bg-gradient-to-br from-amber-500 to-orange-600 text-white rounded-br-md'
            : 'bg-white border border-stone-200 text-stone-800 rounded-bl-md'
        }`}
      >
        {message.isLoading ? (
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium">思考中</span>
            <div className="flex gap-1">
              <span
                className="w-1.5 h-1.5 bg-stone-400 rounded-full animate-bounce"
                style={{ animationDelay: '0ms' }}
              />
              <span
                className="w-1.5 h-1.5 bg-stone-400 rounded-full animate-bounce"
                style={{ animationDelay: '150ms' }}
              />
              <span
                className="w-1.5 h-1.5 bg-stone-400 rounded-full animate-bounce"
                style={{ animationDelay: '300ms' }}
              />
            </div>
          </div>
        ) : (
          <>
            <p className="text-sm leading-relaxed whitespace-pre-wrap">{message.content}</p>
            <span
              className={`text-xs mt-1.5 block ${isUser ? 'text-orange-100' : 'text-stone-400'}`}
            >
              {time}
            </span>
          </>
        )}
      </div>
    </div>
  );
}
