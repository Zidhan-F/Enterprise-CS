// Small formatting helpers.

// Format an ISO timestamp into a short local time (e.g. "14:05").
export function formatTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

// Relative "last activity" label for the conversation list.
export function formatRelative(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const diff = Date.now() - d.getTime()
  const sec = Math.round(diff / 1000)
  if (sec < 45) return 'just now'
  const min = Math.round(sec / 60)
  if (min < 60) return `${min}m ago`
  const hr = Math.round(min / 60)
  if (hr < 24) return `${hr}h ago`
  const day = Math.round(hr / 24)
  if (day < 7) return `${day}d ago`
  return d.toLocaleDateString()
}

// Human-readable status label.
export function statusLabel(status) {
  switch (status) {
    case 'bot_active':
      return 'Bot handling'
    case 'queued':
      return 'Waiting for agent'
    case 'agent_active':
      return 'Agent active'
    case 'resolved':
      return 'Resolved'
    default:
      return status || 'Unknown'
  }
}
