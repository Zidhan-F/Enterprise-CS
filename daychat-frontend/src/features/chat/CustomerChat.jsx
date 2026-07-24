import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../components/Icon.jsx'
import ChatBubble from '../../components/ChatBubble.jsx'
import Composer from '../../components/Composer.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import useWebSocket from '../../hooks/useWebSocket.js'
import { createConversation } from '../../lib/api.js'
import './CustomerChat.css'

const QUICK_OPTIONS = [
  { id: 'hours', label: '🕒 Jam Operasional', text: 'Jam operasional' },
  { id: 'location', label: '📍 Lokasi Kantor', text: 'Alamat lokasi kantor' },
  { id: 'price', label: '💰 Informasi Harga', text: 'Informasi harga layanan' },
  { id: 'refund', label: '🔄 Kebijakan Refund', text: 'Kebijakan refund' },
  { id: 'agent', label: '👨‍💼 Hubungkan ke Agent CS', text: 'Bicara dengan agen CS' },
]

// Customer support widget: pre-chat form -> conversation -> live chat.
export default function CustomerChat() {
  const [stage, setStage] = useState('form') // 'form' | 'chat'
  const [form, setForm] = useState({ name: '', email: '' })
  const [starting, setStarting] = useState(false)
  const [formError, setFormError] = useState('')

  const [conversation, setConversation] = useState(null) // { id, ... }
  const [status, setStatus] = useState('bot_active')
  const [messages, setMessages] = useState([])

  const listRef = useRef(null)

  const onMessage = useCallback((frame) => {
    const { type, payload } = frame
    switch (type) {
      case 'history':
        setMessages(Array.isArray(payload) ? payload : [])
        break
      case 'message':
      case 'bot_message':
        if (payload && payload.id) {
          setMessages((prev) =>
            prev.some((m) => m.id === payload.id) ? prev : [...prev, payload]
          )
        }
        break
      case 'handoff':
        if (payload && payload.status) setStatus(payload.status)
        break
      case 'conversation_update':
        if (payload && payload.status) setStatus(payload.status)
        break
      case 'agent_joined':
        setStatus('agent_active')
        break
      default:
        break
    }
  }, [])

  const { status: wsStatus, sendMessage } = useWebSocket({
    enabled: stage === 'chat' && Boolean(conversation?.id),
    role: 'customer',
    conversationId: conversation?.id,
    onMessage,
  })

  // Auto-scroll to newest message.
  useEffect(() => {
    const el = listRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [messages, stage])

  const startChat = async (e) => {
    e.preventDefault()
    if (!form.name.trim()) {
      setFormError('Silakan masukkan nama Anda untuk memulai.')
      return
    }
    setFormError('')
    setStarting(true)
    try {
      const res = await createConversation({ name: form.name.trim(), email: form.email.trim() })
      const conv = res.conversation || res
      setConversation(conv)
      setStatus(conv.status || 'bot_active')
      setStage('chat')
    } catch (err) {
      setFormError(err.message || 'Gagal memulai chat. Silakan coba lagi.')
    } finally {
      setStarting(false)
    }
  }

  const handleSend = (msgPayload) => {
    if (!conversation?.id) return
    sendMessage({
      type: 'message',
      conversationId: conversation.id,
      payload: msgPayload,
    })
  }

  const connected = wsStatus === 'open'
  const connLabel = useMemo(() => {
    if (wsStatus === 'open') return 'Terhubung'
    if (wsStatus === 'connecting') return 'Menghubungkan…'
    if (wsStatus === 'closed') return 'Terputus…'
    return ''
  }, [wsStatus])

  return (
    <div className="cust-stage">
      <div className="cust-widget">
        {/* Header */}
        <header className="cust-header">
          <div className="cust-header-brand">
            <span className="cust-logo">
              <Icon name="chat" size={20} />
            </span>
            <div>
              <div className="cust-title">Dayantara CS</div>
              <div className="cust-subtitle">
                {stage === 'chat' ? connLabel : 'Layanan Pelanggan SaaS Dayantara'}
              </div>
            </div>
          </div>
          {stage === 'chat' && <StatusBadge status={status} size="sm" />}
        </header>

        {stage === 'form' ? (
          <form className="cust-form" onSubmit={startChat}>
            <h3 className="cust-form-title">Selamat datang di Dayantara Support</h3>
            <p className="cust-form-lead">
              Mulai percakapan dengan asisten virtual Dayantara. Asisten bot kami siap membantu Anda dengan opsi bantuan cepat.
            </p>

            <label className="field-label" htmlFor="cust-name">
              Nama Anda
            </label>
            <input
              id="cust-name"
              className="field"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              placeholder="Contoh: Budi Santoso"
              autoComplete="name"
            />

            <label className="field-label cust-mt" htmlFor="cust-email">
              Email <span className="cust-optional">(opsional)</span>
            </label>
            <input
              id="cust-email"
              className="field"
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="budi@example.com"
              autoComplete="email"
            />

            {formError && <div className="cust-form-error">{formError}</div>}

            <button
              type="submit"
              className="btn btn-primary cust-start-btn"
              disabled={starting}
            >
              {starting ? 'Memulai…' : 'Mulai Chat'}
            </button>
          </form>
        ) : (
          <>
            <div className="cust-messages" ref={listRef}>
              {messages.length === 0 && (
                <div className="cust-empty">
                  <span className="cust-empty-dot" />
                  Kirim pesan atau pilih topik bantuan di bawah untuk memulai.
                </div>
              )}
              {messages.map((m) => (
                <ChatBubble key={m.id} message={m} selfType="user" />
              ))}
            </div>

            {status === 'bot_active' && connected && (
              <div className="quick-options-wrapper">
                <div className="quick-options-header">Pilihan Bantuan Cepat</div>
                <div className="quick-options-list">
                  {QUICK_OPTIONS.map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      className={`quick-option-chip ${opt.id === 'agent' ? 'quick-option-chip-agent' : ''}`}
                      onClick={() => handleSend({ messageType: 'text', text: opt.text })}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>
            )}

            <Composer
              onSend={handleSend}
              disabled={!connected}
              placeholder={connected ? 'Tulis pesan Anda…' : 'Menghubungkan…'}
            />
          </>
        )}
      </div>
    </div>
  )
}

