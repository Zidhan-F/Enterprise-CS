import { useEffect, useState } from 'react'
import Icon from '../../components/Icon.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import {
  getAnalyticsAPI,
  listAgents,
  createAgentAPI,
  updateAgentAPI,
  deleteAgentAPI,
  listConversations,
  getSnippetsAPI,
  createSnippetAPI,
  updateSnippetAPI,
  deleteSnippetAPI,
  getAuditLogsAPI,
  getModelsAPI,
} from '../../lib/api.js'
import { formatRelative } from '../../utils/format.js'
import AgentDashboard from './AgentDashboard.jsx'
import './AdminDashboard.css'

export default function AdminDashboard() {
  const [activeTab, setActiveTab] = useState('overview') // 'overview' | 'agents' | 'tickets' | 'snippets' | 'ai'
  const [analytics, setAnalytics] = useState(null)
  const [agents, setAgents] = useState([])
  const [conversations, setConversations] = useState([])
  const [snippets, setSnippets] = useState([])
  const [modelsData, setModelsData] = useState(null)
  const [loading, setLoading] = useState(true)

  // Snippet Form & Editing State
  const [snipForm, setSnipForm] = useState({ shortcut: '', title: '', content: '' })
  const [submittingSnip, setSubmittingSnip] = useState(false)
  const [editingSnipId, setEditingSnipId] = useState(null)
  const [editSnipData, setEditSnipData] = useState({ shortcut: '', title: '', content: '' })

  // Agent Form State
  const [agentForm, setAgentForm] = useState({
    name: '',
    username: '',
    password: '',
    department: 'Customer Support',
  })
  const [submittingAgent, setSubmittingAgent] = useState(false)
  const [editingAgentId, setEditingAgentId] = useState(null)
  const [editName, setEditName] = useState('')
  const [editDept, setEditDept] = useState('')

  const loadData = async () => {
    setLoading(true)
    try {
      const [ana, ags, convs, snips, logs, mdls] = await Promise.all([
        getAnalyticsAPI().catch(() => null),
        listAgents().catch(() => []),
        listConversations().catch(() => []),
        getSnippetsAPI().catch(() => []),
        getAuditLogsAPI().catch(() => []),
        getModelsAPI().catch(() => null),
      ])
      setAnalytics(ana)
      setAgents(Array.isArray(ags) ? ags : [])
      setConversations(Array.isArray(convs) ? convs : [])
      setSnippets(Array.isArray(snips) ? snips : [])
      setAuditLogs(Array.isArray(logs) ? logs : [])
      setModelsData(mdls)
    } catch (err) {
      console.error(err)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadData()
  }, [])

  const handleCreateAgent = async (e) => {
    e.preventDefault()
    if (!agentForm.name.trim() || !agentForm.username.trim() || !agentForm.password.trim() || submittingAgent) return
    setSubmittingAgent(true)
    try {
      await createAgentAPI(agentForm)
      setAgentForm({ name: '', username: '', password: '', department: 'Customer Support' })
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal menambahkan agen')
    } finally {
      setSubmittingAgent(false)
    }
  }

  const handleSaveEditAgent = async (id) => {
    try {
      await updateAgentAPI(id, { name: editName, department: editDept })
      setEditingAgentId(null)
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal memperbarui agen')
    }
  }

  const handleDeleteAgent = async (id) => {
    if (!window.confirm('Apakah Anda yakin ingin menghapus agen ini?')) return
    try {
      await deleteAgentAPI(id)
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal menghapus agen')
    }
  }

  const handleCreateSnippet = async (e) => {
    e.preventDefault()
    if (!snipForm.shortcut.trim() || !snipForm.title.trim() || submittingSnip) return
    setSubmittingSnip(true)
    try {
      await createSnippetAPI(snipForm)
      setSnipForm({ shortcut: '', title: '', content: '' })
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal menambahkan snippet balasan cepat')
    } finally {
      setSubmittingSnip(false)
    }
  }

  const handleSaveEditSnippet = async (id) => {
    try {
      await updateSnippetAPI(id, editSnipData)
      setEditingSnipId(null)
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal memperbarui snippet')
    }
  }

  const handleDeleteSnippet = async (id) => {
    if (!window.confirm('Apakah Anda yakin ingin menghapus template balasan cepat ini?')) return
    try {
      await deleteSnippetAPI(id)
      loadData()
    } catch (err) {
      alert(err.message || 'Gagal menghapus snippet')
    }
  }

  return (
    <div className="admin-shell">
      {/* Top Admin Sub-Header */}
      <div className="admin-subhead">
        <div className="admin-title-box">
          <div>
            <h2>Super Admin Control Center</h2>
            <p>Pusat kontrol & manajemen sistem</p>
          </div>
        </div>

        {/* Tab Navigation */}
        <div className="admin-nav-tabs">
          <button
            type="button"
            className={`admin-nav-btn ${activeTab === 'overview' ? 'active' : ''}`}
            onClick={() => setActiveTab('overview')}
          >
            <Icon name="chart" size={15} />
            <span>Overview & KPI</span>
          </button>

          <button
            type="button"
            className={`admin-nav-btn ${activeTab === 'agents' ? 'active' : ''}`}
            onClick={() => setActiveTab('agents')}
          >
            <Icon name="agent" size={15} />
            <span>Manajemen Agen ({agents.length})</span>
          </button>

          <button
            type="button"
            className={`admin-nav-btn ${activeTab === 'tickets' ? 'active' : ''}`}
            onClick={() => setActiveTab('tickets')}
          >
            <Icon name="inbox" size={15} />
            <span>Pengawasan Tiket</span>
          </button>

          <button
            type="button"
            className={`admin-nav-btn ${activeTab === 'snippets' ? 'active' : ''}`}
            onClick={() => setActiveTab('snippets')}
          >
            <Icon name="chat" size={15} />
            <span>Balasan Cepat</span>
          </button>

          <button
            type="button"
            className={`admin-nav-btn ${activeTab === 'audit' ? 'active' : ''}`}
            onClick={() => setActiveTab('audit')}
          >
            <Icon name="clock" size={15} />
            <span>Log Aktivitas ({auditLogs.length})</span>
          </button>
        </div>
      </div>

      {/* Main Content Area */}
      <div className="admin-content">
        {loading && <div className="admin-loading">Memuat data Super Admin…</div>}

        {!loading && activeTab === 'overview' && (
          <div className="admin-overview-grid">
            {/* KPI Cards */}
            <div className="kpi-card">
              <div className="kpi-icon kpi-blue">
                <Icon name="inbox" size={22} />
              </div>
              <div className="kpi-info">
                <div className="kpi-val">{analytics?.totalConversations || 0}</div>
                <div className="kpi-lbl">Total Tiket Masuk</div>
              </div>
            </div>

            <div className="kpi-card">
              <div className="kpi-icon kpi-amber">
                <Icon name="clock" size={22} />
              </div>
              <div className="kpi-info">
                <div className="kpi-val">{analytics?.statusBreakdown?.queued || 0}</div>
                <div className="kpi-lbl">Tiket Antrean Queued</div>
              </div>
            </div>

            <div className="kpi-card">
              <div className="kpi-icon kpi-green">
                <Icon name="check" size={22} />
              </div>
              <div className="kpi-info">
                <div className="kpi-val">{analytics?.statusBreakdown?.resolved || 0}</div>
                <div className="kpi-lbl">Tiket Selesai (Done)</div>
              </div>
            </div>

            <div className="kpi-card">
              <div className="kpi-icon kpi-purple">
                <Icon name="star" size={22} />
              </div>
              <div className="kpi-info">
                <div className="kpi-val">
                  {analytics?.csat?.averageRating ? analytics.csat.averageRating.toFixed(1) : '0.0'} / 5.0
                </div>
                <div className="kpi-lbl">Rata-rata Rating CSAT</div>
              </div>
            </div>

            {/* CSAT Rating Breakdown */}
            <div className="admin-panel full-width">
              <h3 style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                <Icon name="star" size={18} />
                <span>Detail Penilaian Kepuasan Pelanggan (CSAT)</span>
              </h3>
              <div className="csat-breakdown-row">
                {[5, 4, 3, 2, 1].map((rating) => {
                  const count = analytics?.csat?.ratingBreakdown?.[rating] || 0
                  const total = analytics?.csat?.totalRatings || 1
                  const pct = Math.round((count / total) * 100)
                  return (
                    <div key={rating} className="csat-bar-item">
                      <span className="csat-star-label" style={{ display: 'inline-flex', alignItems: 'center', gap: '4px' }}>
                        {rating} <Icon name="star" size={12} />
                      </span>
                      <div className="csat-bar-track">
                        <div className="csat-bar-fill" style={{ width: `${pct}%` }} />
                      </div>
                      <span className="csat-bar-count">{count}</span>
                    </div>
                  )
                })}
              </div>
            </div>
          </div>
        )}

        {!loading && activeTab === 'agents' && (
          <div className="admin-agents-view">
            {/* Form Tambah Agen Baru */}
            <form onSubmit={handleCreateAgent} className="admin-add-agent-box">
              <h4>+ Tambah Agen CS Baru</h4>
              <div className="admin-form-row">
                <input
                  className="admin-input"
                  value={agentForm.name}
                  onChange={(e) => setAgentForm({ ...agentForm, name: e.target.value })}
                  placeholder="Nama Lengkap Agen"
                  required
                />
                <input
                  className="admin-input"
                  value={agentForm.username}
                  onChange={(e) => setAgentForm({ ...agentForm, username: e.target.value })}
                  placeholder="Username Login"
                  required
                />
                <input
                  type="password"
                  className="admin-input"
                  value={agentForm.password}
                  onChange={(e) => setAgentForm({ ...agentForm, password: e.target.value })}
                  placeholder="Password"
                  required
                />
                <input
                  className="admin-input"
                  value={agentForm.department}
                  onChange={(e) => setAgentForm({ ...agentForm, department: e.target.value })}
                  placeholder="Departemen (Support)"
                />
                <button type="submit" className="btn btn-primary" disabled={submittingAgent}>
                  {submittingAgent ? 'Menambahkan…' : '+ Simpan Agen'}
                </button>
              </div>
            </form>

            {/* Table Agen CS */}
            <div className="admin-panel">
              <h3>Daftar Agen CS Terdaftar</h3>
              <table className="admin-table">
                <thead>
                  <tr>
                    <th>Nama Agen</th>
                    <th>Departemen</th>
                    <th>Status</th>
                    <th>Aksi Super Admin</th>
                  </tr>
                </thead>
                <tbody>
                  {agents.map((ag) => (
                    <tr key={ag.id}>
                      <td>
                        {editingAgentId === ag.id ? (
                          <input
                            className="admin-input input-sm"
                            value={editName}
                            onChange={(e) => setEditName(e.target.value)}
                          />
                        ) : (
                          <div className="ag-name">
                            <Icon name="user" size={15} />
                            <strong>{ag.name}</strong>
                          </div>
                        )}
                      </td>
                      <td>
                        {editingAgentId === ag.id ? (
                          <input
                            className="admin-input input-sm"
                            value={editDept}
                            onChange={(e) => setEditDept(e.target.value)}
                          />
                        ) : (
                          <span>{ag.department || 'Customer Support'}</span>
                        )}
                      </td>
                      <td>
                        <span className={`status-pill ${ag.is_online ? 'online' : 'offline'}`}>
                          <Icon name="dot" size={10} />
                          {ag.is_online ? 'Online' : 'Offline'}
                        </span>
                      </td>
                      <td>
                        {editingAgentId === ag.id ? (
                          <button
                            type="button"
                            className="btn btn-primary btn-sm"
                            onClick={() => handleSaveEditAgent(ag.id)}
                          >
                            Simpan
                          </button>
                        ) : (
                          <div className="admin-actions">
                            <button
                              type="button"
                              className="btn-edit"
                              onClick={() => {
                                setEditingAgentId(ag.id)
                                setEditName(ag.name)
                                setEditDept(ag.department || 'Customer Support')
                              }}
                            >
                              Edit Nama
                            </button>
                            <button
                              type="button"
                              className="btn-del"
                              onClick={() => handleDeleteAgent(ag.id)}
                            >
                              Hapus
                            </button>
                          </div>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}

        {!loading && activeTab === 'tickets' && (
          <div className="admin-tickets-full">
            <AgentDashboard />
          </div>
        )}

        {!loading && activeTab === 'snippets' && (
          <div className="admin-snippets-view">
            {/* Form Tambah Snippet Baru */}
            <form onSubmit={handleCreateSnippet} className="admin-add-agent-box">
              <h4>+ Tambah Template Balasan Cepat Baru</h4>
              <div className="admin-form-row">
                <input
                  className="admin-input"
                  value={snipForm.shortcut}
                  onChange={(e) => setSnipForm({ ...snipForm, shortcut: e.target.value })}
                  placeholder="Shortcut (contoh: /promo)"
                  required
                />
                <input
                  className="admin-input"
                  value={snipForm.title}
                  onChange={(e) => setSnipForm({ ...snipForm, title: e.target.value })}
                  placeholder="Judul Template (contoh: Diskon Promo)"
                  required
                />
              </div>
              <div style={{ marginTop: '10px' }}>
                <textarea
                  className="admin-input"
                  style={{ width: '100%', minHeight: '60px', resize: 'vertical' }}
                  value={snipForm.content}
                  onChange={(e) => setSnipForm({ ...snipForm, content: e.target.value })}
                  placeholder="Isi teks balasan cepat..."
                  required
                />
              </div>
              <button type="submit" className="btn btn-primary" style={{ marginTop: '10px' }} disabled={submittingSnip}>
                {submittingSnip ? 'Menyimpan…' : '+ Simpan Template Balasan Cepat'}
              </button>
            </form>

            <div className="admin-panel">
              <h3 style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                <Icon name="chat" size={18} />
                <span>Daftar Template Balasan Cepat ({snippets.length})</span>
              </h3>
              <div className="snippets-grid">
                {snippets.map((s) => (
                  <div key={s.id || s.shortcut} className="snippet-card">
                    {editingSnipId === s.id ? (
                      <div className="snippet-edit-box">
                        <input
                          className="admin-input input-sm"
                          value={editSnipData.shortcut}
                          onChange={(e) => setEditSnipData({ ...editSnipData, shortcut: e.target.value })}
                          placeholder="/shortcut"
                        />
                        <input
                          className="admin-input input-sm"
                          value={editSnipData.title}
                          onChange={(e) => setEditSnipData({ ...editSnipData, title: e.target.value })}
                          placeholder="Judul"
                        />
                        <textarea
                          className="admin-input input-sm"
                          style={{ minHeight: '60px', resize: 'vertical' }}
                          value={editSnipData.content}
                          onChange={(e) => setEditSnipData({ ...editSnipData, content: e.target.value })}
                          placeholder="Isi balasan"
                        />
                        <div className="admin-actions" style={{ marginTop: '6px' }}>
                          <button
                            type="button"
                            className="btn btn-primary btn-sm"
                            onClick={() => handleSaveEditSnippet(s.id)}
                          >
                            Simpan Edit
                          </button>
                          <button
                            type="button"
                            className="btn-del"
                            onClick={() => setEditingSnipId(null)}
                          >
                            Batal
                          </button>
                        </div>
                      </div>
                    ) : (
                      <>
                        <div className="snippet-header">
                          <span className="snippet-shortcut">{s.shortcut}</span>
                          <div className="snippet-actions">
                            <button
                              type="button"
                              className="btn-edit"
                              onClick={() => {
                                setEditingSnipId(s.id)
                                setEditSnipData({ shortcut: s.shortcut, title: s.title, content: s.content })
                              }}
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              className="btn-del"
                              onClick={() => handleDeleteSnippet(s.id)}
                            >
                              Hapus
                            </button>
                          </div>
                        </div>
                        <div className="snippet-title">{s.title}</div>
                        <div className="snippet-content">{s.content}</div>
                      </>
                    )}
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {!loading && activeTab === 'audit' && (
          <div className="admin-panel">
            <h3 style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <Icon name="clock" size={18} />
              <span>Enterprise Audit Trail Log ({auditLogs.length})</span>
            </h3>
            {auditLogs.length === 0 ? (
              <div className="agent-empty-text">Belum ada catatan log aktivitas audit.</div>
            ) : (
              <table className="admin-table">
                <thead>
                  <tr>
                    <th>Waktu (UTC)</th>
                    <th>Aksi Event</th>
                    <th>Pengguna</th>
                    <th>Role</th>
                    <th>Detail Aktivitas</th>
                  </tr>
                </thead>
                <tbody>
                  {auditLogs.map((log) => (
                    <tr key={log.id}>
                      <td style={{ fontSize: '12px', color: '#64748b' }}>
                        {formatRelative(log.createdAt)}
                      </td>
                      <td>
                        <span className="snippet-shortcut">{log.action}</span>
                      </td>
                      <td>
                        <strong>{log.actorName || 'System'}</strong>
                      </td>
                      <td>
                        <span className="status-pill online">{log.role || 'system'}</span>
                      </td>
                      <td style={{ fontSize: '12.5px', color: '#334155' }}>
                        {log.details}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
