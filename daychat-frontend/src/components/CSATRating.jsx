import { useState } from 'react'
import Icon from './Icon.jsx'
import { submitCSATAPI } from '../lib/api.js'
import './CSATRating.css'

export default function CSATRating({ conversationId }) {
  const [rating, setRating] = useState(0)
  const [hoverRating, setHoverRating] = useState(0)
  const [feedback, setFeedback] = useState('')
  const [submitted, setSubmitted] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (rating === 0 || submitting) return
    setSubmitting(true)
    try {
      await submitCSATAPI(conversationId, { rating, feedback })
      setSubmitted(true)
    } catch (err) {
      setSubmitted(true)
    } finally {
      setSubmitting(false)
    }
  }

  if (submitted) {
    return (
      <div className="csat-card csat-success-card">
        <div className="csat-star-icon-box">
          <Icon name="star" size={24} />
        </div>
        <h4>Terima Kasih atas Penilaian Anda!</h4>
        <p>Masukan Anda sangat berharga untuk peningkatan kualitas layanan CS Dayantra.</p>
      </div>
    )
  }

  return (
    <div className="csat-card">
      <div className="csat-header">
        <h4>Bagaimana Pengalaman Layanan CS Anda?</h4>
        <p>Beri penilaian untuk membantu kami meningkatkan kualitas pelayanan</p>
      </div>

      <form onSubmit={handleSubmit} className="csat-form">
        <div className="csat-stars-row">
          {[1, 2, 3, 4, 5].map((star) => {
            const active = star <= (hoverRating || rating)
            return (
              <button
                key={star}
                type="button"
                className={`csat-star-btn ${active ? 'active' : ''}`}
                onMouseEnter={() => setHoverRating(star)}
                onMouseLeave={() => setHoverRating(0)}
                onClick={() => setRating(star)}
                title={`${star} Bintang`}
              >
                <Icon name="star" size={26} />
              </button>
            )
          })}
        </div>

        {rating > 0 && (
          <div className="csat-expand-box">
            <input
              className="csat-input"
              value={feedback}
              onChange={(e) => setFeedback(e.target.value)}
              placeholder="Tulis ulasan atau masukan Anda (opsional)..."
            />
            <button
              type="submit"
              className="btn btn-primary csat-submit-btn"
              disabled={submitting}
            >
              {submitting ? 'Kirim Penilaian…' : 'Kirim Penilaian CSAT'}
            </button>
          </div>
        )}
      </form>
    </div>
  )
}
