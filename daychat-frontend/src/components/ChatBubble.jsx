import Icon from './Icon.jsx'
import { formatTime } from '../utils/format.js'
import './ChatBubble.css'

// Renders a single message. Layout/appearance depend on senderType:
//   - user  -> right-aligned, blue bubble
//   - agent -> left-aligned, white bubble with agent label
//   - bot   -> left-aligned, soft-blue bubble with bot label
//
// `selfType` is the perspective viewing the thread ("user" for the customer
// widget, "agent" for the dashboard). Messages from `selfType` align right.
export default function ChatBubble({ message, selfType = 'user' }) {
  const { senderType, messageType, payload = {}, createdAt } = message
  const isSelf = senderType === selfType
  const side = isSelf ? 'right' : 'left'

  const roleLabel =
    senderType === 'bot' ? 'Assistant' : senderType === 'agent' ? 'Agent' : 'Customer'

  const showMeta = !isSelf // show who is speaking on incoming messages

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
            <span className="bubble-text">{payload.text}</span>
          )}
        </div>
        <span className={`bubble-time bubble-time-${side}`}>{formatTime(createdAt)}</span>
      </div>
    </div>
  )
}
