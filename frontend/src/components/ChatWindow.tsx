import { useRef, useEffect, KeyboardEvent, useState, useCallback } from 'react'
import MessageBubble from './MessageBubble'
import type { Message } from '../hooks/useChat'

const QUICK_STARTS = [
  '🤖 AI skills demand',
  '💰 Developer salaries',
  '☁️ Cloud trends',
  '🔐 Cybersecurity jobs',
]

interface Props {
  messages: Message[]
  isLoading: boolean
  error: string | null
  onSend: (message: string) => void
}

export default function ChatWindow({ messages, isLoading, error, onSend }: Props) {
  const [input, setInput] = useState('')
  const bottomRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  // Auto-scroll to bottom
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  // Auto-resize textarea
  useEffect(() => {
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto'
      textareaRef.current.style.height = `${Math.min(textareaRef.current.scrollHeight, 160)}px`
    }
  }, [input])

  const handleSend = useCallback(() => {
    if (!input.trim() || isLoading) return
    onSend(input.trim())
    setInput('')
    if (textareaRef.current) textareaRef.current.style.height = 'auto'
  }, [input, isLoading, onSend])

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className="chat-area">
      {messages.length === 0 ? (
        <div className="empty-state">
          <div className="empty-icon">🧠</div>
          <h1 className="empty-title">IT Market Intelligence</h1>
          <p className="empty-subtitle">
            Ask me anything about tech trends, salaries, in-demand skills, cloud computing, AI/ML, or the IT job market — all grounded in real data.
          </p>
          <div className="empty-chips">
            {QUICK_STARTS.map((q) => (
              <button
                key={q}
                className="empty-chip"
                onClick={() => onSend(q.split(' ').slice(1).join(' ') + ' trends')}
              >
                {q}
              </button>
            ))}
          </div>
        </div>
      ) : (
        <div className="messages">
          {messages.map(msg => (
            <MessageBubble key={msg.id} message={msg} />
          ))}
          {isLoading && messages[messages.length - 1]?.role === 'user' && (
            <div className="message assistant">
              <div className="message-meta">
                <div className="avatar ai-avatar">✦</div>
                <span>TrendAI</span>
              </div>
              <div className="thinking-dots">
                <div className="dot" />
                <div className="dot" />
                <div className="dot" />
              </div>
            </div>
          )}
          {error && (
            <div className="error-message">
              ⚠️ {error}
            </div>
          )}
          <div ref={bottomRef} />
        </div>
      )}

      <div className="input-area">
        <div className="input-wrapper">
          <textarea
            ref={textareaRef}
            className="chat-input"
            placeholder="Ask about IT trends, salaries, skills in demand, or the job market..."
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            rows={1}
            disabled={isLoading}
          />
          <button
            className="send-btn"
            onClick={handleSend}
            disabled={isLoading || !input.trim()}
            aria-label="Send message"
          >
            {isLoading ? '⏳' : '➤'}
          </button>
        </div>
        <div className="input-hint">Press Enter to send · Shift+Enter for new line</div>
      </div>
    </div>
  )
}
