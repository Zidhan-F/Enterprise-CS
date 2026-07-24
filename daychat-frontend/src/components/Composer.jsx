import { useRef, useState } from 'react'
import Icon from './Icon.jsx'
import { uploadImage } from '../lib/api.js'
import './Composer.css'

// Message composer: text input + attach-image + send.
// onSend receives a message-frame payload: { messageType: 'text', text } or
// { messageType: 'image', url }. The parent wraps it into a WS "message" frame.
export default function Composer({ onSend, disabled = false, placeholder = 'Type a message…' }) {
  const [text, setText] = useState('')
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const fileRef = useRef(null)

  const busy = disabled || sending

  const submitText = () => {
    const trimmed = text.trim()
    if (!trimmed || busy) return
    onSend({ messageType: 'text', text: trimmed })
    setText('')
  }

  const handleKeyDown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      submitText()
    }
  }

  const handleAttach = () => {
    if (busy) return
    fileRef.current?.click()
  }

  const handleFile = async (e) => {
    const file = e.target.files?.[0]
    e.target.value = '' // allow re-selecting the same file
    if (!file) return

    setError('')
    setSending(true)
    try {
      const { url } = await uploadImage(file)
      onSend({ messageType: 'image', url })
    } catch (err) {
      setError(err.message || 'Failed to upload image')
    } finally {
      setSending(false)
    }
  }

  return (
    <div className="composer">
      {error && <div className="composer-error">{error}</div>}
      <div className="composer-row">
        <input
          ref={fileRef}
          type="file"
          accept="image/*"
          onChange={handleFile}
          hidden
        />
        <button
          type="button"
          className="icon-btn"
          onClick={handleAttach}
          disabled={busy}
          title="Attach image"
          aria-label="Attach image"
        >
          <Icon name="image" size={20} />
        </button>

        <input
          className="composer-input"
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={sending ? 'Uploading image…' : placeholder}
          disabled={busy}
        />

        <button
          type="button"
          className="btn btn-primary composer-send"
          onClick={submitText}
          disabled={busy || !text.trim()}
          title="Send"
          aria-label="Send message"
        >
          <Icon name="send" size={18} />
        </button>
      </div>
    </div>
  )
}
