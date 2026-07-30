import { useEffect, useState } from 'react'
import Icon from './Icon.jsx'
import { getAnalyticsAPI } from '../lib/api.js'
import './AnalyticsModal.css'

export default function AnalyticsModal({ onClose }) {
  const [loading, setLoading] = useState(true)
  const [data, setData] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    getAnalyticsAPI()
      .then((res) => setData(res))
      .catch((err) => setError(err.message || 'Gagal memuat analitik'))
      .finally(() => setLoading(false))
  }, [])

  if (!data && loading) {
    return (
      <div className="analytics-backdrop" onClick={onClose}>
        <div className="analytics-modal" onClick={(e) => e.stopPropagation()}>
          <div className="analytics-loading">
            <div className="analytics-spinner" />
            <span>Memuat data analitik...</span>
          </div>
        </div>
      </div>
    )
  }

  const status = data?.statusBreakdown || {}

  return (
    <div className="analytics-backdrop" onClick={onClose}>
      <div className="analytics-modal" onClick={(e) => e.stopPropagation()}>
        <div className="analytics-header">
          <div className="analytics-header-title">
            <div className="analytics-header-icon">
              <Icon name="chart" size={20} />
            </div>
            <div>
              <h3>Dashboard Analitik</h3>
              <p className="analytics-header-sub">Dayantra Business OS • Live Analytics</p>
            </div>
          </div>
          <button type="button" className="analytics-close-btn" onClick={onClose} title="Tutup">
            <Icon name="close" size={18} />
          </button>
        </div>

        {error ? (
          <div className="analytics-error">{error}</div>
        ) : (
          <div className="analytics-body">
            {/* KPI Cards Grid */}
            <div className="analytics-kpi-grid">
              <div className="analytics-kpi-card">
                <div className="kpi-icon-badge kpi-blue">
                  <Icon name="chat" size={18} />
                </div>
                <div className="analytics-kpi-val">{data?.totalConversations || 0}</div>
                <div className="analytics-kpi-lbl">Total Sesi CS</div>
              </div>

              <div className="analytics-kpi-card kpi-card-green">
                <div className="kpi-icon-badge kpi-green">
                  <Icon name="check" size={16} />
                </div>
                <div className="analytics-kpi-val text-green">{status.resolved || 0}</div>
                <div className="analytics-kpi-lbl">Selesai (Resolved)</div>
              </div>

              <div className="analytics-kpi-card kpi-card-amber">
                <div className="kpi-icon-badge kpi-amber">
                  <Icon name="clock" size={16} />
                </div>
                <div className="analytics-kpi-val text-amber">{status.queued || 0}</div>
                <div className="analytics-kpi-lbl">Dalam Antrean</div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
