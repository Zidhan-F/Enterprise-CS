import { useState } from 'react'
import Icon from './Icon.jsx'
import './TicketModal.css'

const CATEGORIES = [
  { id: 'Teknis', label: 'Kendala Teknis', icon: 'error', desc: 'Error, bug, atau gangguan sistem' },
  { id: 'Tagihan', label: 'Tagihan & Pembayaran', icon: 'price', desc: 'Masalah pembayaran, saldo, faktur' },
  { id: 'Umum', label: 'Informasi Umum', icon: 'inbox', desc: 'Pertanyaan fitur & informasi paket' },
  { id: 'Komplain', label: 'Komplain & Keluhan', icon: 'refund', desc: 'Layanan tidak memuaskan / pengaduan' },
]

export default function TicketModal({ isOpen, onSubmit, onClose, loading }) {
  const [category, setCategory] = useState('Teknis')
  const [subject, setSubject] = useState('')

  if (!isOpen) return null

  const handleSubmit = (e) => {
    e.preventDefault()
    onSubmit({ category, priority: 'medium', subject: subject.trim() })
  }

  return (
    <div className="ticket-backdrop" onClick={loading ? undefined : onClose}>
      <div className="ticket-card" onClick={(e) => e.stopPropagation()}>
        <div className="ticket-header">
          <div className="ticket-header-title">
            <div className="ticket-header-icon">
              <Icon name="headset" size={20} />
            </div>
            <div>
              <h3>Buat Tiket Bantuan CS</h3>
              <p>Pilih kategori masalah dan masukkan catatan singkat Anda</p>
            </div>
          </div>
          <button
            type="button"
            className="ticket-close-btn"
            onClick={onClose}
            disabled={loading}
          >
            <Icon name="close" size={16} />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="ticket-body">
          {/* Category Selector */}
          <div className="ticket-group">
            <label className="ticket-label">Pilih Kategori Masalah</label>
            <div className="ticket-grid">
              {CATEGORIES.map((cat) => (
                <button
                  key={cat.id}
                  type="button"
                  className={`ticket-cat-item ${category === cat.id ? 'active' : ''}`}
                  onClick={() => setCategory(cat.id)}
                >
                  <Icon name={cat.icon} size={18} />
                  <div className="ticket-cat-info">
                    <span className="ticket-cat-name">{cat.label}</span>
                    <span className="ticket-cat-desc">{cat.desc}</span>
                  </div>
                </button>
              ))}
            </div>
          </div>

          {/* Subject / Brief Description */}
          <div className="ticket-group">
            <label className="ticket-label" htmlFor="ticket-subject">
              Catatan / Judul Masalah <span className="ticket-opt">(opsional)</span>
            </label>
            <input
              id="ticket-subject"
              className="field ticket-input"
              value={subject}
              onChange={(e) => setSubject(e.target.value)}
              placeholder="Contoh: Transaksi pembayaran QRIS gagal terverifikasi..."
            />
          </div>

          <div className="ticket-footer">
            <button
              type="button"
              className="btn ticket-cancel-btn"
              onClick={onClose}
              disabled={loading}
            >
              Batal
            </button>
            <button
              type="submit"
              className="btn btn-primary ticket-submit-btn"
              disabled={loading}
            >
              {loading ? (
                <>
                  <span className="ticket-spinner" />
                  <span>Mengirim Tiket…</span>
                </>
              ) : (
                <>
                  <Icon name="send" size={15} />
                  <span>Kirim Tiket & Hubungkan Agen</span>
                </>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
