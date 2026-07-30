import { create } from 'zustand'

// Global chat state shared by the customer widget and the agent dashboard.
// Messages are keyed by conversationId so multiple agent sessions can coexist.
export const useChatStore = create((set, get) => ({
  // Conversation list (agent dashboard).
  conversations: [],
  // The conversation the agent is currently viewing.
  activeConversationId: null,
  // messages: { [conversationId]: Message[] }
  messages: {},
  // WebSocket connection status label (per-view UI use).
  status: 'idle',
  // The active agent (from GET /api/agents).
  currentAgent: null,

  setStatus: (status) => set({ status }),

  setCurrentAgent: (agent) => set({ currentAgent: agent }),

  setConversations: (conversations) => set({ conversations }),

  setActiveConversationId: (id) => set({ activeConversationId: id }),

  // Insert or update a conversation in the list (keeps newest-first order).
  upsertConversation: (conv) =>
    set((state) => {
      if (!conv || !conv.id) return {}
      const existing = state.conversations.filter((c) => c.id !== conv.id)
      const next = [conv, ...existing]
      next.sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt))
      return { conversations: next }
    }),

  // Replace the full message list for a conversation (used for history/refresh).
  setMessages: (convId, msgs) =>
    set((state) => ({
      messages: { ...state.messages, [convId]: Array.isArray(msgs) ? msgs : [] },
    })),

  // Append a single message, de-duplicating by id.
  addMessage: (convId, msg) =>
    set((state) => {
      if (!convId || !msg) return {}
      const current = state.messages[convId] || []
      if (msg.id && current.some((m) => m.id === msg.id)) return {}
      return {
        messages: { ...state.messages, [convId]: [...current, msg] },
      }
    }),

  // Remove a conversation from the list and clear its state.
  removeConversation: (convId) =>
    set((state) => {
      const nextConvs = state.conversations.filter((c) => c.id !== convId)
      const nextMsgs = { ...state.messages }
      delete nextMsgs[convId]
      return {
        conversations: nextConvs,
        messages: nextMsgs,
        activeConversationId: state.activeConversationId === convId ? null : state.activeConversationId,
      }
    }),

  // Clear a conversation's cached messages.
  clearMessages: (convId) =>
    set((state) => {
      const next = { ...state.messages }
      delete next[convId]
      return { messages: next }
    }),

  // Convenience selector.
  getMessagesFor: (convId) => get().messages[convId] || [],
}))

export default useChatStore
