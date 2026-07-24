import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../components/Icon.jsx'
import ChatBubble from '../../components/ChatBubble.jsx'
import Composer from '../../components/Composer.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import useWebSocket from '../../hooks/useWebSocket.js'
import useChatStore from '../../store/chatStore.js'
import {
  assignAgent,
  getMessages,
  listAgents,
  listConversations,
} from '../../lib/api.js'
import { formatRelative } from '../../utils/format.js'
import './AgentDashboard.css'

const POLL_MS = 5000

export default function AgentDashboard() {
  const conversations = useChatStore((s) => s.conversations)
  const setConversations = useChatStore((s) => s.setConversations)
  const upsertConversation = useChatStore((s) => s.upsertConversation)
  const activeId = useChatStore((s) => s.activeConversationId)
  const setActiveId = useChatStore((s) => s.setActiveConversationId)
  const messagesMap = useChatStore((s) => s.messages)
  const setMessages = useChatStore((s) => s.setMessages)
  const addMessage = useChatStore((s) => s.addMessage)
  const currentAgent = useChatStore((s) => s.currentAgent)
  const setCurrentAgent = useChatStore((s) => s.setCurrentAgent)

  const [loadingList, setLoadingList] = useState(false)
  const [assigning, setAssigning] = useState(false)
  const listRef = useRef(null)

  const activeConversation = useMemo(
    () => conversations.find((c) => c.id === activeId) || null,
    [conversations, activeId]
  )
  const activeMessages = messagesMap[activeId] || []

  // Load seeded demo agent once.
  useEffect(() => {
    let cancelled = false
    listAgents()
      .then((agents) => {
        if (!cancelled && Array.isArray(agents) && agents.length > 0) {
          setCurrentAgent(agents[0])
        }
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [setCurrentAgent])

  // Poll conversation list.
  const refreshList = useCallback(async () => {
    setLoadingList(true)
    try {
      const convs = await listConversations()
      setConversations(Array.isArray(convs) ? convs : [])
    } catch {
      /* keep existing list on error */
    } finally {
      setLoadingList(false)
    }
  }, [setConversations])

  useEffect(() => {
    refreshList()
    const t = setInterval(refreshList, POLL_MS)
    return () => clearInterval(t)
  }, [refreshList])

  // WebSocket for the active conversation (agent role).
  const onMessage = useCallback(
    (frame) => {
      const { type, conversationId, payload } = frame
      const convId = conversationId || activeId
      switch (type) {
        case 'history':
          setMessages(convId, Array.isArray(payload) ? payload : [])
          break
        case 'message':
        case 'bot_message':
          if (payload && payload.id) addMessage(convId, payload)
          break
        case 'conversation_update':
          if (payload && payload.id) upsertConversation(payload)
          break
        case 'handoff':
          refreshList()
          break
        default:
          break
      }
    },
    [activeId, setMessages, addMessage, upsertConversation, refreshList]
  )

  const { status: wsStatus, sendMessage } = useWebSocket({
    enabled: Boolean(activeId) && Boolean(currentAgent?.id),
    role: 'agent',
    conversationId: activeId,
    agentId: currentAgent?.id,
    onMessage,
  })

  // Load history when a conversation is opened.
  const openConversation = async (conv) => {
    setActiveId(conv.id)
    try {
      const history = await getMessages(conv.id)
      setMessages(conv.id, Array.isArray(history) ? history : [])
    } catch {
      setMessages(conv.id, [])
    }
  }

  const handleAssign = async () => {
    if (!activeConversation || !currentAgent?.id) return
    setAssigning(true)
    try {
      const updated = await assignAgent(activeConversation.id, currentAgent.id)
      upsertConversation(updated)
    } catch {
      /* ignore; UI will refresh on next poll */
    } finally {
      setAssigning(false)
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

  return (
    <div className="agent-shell">
      {/* Left: conversation list */}
      <aside className="agent-sidebar">
        <div className="agent-sidebar-head">
          <div className="agent-sidebar-title">
            <Icon name="inbox" size={18} />
            <span>Conversations</span>
          </div>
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

        <div className="agent-conv-list">
          {conversations.length === 0 && (
            <div className="agent-conv-empty">No conversations yet.</div>
          )}
          {conversations.map((conv) => (
            <button
              key={conv.id}
              className={`agent-conv-item ${conv.id === activeId ? 'active' : ''}`}
              onClick={() => openConversation(conv)}
            >
              <div className="agent-conv-avatar">
                <Icon name="user" size={18} />
              </div>
              <div className="agent-conv-body">
                <div className="agent-conv-top">
                  <span className="agent-conv-name">
                    Conversation {conv.id.slice(0, 8)}
                  </span>
                  <span className="agent-conv-time">
                    {formatRelative(conv.updatedAt || conv.createdAt)}
                  </span>
                </div>
                <StatusBadge status={conv.status} size="sm" />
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
            <h3>Select a conversation</h3>
            <p>Choose a conversation from the list to view its history and reply.</p>
          </div>
        ) : (
          <>
            <header className="agent-thread-head">
              <div className="agent-thread-info">
                <div className="agent-thread-avatar">
                  <Icon name="user" size={20} />
                </div>
                <div>
                  <div className="agent-thread-title">
                    Conversation {activeConversation.id.slice(0, 8)}
                  </div>
                  <div className="agent-thread-sub">
                    {connected ? 'Live' : wsStatus === 'connecting' ? 'Connecting…' : 'Offline'}
                  </div>
                </div>
              </div>
              <div className="agent-thread-actions">
                <StatusBadge status={activeConversation.status} />
                {activeConversation.status !== 'agent_active' && (
                  <button
                    className="btn btn-primary"
                    onClick={handleAssign}
                    disabled={assigning || !currentAgent?.id}
                  >
                    <Icon name="agent" size={17} />
                    {assigning ? 'Assigning…' : 'Take over'}
                  </button>
                )}
              </div>
            </header>

            <div className="agent-messages" ref={listRef}>
              {activeMessages.length === 0 && (
                <div className="agent-conv-empty agent-thread-empty">
                  No messages in this conversation yet.
                </div>
              )}
              {activeMessages.map((m) => (
                <ChatBubble key={m.id} message={m} selfType="agent" />
              ))}
            </div>

            {canReply ? (
              <Composer
                onSend={handleSend}
                disabled={!connected}
                placeholder={connected ? 'Reply as agent…' : 'Connecting…'}
              />
            ) : (
              <div className="agent-locked">
                <Icon name="agent" size={16} />
                Take over this conversation to reply as an agent.
              </div>
            )}
          </>
        )}
      </section>
    </div>
  )
}
