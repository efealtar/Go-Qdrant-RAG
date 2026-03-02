import type { Source } from '../hooks/useChat'

const CATEGORY_COLORS: Record<string, string> = {
  'AI/ML': '#6366f1',
  'Cloud Computing': '#22d3ee',
  'Cybersecurity': '#f59e0b',
  'DevOps & Platform Engineering': '#10b981',
  'Skills & Certifications': '#a855f7',
  'Salaries & Compensation': '#f97316',
  'Job Market': '#06b6d4',
  'Programming Languages': '#84cc16',
  'Web Development': '#ec4899',
  'Data Engineering': '#8b5cf6',
  'Open Source': '#14b8a6',
  'Emerging Tech': '#f43f5e',
  'Low-Code/No-Code': '#fb923c',
  'Career Advice': '#facc15',
  'Industry Verticals': '#60a5fa',
  'AI Policy & Ethics': '#e879f9',
  'Edge Computing & IoT': '#34d399',
  'Work Culture': '#a3e635',
}

function getCategoryColor(category: string): string {
  for (const [key, color] of Object.entries(CATEGORY_COLORS)) {
    if (category.includes(key.split(' ')[0])) return color
  }
  return '#a855f7'
}

interface Props {
  sources: Source[]
}

export default function SourceCard({ sources }: Props) {
  if (sources.length === 0) return null

  return (
    <div className="sources">
      <div className="sources-label">Sources used</div>
      <div className="sources-list">
        {sources.map((s, i) => (
          <a
            key={i}
            href={s.source_url}
            target="_blank"
            rel="noopener noreferrer"
            className="source-card"
            title={s.title}
          >
            <span
              className="source-dot"
              style={{ background: getCategoryColor(s.category) }}
            />
            <span>
              <span style={{ display: 'block', fontSize: '12px' }}>{s.title}</span>
              <span className="source-category">{s.category} · {s.year}</span>
            </span>
          </a>
        ))}
      </div>
    </div>
  )
}
