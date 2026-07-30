import { useRef, useState, useEffect } from 'react'
import Icon from './Icon.jsx'
import { uploadImage, getSnippetsAPI, polishMessageAPI } from '../lib/api.js'
import './Composer.css'

const DEFAULT_SNIPPETS = [
  { id: '1', shortcut: '/salam', title: 'Salam Pembuka CS', content: 'Halo! Terima kasih telah menghubungi Dayantra Customer Support. Ada yang bisa saya bantu?' },
  { id: '2', shortcut: '/jam', title: 'Jam Operasional', content: 'Jam operasional kami adalah Senin - Jumat pukul 09:00 - 17:00 WIB.' },
  { id: '3', shortcut: '/harga', title: 'Informasi Paket & Biaya', content: 'Paket Dayantra OS:\n- Mingguan: Rp 150.000\n- Bulanan: Rp 450.000\n- Tahunan: Rp 4.500.000 (Hemat 2 bulan)' },
  { id: '4', shortcut: '/lokasi', title: 'Alamat Kantor', content: 'Kantor pusat kami berlokasi di Jl. Sudirman No. 1, Jakarta Pusat.' },
  { id: '5', shortcut: '/refund', title: 'Kebijakan Refund', content: 'Pengajuan garansi pengembalian dana berlaku 14 hari sejak pembelian dengan bukti transaksi sah.' },
]

export default function Composer({
  onSend,
  disabled = false,
  placeholder = 'Tulis pesan...',
  showInternalToggle = false,
}) {
  const [text, setText] = useState('')
  const [isInternal, setIsInternal] = useState(false)
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const [snippets, setSnippets] = useState(DEFAULT_SNIPPETS)
  const [showSnippets, setShowSnippets] = useState(false)
  const [polishing, setPolishing] = useState(false)
  const fileRef = useRef(null)

  const handleAIPolish = async () => {
    if (!text.trim() || polishing) return
    setPolishing(true)
    try {
      const res = await polishMessageAPI(text)
      if (res && res.polished) {
        setText(res.polished)
      }
    } catch (err) {
      console.error(err)
    } finally {
      setPolishing(false)
    }
  }

  useEffect(() => {
    getSnippetsAPI()
      .then((data) => {
        if (Array.isArray(data) && data.length > 0) setSnippets(data)
      })
      .catch(() => {})
  }, [])

  const busy = disabled || sending

  const filteredSnippets = snippets.filter((s) =>
    s.shortcut.toLowerCase().includes(text.toLowerCase()) ||
    s.title.toLowerCase().includes(text.toLowerCase())
  )

  const handleTextChange = (e) => {
    const val = e.target.value
    setText(val)
    setShowSnippets(val.startsWith('/') || val.includes('/'))
  }

  const selectSnippet = (snippet) => {
    setText(snippet.content)
    setShowSnippets(false)
  }

  const submitText = () => {
    const trimmed = text.trim()
    if (!trimmed || busy) return
    onSend({ messageType: 'text', text: trimmed, isInternal: showInternalToggle && isInternal })
    setText('')
    setShowSnippets(false)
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
    e.target.value = ''
    if (!file) return

    setError('')
    setSending(true)
    try {
      const { url } = await uploadImage(file)
      onSend({ messageType: 'image', url, isInternal: showInternalToggle && isInternal })
    } catch (err) {
      setError(err.message || 'Gagal mengunggah gambar')
    } finally {
      setSending(false)
    }
  }

  return (
    <div className={`composer ${isInternal ? 'composer-internal-mode' : ''}`}>
      {showInternalToggle && (
        <div className="composer-mode-bar">
          <button
            type="button"
            className={`composer-mode-btn ${!isInternal ? 'active' : ''}`}
            onClick={() => setIsInternal(false)}
          >
            Pesan Publik
          </button>
          <button
            type="button"
            className={`composer-mode-btn composer-mode-btn-internal ${isInternal ? 'active' : ''}`}
            onClick={() => setIsInternal(true)}
          >
            <Icon name="lock" size={13} />
            <span>Catatan Internal</span>
          </button>
        </div>
      )}

      {showSnippets && filteredSnippets.length > 0 && (
        <div className="composer-snippets-menu">
          <div className="composer-snippets-header">Template Balasan Cepat (Shortcodes)</div>
          {filteredSnippets.map((s) => (
            <button
              key={s.id || s.shortcut}
              type="button"
              className="composer-snippet-item"
              onClick={() => selectSnippet(s)}
            >
              <span className="composer-snippet-shortcut">{s.shortcut}</span>
              <span className="composer-snippet-title">{s.title}</span>
            </button>
          ))}
        </div>
      )}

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
          title="Lampirkan Gambar"
          aria-label="Lampirkan Gambar"
        >
          <Icon name="image" size={20} />
        </button>

        <button
          type="button"
          className="icon-btn composer-snippet-btn"
          onClick={() => setShowSnippets((prev) => !prev)}
          disabled={busy}
          title="Template Balasan Cepat (/)"
          aria-label="Template Balasan Cepat"
        >
          <Icon name="chat" size={18} />
        </button>

        <input
          className="composer-input"
          value={text}
          onChange={handleTextChange}
          onKeyDown={handleKeyDown}
          placeholder={
            isInternal
              ? 'Tulis catatan internal (hanya terlihat oleh Agen CS)...'
              : sending
              ? 'Mengunggah gambar...'
              : 'Tulis pesan (ketik / untuk balasan cepat)...'
          }
          disabled={busy}
        />

        <button
          type="button"
          className="btn btn-ghost"
          style={{ background: '#eff6ff', color: '#2563eb', border: '1px solid #bfdbfe', fontSize: '11.5px', padding: '6px 10px' }}
          onClick={handleAIPolish}
          disabled={busy || !text.trim() || polishing}
          title="Bantuan AI Polishing Balasan Profesional"
        >
          <Icon name="star" size={13} />
          <span>{polishing ? 'Memoles…' : 'Bantuan AI'}</span>
        </button>

        <button
          type="button"
          className={`btn ${isInternal ? 'btn-warning' : 'btn-primary'} composer-send`}
          onClick={submitText}
          disabled={busy || !text.trim()}
          title="Kirim"
          aria-label="Kirim pesan"
        >
          <Icon name="send" size={18} />
        </button>
      </div>
    </div>
  )
}
