interface Props {
  onSelect: (question: string) => void
  disabled: boolean
}

const TOPICS = [
  { icon: '🤖', text: 'What are the hottest AI/ML engineering skills in 2025?' },
  { icon: '💰', text: 'What do AI engineers earn globally in 2025?' },
  { icon: '☁️', text: 'What are the key cloud computing trends right now?' },
  { icon: '🔐', text: 'How serious is the cybersecurity talent shortage?' },
  { icon: '🐹', text: 'Why is Go (Golang) growing so fast in 2025?' },
  { icon: '⚡', text: 'What is Platform Engineering and why does it matter?' },
  { icon: '📊', text: 'Which programming languages pay the most in 2025?' },
  { icon: '🚀', text: 'How do I break into AI engineering as a career?' },
  { icon: '🌐', text: 'What are the top web development trends for 2025?' },
  { icon: '🔮', text: 'Is quantum computing ready for enterprise use?' },
  { icon: '🛡️', text: 'What is Zero Trust and why are companies adopting it?' },
  { icon: '📈', text: 'What IT roles have the highest job market demand?' },
]

export default function TrendsSidebar({ onSelect, disabled }: Props) {
  return (
    <aside className="sidebar">
      <div className="sidebar-header">Trending Questions</div>
      <div className="sidebar-topics">
        {TOPICS.map((t, i) => (
          <button
            key={i}
            className="topic-btn"
            onClick={() => onSelect(t.text)}
            disabled={disabled}
          >
            <span className="topic-icon">{t.icon}</span>
            <span className="topic-text">{t.text}</span>
          </button>
        ))}
      </div>
      <div className="sidebar-footer">
        <div className="rag-badge">
          <div className="rag-badge-icon">✦</div>
          <span>Powered by RAG · GPT-4o · Qdrant</span>
        </div>
      </div>
    </aside>
  )
}
