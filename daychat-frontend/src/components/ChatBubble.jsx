import Icon from './Icon.jsx'
import { formatTime } from '../utils/format.js'
import './ChatBubble.css'

function renderFormattedText(text) {
  if (!text) return ''
  const lines = text.split('\n')
  return lines.map((line, lIdx) => {
    // Strip replacement character U+FFFD () or raw emojis if any
    let lineContent = line.replace(/\uFFFD/g, '').replace(/^[📋🎫]\s*/, '').trim()
    let isHeader = false
    if (lineContent.includes('TIKET BANTUAN DIBUAT')) {
      isHeader = true
    }

    const parts = lineContent.split(/(\*\*.*?\*\*)/g)
    return (
      <span key={lIdx} className={`bubble-line ${isHeader ? 'bubble-ticket-header' : ''}`}>
        {isHeader && (
          <span className="bubble-ticket-icon">
            <Icon name="inbox" size={13} />
          </span>
        )}
        {parts.map((part, pIdx) => {
          if (part.startsWith('**') && part.endsWith('**') && part.length >= 4) {
            return <strong key={pIdx}>{part.slice(2, -2)}</strong>
          }
          return part
        })}
        {lIdx < lines.length - 1 && <br />}
      </span>
    )
  })
}

// Renders a single message. Layout/appearance depend on senderType:
//   - user  -> right-aligned, blue bubble
//   - agent -> left-aligned, white bubble with agent label
//   - bot   -> left-aligned, soft-blue bubble with bot label
//
// `selfType` is the perspective viewing the thread ("user" for the customer
// widget, "agent" for the dashboard). Messages from `selfType` align right.
export default function ChatBubble({ message, selfType = 'user' }) {
  const { senderType, messageType, isInternal, payload = {}, createdAt } = message
  const isSelf = senderType === selfType
  const side = isInternal ? 'center' : isSelf ? 'right' : 'left'

  const roleLabel =
    senderType === 'bot' ? 'Assistant' : senderType === 'agent' ? 'Agent' : 'Customer'

  const showMeta = !isSelf && !isInternal

  if (isInternal) {
    return (
      <div className="bubble-row bubble-center bubble-internal-row">
        <div className="bubble-col bubble-col-internal">
          <div className="bubble-internal-badge">
            <Icon name="lock" size={12} />
            <span>Catatan Internal (Hanya Agen)</span>
          </div>
          <div className="bubble bubble-internal">
            <span className="bubble-text">{renderFormattedText(payload.text)}</span>
          </div>
          <span className="bubble-time bubble-time-center">{formatTime(createdAt)}</span>
        </div>
      </div>
    )
  }

  return (
    <div className={`bubble-row bubble-${side}`}>
      {showMeta && (
        <div className={`bubble-avatar bubble-avatar-${senderType}`}>
          <Icon name={senderType === 'bot' ? 'bot' : senderType === 'agent' ? 'agent' : 'user'} size={16} />
        </div>
      )}
      <div className="bubble-col">
        {showMeta && <span className="bubble-role">{roleLabel}</span>}
        <div className={`bubble bubble-${senderType} ${isSelf ? 'bubble-self' : ''}`}>
          {messageType === 'image' && payload.url ? (
            <a href={payload.url} target="_blank" rel="noreferrer" className="bubble-image-link">
              <img src={payload.url} alt="attachment" className="bubble-image" />
            </a>
          ) : (
            <span className="bubble-text">{renderFormattedText(payload.text)}</span>
          )}
        </div>
        <span className={`bubble-time bubble-time-${side}`}>{formatTime(createdAt)}</span>
      </div>
    </div>
  )
}
