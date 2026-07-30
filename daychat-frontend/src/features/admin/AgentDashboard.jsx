import { useEffect, useMemo, useRef, useState } from 'react'
import ChatBubble from '../../components/ChatBubble.jsx'
import Composer from '../../components/Composer.jsx'
import Icon from '../../components/Icon.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'

import useChatStore from '../../store/chatStore.js'
import useWebSocket from '../../hooks/useWebSocket.js'

import {
  assignAgent,
  getMessages,
  listConversations,
  resolveConversation,
  deleteConversation,
  summarizeConversationAPI,
} from '../../lib/api.js'
import { formatRelative } from '../../utils/format.js'
import { playNotificationSound } from '../../utils/audio.js'
import AnalyticsModal from '../../components/AnalyticsModal.jsx'
import ConfirmModal from '../../components/ConfirmModal.jsx'
import AgentManagementModal from '../../components/AgentManagementModal.jsx'
import './AgentDashboard.css'

const POLL_MS = 5000

export default function AgentDashboard() {
  const conversations = useChatStore((s) => s.conversations)
  const setConversations = useChatStore((s) => s.setConversations)
  const upsertConversation = useChatStore((s) => s.upsertConversation)
  const removeConversation = useChatStore((s) => s.removeConversation)
  const activeId = useChatStore((s) => s.activeConversationId)
  const setActiveId = useChatStore((s) => s.setActiveConversationId)
  const messagesMap = useChatStore((s) => s.messages)
  const setMessages = useChatStore((s) => s.setMessages)
  const addMessage = useChatStore((s) => s.addMessage)
  const currentAgent = useChatStore((s) => s.currentAgent)
  const setCurrentAgent = useChatStore((s) => s.setCurrentAgent)

  const [activeTab, setActiveTab] = useState('active') // 'active' | 'archived'
  const [searchQuery, setSearchQuery] = useState('')
  const [categoryFilter, setCategoryFilter] = useState('all') // 'all' | 'Teknis' | 'Tagihan' | 'Umum' | 'Komplain'
  const [theme, setTheme] = useState('light') // 'light' | 'dark'
  const [loadingList, setLoadingList] = useState(false)
  const [assigning, setAssigning] = useState(false)
  const [resolving, setResolving] = useState(false)
  const [deleteTargetId, setDeleteTargetId] = useState(null)
  const [deleting, setDeleting] = useState(false)
  const [showAnalytics, setShowAnalytics] = useState(false)
  const [showAgentMgmt, setShowAgentMgmt] = useState(false)
  const [aiSummary, setAiSummary] = useState('')
  const [summarizing, setSummarizing] = useState(false)
  const listRef = useRef(null)

  const handleAISummarize = async (convId) => {
    if (!convId || summarizing) return
    setSummarizing(true)
    try {
      const res = await summarizeConversationAPI(convId)
      if (res && res.summary) {
        setAiSummary(res.summary)
      }
    } catch (err) {
      console.error(err)
    } finally {
      setSummarizing(false)
    }
  }

  // Queue Sorting: Queued tickets waiting for takeover come first, ordered FIFO (earliest ticket created = top of queue).
  const activeConversations = useMemo(() => {
    const list = conversations.filter((c) => c.status !== 'resolved')
    return list.sort((a, b) => {
      if (a.status === 'queued' && b.status !== 'queued') return -1
      if (b.status === 'queued' && a.status !== 'queued') return 1

      // Earliest ticket first (FIFO)
      const timeA = new Date(a.createdAt || a.updatedAt).getTime()
      const timeB = new Date(b.createdAt || b.updatedAt).getTime()
      return timeA - timeB
    })
  }, [conversations])

  const archivedConversations = useMemo(
    () => conversations.filter((c) => c.status === 'resolved'),
    [conversations]
  )

  const displayedConversations = activeTab === 'active' ? activeConversations : archivedConversations

  const filteredConversations = useMemo(() => {
    return displayedConversations.filter((c) => {
      if (categoryFilter !== 'all' && c.category !== categoryFilter) return false
      if (searchQuery.trim()) {
        const q = searchQuery.toLowerCase().trim()
        const shortId = `#tkt-${(c.id || '').slice(0, 8).toLowerCase()}`
        const fullId = (c.id || '').toLowerCase()
        const category = (c.category || '').toLowerCase()
        const subject = (c.subject || '').toLowerCase()
        return shortId.includes(q) || fullId.includes(q) || category.includes(q) || subject.includes(q)
      }
      return true
    })
  }, [displayedConversations, categoryFilter, searchQuery])

  const activeConversation = useMemo(
    () => conversations.find((c) => c.id === activeId) || null,
    [conversations, activeId]
  )

  const activeMessages = useMemo(
    () => (activeId ? messagesMap[activeId] || [] : []),
    [messagesMap, activeId]
  )

  const renderCategoryBadge = (cat) => {
    if (!cat) return null
    return (
      <span className="category-tag">
        <Icon name="tag" size={11} />
        <span>{cat}</span>
      </span>
    )
  }

  const formatWaitTime = (createdAt) => {
    if (!createdAt) return ''
    const diffMinutes = Math.floor((Date.now() - new Date(createdAt).getTime()) / 60000)
    if (diffMinutes < 1) return '< 1 mnt'
    if (diffMinutes < 60) return `${diffMinutes} mnt`
    const hours = Math.floor(diffMinutes / 60)
    return `${hours} jam`
  }

  const downloadTranscript = (conv, msgs) => {
    if (!conv || !msgs.length) return
    const shortId = (conv.id || '').slice(0, 8).toUpperCase()
    let content = `====================================================\n`
    content += ` TRANSKRIP PERCAKAPAN DAYANTRA CUSTOMER SERVICE\n`
    content += ` No. Tiket  : #TKT-${shortId}\n`
    content += ` Kategori   : ${conv.category || 'Umum'}\n`
    content += ` Status     : ${conv.status}\n`
    content += ` Tanggal    : ${new Date(conv.createdAt).toLocaleString('id-ID')}\n`
    content += `====================================================\n\n`

    msgs.forEach((m) => {
      const time = new Date(m.createdAt).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
      const sender = m.isInternal ? '[INTERNAL NOTE]' : m.senderType === 'user' ? 'PELANGGAN' : m.senderType === 'agent' ? 'AGEN CS' : 'BOT AI'
      const text = m.payload?.text || (m.payload?.url ? `[Gambar: ${m.payload.url}]` : '')
      content += `[${time}] ${sender}: ${text}\n`
    })

    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `Transkrip_Tiket_TKT-${shortId}.txt`
    link.click()
    URL.revokeObjectURL(url)
  }

  // Polling conversations list.
  const refreshList = async () => {
    try {
      setLoadingList(true)
      const list = await listConversations()
      setConversations(list)
    } catch {
      /* ignore */
    } finally {
      setLoadingList(false)
    }
  }

  useEffect(() => {
    refreshList()
    const timer = setInterval(refreshList, POLL_MS)
    return () => clearInterval(timer)
  }, [])

  // Auto-set currentAgent fallback if empty.
  useEffect(() => {
    if (!currentAgent?.id) {
      setCurrentAgent({ id: 'agent-1', name: 'CS Agent' })
    }
  }, [currentAgent, setCurrentAgent])

  // Fetch messages when active conversation changes.
  useEffect(() => {
    if (!activeId) return
    let canceled = false
    getMessages(activeId)
      .then((msgs) => {
        if (!canceled) setMessages(activeId, msgs)
      })
      .catch(() => {})
    return () => {
      canceled = true
    }
  }, [activeId, setMessages])

  // Real-time WebSocket connection.
  const { status: wsStatus, sendMessage } = useWebSocket({
    role: 'agent',
    conversationId: activeId || undefined,
    onMessage: (frame) => {
      if (!frame || !frame.type) return

      if (frame.type === 'conversation_updated' && frame.conversation) {
        upsertConversation(frame.conversation)
        playNotificationSound()
      } else if (frame.type === 'message' && frame.payload) {
        addMessage(frame.payload.conversationId, frame.payload)
        playNotificationSound()
      }
    },
  })

  const openConversation = (conv) => {
    setActiveId(conv.id)
  }

  const handleAssign = async () => {
    if (!activeConversation || !currentAgent?.id) return
    setAssigning(true)
    try {
      const updated = await assignAgent(activeConversation.id, currentAgent.id)
      upsertConversation(updated)
    } catch (err) {
      alert(err.message || 'Gagal mengambil alih percakapan.')
    } finally {
      setAssigning(false)
    }
  }

  const handleResolve = async (e, convId) => {
    if (e) e.stopPropagation()
    const targetId = convId || activeConversation?.id
    if (!targetId) return
    setResolving(true)
    try {
      const updated = await resolveConversation(targetId)
      upsertConversation(updated)
    } catch (err) {
      alert(err.message || 'Gagal menyelesaikan percakapan.')
    } finally {
      setResolving(false)
    }
  }

  const promptDelete = (e, convId) => {
    if (e) e.stopPropagation()
    const targetId = convId || activeConversation?.id
    if (!targetId) return
    setDeleteTargetId(targetId)
  }

  const handleConfirmDelete = async () => {
    if (!deleteTargetId) return
    setDeleting(true)
    try {
      await deleteConversation(deleteTargetId)
      removeConversation(deleteTargetId)
      setDeleteTargetId(null)
    } catch (err) {
      alert(err.message || 'Gagal menghapus percakapan.')
    } finally {
      setDeleting(false)
    }
  }

  const handleSend = (msgPayload) => {
    if (!activeId) return
    sendMessage({
      type: 'message',
      conversationId: activeId,
      payload: msgPayload,
    })
  }

  // Auto-scroll thread.
  useEffect(() => {
    const el = listRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [activeMessages, activeId])

  const connected = wsStatus === 'open'
  const canReply = activeConversation?.status === 'agent_active'
  const isResolved = activeConversation?.status === 'resolved'

  return (
    <div className={`agent-shell ${theme === 'dark' ? 'dark-theme' : ''} ${activeId ? 'has-active' : ''}`}>
      {showAnalytics && <AnalyticsModal onClose={() => setShowAnalytics(false)} />}

      {/* Left: conversation list */}
      <aside className="agent-sidebar">
        <div className="agent-sidebar-head">
          <div className="agent-sidebar-title">
            <Icon name="inbox" size={18} />
            <span>Percakapan</span>
          </div>
          <div className="agent-sidebar-actions">
            <button
              className="icon-btn agent-refresh"
              onClick={refreshList}
              disabled={loadingList}
              title="Refresh"
              aria-label="Refresh conversations"
            >
              <Icon name="refresh" size={17} />
            </button>
          </div>
        </div>

        {/* Search Bar */}
        <div className="agent-search-box">
          <input
            className="agent-search-input"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Cari #TKT-ID, kategori, subjek..."
          />
          {searchQuery && (
            <button
              type="button"
              className="agent-search-clear"
              onClick={() => setSearchQuery('')}
            >
              <Icon name="close" size={12} />
            </button>
          )}
        </div>

        {/* Category Filter Pills */}
        <div className="agent-cat-pills">
          {['all', 'Teknis', 'Tagihan', 'Umum', 'Komplain'].map((cat) => (
            <button
              key={cat}
              type="button"
              className={`cat-pill ${categoryFilter === cat ? 'active' : ''}`}
              onClick={() => setCategoryFilter(cat)}
            >
              {cat === 'all' ? 'Semua' : cat}
            </button>
          ))}
        </div>

        {/* Tab switch bar: Aktif vs Arsip */}
        <div className="agent-tabs">
          <button
            type="button"
            className={`agent-tab-btn ${activeTab === 'active' ? 'active' : ''}`}
            onClick={() => setActiveTab('active')}
          >
            <Icon name="chat" size={14} />
            <span>Aktif</span>
            {activeConversations.length > 0 && (
              <span className="agent-tab-count">{activeConversations.length}</span>
            )}
          </button>
          <button
            type="button"
            className={`agent-tab-btn ${activeTab === 'archived' ? 'active' : ''}`}
            onClick={() => setActiveTab('archived')}
          >
            <Icon name="archive" size={14} />
            <span>Arsip</span>
            {archivedConversations.length > 0 && (
              <span className="agent-tab-count archived-count">{archivedConversations.length}</span>
            )}
          </button>
        </div>

        <div className="agent-conv-list">
          {filteredConversations.length === 0 && (
            <div className="agent-conv-empty">
              {searchQuery || categoryFilter !== 'all'
                ? 'Tidak ada tiket yang cocok dengan pencarian/filter.'
                : activeTab === 'active'
                ? 'Belum ada percakapan aktif.'
                : 'Belum ada percakapan di arsip.'}
            </div>
          )}
          {filteredConversations.map((conv) => (
            <button
              key={conv.id}
              className={`agent-conv-item ${conv.id === activeId ? 'active' : ''} ${conv.priority === 'high' || conv.sentiment === 'urgent' ? 'urgent-item' : ''}`}
              onClick={() => openConversation(conv)}
            >
              <div className="agent-conv-avatar">
                <Icon name="user" size={18} />
              </div>
              <div className="agent-conv-body">
                <div className="agent-conv-top">
                  <span className="agent-conv-name">
                    #TKT-{conv.id.slice(0, 8).toUpperCase()}
                  </span>
                  <span className="agent-conv-time">
                    {formatRelative(conv.updatedAt || conv.createdAt)}
                  </span>
                </div>
                <div className="agent-conv-badges">
                  <StatusBadge status={conv.status} size="sm" />
                  {renderCategoryBadge(conv.category)}
                  {conv.status === 'queued' && (
                    <span className="sla-tag" title="Waktu tunggu antrean SLA">
                      <Icon name="clock" size={11} />
                      <span>{formatWaitTime(conv.createdAt)}</span>
                    </span>
                  )}
                  {conv.sentiment === 'urgent' && (
                    <span className="sentiment-tag tag-urgent">
                      <Icon name="error" size={11} />
                      <span>Urgent</span>
                    </span>
                  )}
                  {conv.sentiment === 'frustrated' && (
                    <span className="sentiment-tag tag-frustrated">
                      <Icon name="error" size={11} />
                      <span>Perhatian</span>
                    </span>
                  )}
                  {conv.sentiment === 'positive' && (
                    <span className="sentiment-tag tag-positive">
                      <Icon name="check" size={11} />
                      <span>Positif</span>
                    </span>
                  )}
                  {activeTab === 'archived' && (
                    <button
                      type="button"
                      className="agent-item-delete-btn"
                      onClick={(e) => promptDelete(e, conv.id)}
                      title="Hapus dari Arsip"
                    >
                      <Icon name="trash" size={14} />
                    </button>
                  )}
                </div>
              </div>
            </button>
          ))}
        </div>
      </aside>

      {/* Right: active conversation */}
      <section className="agent-main">
        {!activeConversation ? (
          <div className="agent-placeholder">
            <div className="agent-placeholder-icon">
              <Icon name="chat" size={28} />
            </div>
            <h3>Pilih Percakapan</h3>
            <p>Pilih percakapan dari daftar di sebelah kiri untuk melihat atau membalas pesan.</p>
          </div>
        ) : (
          <>
            <header className="agent-thread-head">
              <div className="agent-thread-info">
                <button
                  type="button"
                  className="agent-back-btn"
                  onClick={() => setActiveId(null)}
                  title="Kembali ke daftar"
                >
                  <Icon name="close" size={18} />
                </button>
                <div className="agent-thread-avatar">
                  <Icon name="user" size={20} />
                </div>
                <div>
                  <div className="agent-thread-title">
                    Tiket #TKT-{activeConversation.id.slice(0, 8).toUpperCase()}
                  </div>
                  <div className="ticket-header-subinfo">
                    {renderCategoryBadge(activeConversation.category)}
                    <span className="agent-thread-sub">
                      {connected ? 'Live' : wsStatus === 'connecting' ? 'Connecting…' : 'Offline'}
                    </span>
                  </div>
                </div>
              </div>
              <div className="agent-thread-actions">
                <button
                  type="button"
                  className="agent-download-btn"
                  style={{ background: '#f0fdf4', color: '#166534', borderColor: '#bbf7d0' }}
                  onClick={() => handleAISummarize(activeConversation.id)}
                  disabled={summarizing}
                  title="Ringkaskan percakapan dengan AI"
                >
                  <Icon name="star" size={14} />
                  <span>{summarizing ? 'Menganalisis…' : 'Ringkasan AI'}</span>
                </button>

                <button
                  type="button"
                  className="agent-download-btn"
                  onClick={() => downloadTranscript(activeConversation, activeMessages)}
                  title="Unduh Transkrip Percakapan"
                >
                  <Icon name="download" size={15} />
                  <span>Transkrip</span>
                </button>

                <StatusBadge status={activeConversation.status} />

                {/* Selesaikan Chat button (if not resolved) */}
                {!isResolved && (
                  <>
                    {activeConversation.status !== 'agent_active' && (
                      <button
                        className="btn btn-primary"
                        onClick={handleAssign}
                        disabled={assigning || !currentAgent?.id}
                      >
                        <Icon name="agent" size={17} />
                        {assigning ? 'Mengambil alih…' : 'Ambil Alih Chat'}
                      </button>
                    )}
                    <button
                      type="button"
                      className="agent-done-btn"
                      onClick={(e) => handleResolve(e)}
                      disabled={resolving}
                      title="Selesaikan percakapan dan pindahkan ke Arsip"
                    >
                      <Icon name="check" size={16} />
                      <span>{resolving ? 'Proses…' : 'Selesaikan Chat (Done)'}</span>
                    </button>
                  </>
                )}

                {/* Delete button (if resolved/archived) */}
                {isResolved && (
                  <button
                    type="button"
                    className="agent-delete-btn"
                    onClick={(e) => promptDelete(e)}
                    disabled={deleting && deleteTargetId === activeConversation.id}
                    title="Hapus percakapan secara permanen dari Arsip"
                  >
                    <Icon name="trash" size={16} />
                    <span>Hapus dari Arsip</span>
                  </button>
                )}
              </div>
            </header>

            <div className="agent-thread-content-row">
              <div className="agent-thread-main-col">
                {aiSummary && (
                  <div className="ticket-subject-banner" style={{ background: '#f0fdf4', borderColor: '#bbf7d0', color: '#166534', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                    <div style={{ display: 'flex', gap: '10px' }}>
                      <Icon name="star" size={18} />
                      <div>
                        <strong>Ringkasan AI Intelijen:</strong>
                        <div style={{ marginTop: '4px', fontSize: '13px', lineHeight: '1.4' }}>{aiSummary}</div>
                      </div>
                    </div>
                    <button type="button" onClick={() => setAiSummary('')} style={{ background: 'none', border: 'none', cursor: 'pointer', color: '#166534' }}>
                      <Icon name="close" size={14} />
                    </button>
                  </div>
                )}

                {activeConversation.subject && (
                  <div className="ticket-subject-banner">
                    <Icon name="inbox" size={16} />
                    <div>
                      <strong>Subjek Tiket:</strong> {activeConversation.subject}
                    </div>
                  </div>
                )}

                <div className="agent-messages" ref={listRef}>
                  {activeMessages.length === 0 && (
                    <div className="agent-conv-empty agent-thread-empty">
                      Belum ada pesan di percakapan ini.
                    </div>
                  )}
                  {activeMessages.map((m) => (
                    <ChatBubble key={m.id} message={m} selfType="agent" />
                  ))}
                </div>

                {isResolved ? (
                  <div className="agent-resolved-box">
                    <Icon name="archive" size={16} />
                    <span>Percakapan ini telah diselesaikan dan tersimpan di Arsip.</span>
                  </div>
                ) : canReply ? (
                  <Composer
                    onSend={handleSend}
                    disabled={!connected}
                    showInternalToggle={true}
                    placeholder={connected ? 'Balas sebagai agen CS (ketik / untuk shortcodes)…' : 'Menghubungkan…'}
                  />
                ) : (
                  <div className="agent-locked">
                    <Icon name="agent" size={16} />
                    <span>Ambil alih percakapan ini untuk mulai membalas.</span>
                  </div>
                )}
              </div>

              {/* Customer CRM Metadata Sidebar Card */}
              <aside className="crm-sidebar">
                <div className="crm-card-header">
                  <Icon name="user" size={16} />
                  <span>Profil Pelanggan</span>
                </div>

                <div className="crm-profile-info">
                  <div className="crm-avatar-box">
                    <Icon name="user" size={24} />
                  </div>
                  <div className="crm-user-name">Sesi Pelanggan #{activeConversation.id.slice(0, 6).toUpperCase()}</div>
                  <div className="crm-user-badge">
                    <Icon name="user" size={11} />
                    <span>Customer</span>
                  </div>
                </div>

                <div className="crm-details-group">
                  <div className="crm-detail-row">
                    <span className="crm-detail-lbl">No. Tiket</span>
                    <span className="crm-detail-val">#TKT-{activeConversation.id.slice(0, 8).toUpperCase()}</span>
                  </div>
                  <div className="crm-detail-row">
                    <span className="crm-detail-lbl">Kategori</span>
                    <span className="crm-detail-val">{activeConversation.category || 'Umum'}</span>
                  </div>
                  <div className="crm-detail-row">
                    <span className="crm-detail-lbl">Waktu Dibuat</span>
                    <span className="crm-detail-val">{formatRelative(activeConversation.createdAt)}</span>
                  </div>
                  <div className="crm-detail-row">
                    <span className="crm-detail-lbl">Status Chat</span>
                    <span className="crm-detail-val">{activeConversation.status}</span>
                  </div>
                  <div className="crm-detail-row">
                    <span className="crm-detail-lbl">Koneksi Live</span>
                    <span className="crm-detail-val">
                      <Icon name="dot" size={12} className={connected ? "online-dot-icon" : "offline-dot-icon"} />
                      <span>{connected ? 'Online' : 'Offline'}</span>
                    </span>
                  </div>
                </div>
              </aside>
            </div>
          </>
        )}
      </section>

      {/* Professional Confirmation Modal for Delete Action */}
      <ConfirmModal
        isOpen={!!deleteTargetId}
        title="Hapus Percakapan dari Arsip"
        message="Apakah Anda yakin ingin menghapus percakapan ini secara permanen dari arsip? Seluruh riwayat pesan sesi ini akan dihapus dan tidak dapat dikembalikan."
        confirmText="Hapus Permanen"
        cancelText="Batal"
        variant="danger"
        loading={deleting}
        onConfirm={handleConfirmDelete}
        onClose={() => setDeleteTargetId(null)}
      />

      <AgentManagementModal
        isOpen={showAgentMgmt}
        onClose={() => setShowAgentMgmt(false)}
      />
    </div>
  )
}
