import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../components/Icon.jsx'
import { LogoMark } from '../../components/Logo.jsx'
import ChatBubble from '../../components/ChatBubble.jsx'
import Composer from '../../components/Composer.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import useWebSocket from '../../hooks/useWebSocket.js'
import useAuthStore from '../../store/authStore.js'
import { createConversation, getMessages, getMyConversation, handoffTicket } from '../../lib/api.js'
import TicketModal from '../../components/TicketModal.jsx'
import CSATRating from '../../components/CSATRating.jsx'
import './CustomerChat.css'

const QUICK_OPTIONS = [
  { id: 'hours', icon: 'clock', label: 'Jam Operasional', text: 'Jam operasional' },
  { id: 'location', icon: 'location', label: 'Lokasi Kantor', text: 'Alamat lokasi kantor' },
  { id: 'price', icon: 'price', label: 'Informasi Harga', text: 'Informasi harga layanan' },
  { id: 'refund', icon: 'refund', label: 'Kebijakan Refund', text: 'Kebijakan refund' },
  { id: 'agent', icon: 'headset', label: 'Hubungkan ke Agent CS', text: 'Bicara dengan agen CS' },
]

// Customer support widget: pre-chat form -> conversation -> live chat.
export default function CustomerChat() {
  const user = useAuthStore((s) => s.user)
  const [stage, setStage] = useState('form') // 'form' | 'chat'
  const [form, setForm] = useState({ name: '', email: '' })
  const [starting, setStarting] = useState(false)
  const [formError, setFormError] = useState('')

  const [conversation, setConversation] = useState(null) // { id, ... }
  const [status, setStatus] = useState('bot_active')
  const [messages, setMessages] = useState([])
  const [showTicketModal, setShowTicketModal] = useState(false)
  const [submittingTicket, setSubmittingTicket] = useState(false)

  const listRef = useRef(null)

  // Automatically load existing conversation for logged in customer.
  useEffect(() => {
    let cancelled = false
    if (user) {
      if (user.name) {
        setForm((prev) => ({ ...prev, name: user.name }))
      }
      getMyConversation()
        .then((res) => {
          if (cancelled) return
          if (res && res.conversation) {
            setConversation(res.conversation)
            setStatus(res.conversation.status || 'bot_active')
            if (Array.isArray(res.messages)) {
              setMessages(res.messages)
            }
            setStage('chat')
          }
        })
        .catch(() => {
          /* keep form mode if fetching fails */
        })
    }
    return () => {
      cancelled = true
    }
  }, [user])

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

  const handleTicketSubmit = async ({ category, priority, subject }) => {
    if (!conversation?.id) return
    setSubmittingTicket(true)
    try {
      const updated = await handoffTicket(conversation.id, { category, priority, subject })
      setConversation(updated)
      setStatus(updated.status || 'queued')
      setShowTicketModal(false)

      const latestMsgs = await getMessages(conversation.id)
      if (Array.isArray(latestMsgs)) {
        setMessages(latestMsgs)
      }
    } catch (err) {
      alert(err.message || 'Gagal mengirim tiket bantuan.')
    } finally {
      setSubmittingTicket(false)
    }
  }

  const handleDownloadTranscript = () => {
    if (!messages.length) return
    const shortId = (conversation?.id || '').slice(0, 8).toUpperCase()
    let content = `====================================================\n`
    content += ` TRANSKRIP PERCAKAPAN DAYANTRA CUSTOMER SERVICE\n`
    content += ` No. Tiket  : #TKT-${shortId}\n`
    content += ` Tanggal    : ${new Date().toLocaleString('id-ID')}\n`
    content += `====================================================\n\n`

    messages.forEach((m) => {
      if (m.isInternal) return // Customer never receives internal notes
      const time = new Date(m.createdAt).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
      const sender = m.senderType === 'user' ? 'ANDA' : m.senderType === 'agent' ? 'AGEN CS' : 'BOT AI'
      const text = m.payload?.text || (m.payload?.url ? `[Gambar: ${m.payload.url}]` : '')
      content += `[${time}] ${sender}: ${text}\n`
    })

    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `Transkrip_Chat_TKT-${shortId}.txt`
    link.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className="cust-stage">
      <TicketModal
        isOpen={showTicketModal}
        onSubmit={handleTicketSubmit}
        onClose={() => setShowTicketModal(false)}
        loading={submittingTicket}
      />

      <div className="cust-widget">
        {/* Header */}
        <header className="cust-header">
          <div className="cust-header-brand">
            <span className="cust-logo">
              <LogoMark size={28} />
            </span>
            <div>
              <div className="cust-title">Dayantra CS</div>
              <div className="cust-subtitle">
                {stage === 'chat' ? connLabel : 'Layanan Pelanggan SaaS Dayantra'}
              </div>
            </div>
          </div>
          {stage === 'chat' && (
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <button
                type="button"
                className="cust-header-download-btn"
                onClick={handleDownloadTranscript}
                title="Unduh Transkrip Percakapan"
              >
                <Icon name="download" size={14} />
              </button>
              {status === 'bot_active' && (
                <button
                  type="button"
                  className="cust-header-agent-btn"
                  onClick={() => setShowTicketModal(true)}
                  title="Buat Tiket & Hubungkan Agen CS"
                >
                  <Icon name="headset" size={13} />
                  <span>Hubungkan Agent</span>
                </button>
              )}
              <StatusBadge status={status} size="sm" />
            </div>
          )}
        </header>

        {stage === 'form' ? (
          <form className="cust-form" onSubmit={startChat}>
            <h3 className="cust-form-title">Selamat datang di Dayantra Support</h3>
            <p className="cust-form-lead">
              Mulai percakapan dengan asisten virtual Dayantra. Asisten bot kami siap membantu Anda dengan opsi bantuan cepat.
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
              {(status === 'resolved' || conversation?.status === 'resolved') && (
                <>
                  <div className="cust-resolved-msg">
                    <Icon name="check" size={16} />
                    <span>Percakapan ini telah selesai.</span>
                  </div>
                  <CSATRating conversationId={conversation?.id} />
                </>
              )}
            </div>

            {(status === 'bot_active' || status === 'queued') && connected && (
              <div className="quick-options-wrapper">
                <div className="quick-options-header">Pilihan Bantuan Cepat</div>
                <div className="quick-options-list">
                  {QUICK_OPTIONS.map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      className={`quick-option-chip ${opt.id === 'agent' ? 'quick-option-chip-agent' : ''}`}
                      onClick={() => {
                        if (opt.id === 'agent') {
                          setShowTicketModal(true)
                        } else {
                          handleSend({ messageType: 'text', text: opt.text })
                        }
                      }}
                    >
                      <Icon name={opt.icon} size={15} />
                      <span>{opt.label}</span>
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

