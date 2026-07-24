import Icon from './Icon.jsx'
import { statusLabel } from '../utils/format.js'
import './StatusBadge.css'

// Maps a conversation status to a dot color.
const colorFor = {
  bot_active: 'var(--blue)',
  queued: 'var(--amber)',
  agent_active: 'var(--green)',
  resolved: 'var(--slate)',
}

export default function StatusBadge({ status, size = 'md' }) {
  const color = colorFor[status] || 'var(--muted)'
  return (
    <span className={`status-badge status-badge-${size}`}>
      <span className="status-badge-dot" style={{ color }}>
        <Icon name="dot" size={size === 'sm' ? 8 : 10} />
      </span>
      {statusLabel(status)}
    </span>
  )
}
