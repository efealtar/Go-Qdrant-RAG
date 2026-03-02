import TrendsSidebar from './components/TrendsSidebar'
import ChatWindow from './components/ChatWindow'
import { useChat } from './hooks/useChat'

export default function App() {
  const { messages, isLoading, error, sendMessage } = useChat()

  return (
    <div className="app">
      {/* Header */}
      <header className="header">
        <div className="header-logo">
          <div className="logo-icon">✦</div>
          <span className="logo-text">TrendAI</span>
          <span className="header-subtitle">IT Market Intelligence</span>
        </div>
        <div className="header-badge">
          <span className="header-badge-dot" />
          RAG · GPT-4o
        </div>
      </header>

      {/* Sidebar */}
      <TrendsSidebar onSelect={sendMessage} disabled={isLoading} />

      {/* Chat */}
      <ChatWindow
        messages={messages}
        isLoading={isLoading}
        error={error}
        onSend={sendMessage}
      />
    </div>
  )
}
