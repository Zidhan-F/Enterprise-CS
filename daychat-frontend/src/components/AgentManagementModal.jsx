import { useEffect, useState } from 'react'
import Icon from './Icon.jsx'
import { listAgents, createAgentAPI, updateAgentAPI, deleteAgentAPI } from '../lib/api.js'
import './AgentManagementModal.css'

export default function AgentManagementModal({ isOpen, onClose }) {
  const [agents, setAgents] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [editingId, setEditingId] = useState(null)
  const [editName, setEditName] = useState('')
  const [editDept, setEditDept] = useState('')

  // New Agent Form state
  const [form, setForm] = useState({
    name: '',
    username: '',
    password: '',
    department: 'Customer Support',
  })
  const [submitting, setSubmitting] = useState(false)

  const fetchAgents = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listAgents()
      setAgents(Array.isArray(data) ? data : [])
    } catch (err) {
      setError(err.message || 'Gagal mengambil daftar agen')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (isOpen) fetchAgents()
  }, [isOpen])

  if (!isOpen) return null

  const handleCreate = async (e) => {
    e.preventDefault()
    if (!form.name.trim() || !form.username.trim() || !form.password.trim() || submitting) return
    setSubmitting(true)
    setError('')
    try {
      await createAgentAPI(form)
      setForm({ name: '', username: '', password: '', department: 'Customer Support' })
      fetchAgents()
    } catch (err) {
      setError(err.message || 'Gagal menambahkan agen baru')
    } finally {
      setSubmitting(false)
    }
  }

  const startEdit = (agent) => {
    setEditingId(agent.id)
    setEditName(agent.name)
    setEditDept(agent.department || 'Customer Support')
  }

  const saveEdit = async (id) => {
    try {
      await updateAgentAPI(id, { name: editName, department: editDept })
      setEditingId(null)
      fetchAgents()
    } catch (err) {
      alert(err.message || 'Gagal memperbarui agen')
    }
  }

  const handleDelete = async (id) => {
    if (!window.confirm('Apakah Anda yakin ingin menghapus agen ini?')) return
    try {
      await deleteAgentAPI(id)
      fetchAgents()
    } catch (err) {
      alert(err.message || 'Gagal menghapus agen')
    }
  }

  return (
    <div className="agent-modal-backdrop" onClick={onClose}>
      <div className="agent-modal-card" onClick={(e) => e.stopPropagation()}>
        <div className="agent-modal-header">
          <div className="agent-modal-header-title">
            <div className="agent-modal-header-icon">
              <Icon name="agent" size={20} />
            </div>
            <div>
              <h3>Manajemen Agen CS (Super Admin)</h3>
              <p>Kelola daftar agen, ubah nama agen, dan tambahkan akun agen baru</p>
            </div>
          </div>
          <button type="button" className="agent-modal-close" onClick={onClose}>
            <Icon name="close" size={16} />
          </button>
        </div>

        <div className="agent-modal-body">
          {error && <div className="agent-modal-error">{error}</div>}

          {/* Form Tambah Agen Baru */}
          <form onSubmit={handleCreate} className="agent-add-form">
            <h4>+ Tambah Agen CS Baru</h4>
            <div className="agent-form-grid">
              <div>
                <label className="agent-form-label">Nama Lengkap Agen</label>
                <input
                  className="agent-form-input"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  placeholder="Contoh: Sarah Wijaya"
                  required
                />
              </div>
              <div>
                <label className="agent-form-label">Username Login</label>
                <input
                  className="agent-form-input"
                  value={form.username}
                  onChange={(e) => setForm({ ...form, username: e.target.value })}
                  placeholder="agent_sarah"
                  required
                />
              </div>
              <div>
                <label className="agent-form-label">Password Login</label>
                <input
                  type="password"
                  className="agent-form-input"
                  value={form.password}
                  onChange={(e) => setForm({ ...form, password: e.target.value })}
                  placeholder="******"
                  required
                />
              </div>
              <div>
                <label className="agent-form-label">Departemen / Divisi</label>
                <input
                  className="agent-form-input"
                  value={form.department}
                  onChange={(e) => setForm({ ...form, department: e.target.value })}
                  placeholder="Customer Support"
                />
              </div>
            </div>
            <button type="submit" className="btn btn-primary agent-add-submit" disabled={submitting}>
              {submitting ? 'Menambahkan…' : '+ Simpan Agen Baru'}
            </button>
          </form>

          {/* Daftar Agen CS */}
          <div className="agent-table-wrapper">
            <h4>Daftar Agen CS Aktif ({agents.length})</h4>
            {loading ? (
              <div className="agent-loading">Memuat daftar agen…</div>
            ) : agents.length === 0 ? (
              <div className="agent-empty-text">Belum ada agen terdaftar.</div>
            ) : (
              <table className="agent-table">
                <thead>
                  <tr>
                    <th>Nama Agen</th>
                    <th>Departemen</th>
                    <th>Status</th>
                    <th>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {agents.map((agent) => (
                    <tr key={agent.id}>
                      <td>
                        {editingId === agent.id ? (
                          <input
                            className="agent-form-input agent-input-sm"
                            value={editName}
                            onChange={(e) => setEditName(e.target.value)}
                          />
                        ) : (
                          <div className="agent-name-box">
                            <Icon name="user" size={15} />
                            <strong>{agent.name}</strong>
                          </div>
                        )}
                      </td>
                      <td>
                        {editingId === agent.id ? (
                          <input
                            className="agent-form-input agent-input-sm"
                            value={editDept}
                            onChange={(e) => setEditDept(e.target.value)}
                          />
                        ) : (
                          <span>{agent.department || 'Customer Support'}</span>
                        )}
                      </td>
                      <td>
                        <span className={`agent-online-badge ${agent.is_online ? 'online' : 'offline'}`}>
                          <Icon name="dot" size={10} />
                          {agent.is_online ? 'Online' : 'Offline'}
                        </span>
                      </td>
                      <td>
                        {editingId === agent.id ? (
                          <button
                            type="button"
                            className="btn btn-primary agent-btn-sm"
                            onClick={() => saveEdit(agent.id)}
                          >
                            Simpan
                          </button>
                        ) : (
                          <div className="agent-actions-group">
                            <button
                              type="button"
                              className="agent-edit-btn"
                              onClick={() => startEdit(agent)}
                              title="Edit Nama Agen"
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              className="agent-del-btn"
                              onClick={() => handleDelete(agent.id)}
                              title="Hapus Agen"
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
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
