import type { Message } from '../hooks/useChat'
import SourceCard from './SourceCard'
import ReactMarkdown from 'react-markdown'

interface Props {
  message: Message
}

export default function MessageBubble({ message }: Props) {
  const isUser = message.role === 'user'

  return (
    <div className={`message ${isUser ? 'user' : 'assistant'}`}>
      <div className="message-meta">
        {!isUser && (
          <>
            <div className="avatar ai-avatar">✦</div>
            <span>TrendAI</span>
          </>
        )}
        {isUser && (
          <>
            <span>You</span>
            <div className="avatar user-avatar">👤</div>
          </>
        )}
      </div>

      <div className={`bubble ${isUser ? 'user-bubble' : 'ai-bubble'}`}>
        {isUser ? (
          <span>{message.content}</span>
        ) : (
          <>
            <ReactMarkdown>{message.content}</ReactMarkdown>
            {message.isStreaming && message.content && (
              <span className="streaming-cursor" />
            )}
          </>
        )}
      </div>

      {!isUser && message.sources && message.sources.length > 0 && (
        <SourceCard sources={message.sources} />
      )}
    </div>
  )
}
