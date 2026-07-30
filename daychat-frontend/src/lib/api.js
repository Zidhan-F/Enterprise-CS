// REST client for the DAYChat CS backend.
// All paths are relative so they flow through the Vite dev proxy (/api, /uploads)
// to the Go backend on :8080 — no CORS or absolute URLs required.

const API_BASE = '/api'

// Get the current auth token from localStorage.
function getToken() {
  return localStorage.getItem('daychat_token') || ''
}

async function request(path, options = {}) {
  const token = getToken()
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  })

  const contentType = res.headers.get('content-type') || ''
  const data = contentType.includes('application/json') ? await res.json() : await res.text()

  if (!res.ok) {
    if (res.status === 401) {
      localStorage.removeItem('daychat_token')
      localStorage.removeItem('daychat_user')
      window.location.reload()
      return
    }
    const message = (data && data.error) || res.statusText || 'Request failed'
    throw new Error(message)
  }
  return data
}

// POST /api/auth/login { username, password } -> { token, user }
export function loginAPI(username, password) {
  return request('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  })
}

// POST /api/auth/signup { username, password, name, email } -> { token, user }
// Registers a new customer account and returns a token (auto-login).
export function signupAPI({ username, password, name, email }) {
  return request('/auth/signup', {
    method: 'POST',
    body: JSON.stringify({ username, password, name, email }),
  })
}

// POST /api/auth/google { credential, email, name, googleId } -> { token, user }
export function googleAuthAPI(payload) {
  return request('/auth/google', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

// GET /api/auth/me -> AuthClaims
export function checkAuthAPI() {
  return request('/auth/me')
}

// GET /api/conversations/my -> { conversation, messages }
export function getMyConversation() {
  return request('/conversations/my')
}

// POST /api/conversations { name, email } -> { conversation, user }
export function createConversation({ name, email }) {
  return request('/conversations', {
    method: 'POST',
    body: JSON.stringify({ name, email }),
  })
}

// GET /api/conversations -> Conversation[]
export function listConversations() {
  return request('/conversations')
}

// GET /api/conversations/{id}/messages -> Message[]
export function getMessages(convId) {
  return request(`/conversations/${convId}/messages`)
}

// POST /api/conversations/{id}/assign { agentId } -> Conversation
export function assignAgent(convId, agentId) {
  return request(`/conversations/${convId}/assign`, {
    method: 'POST',
    body: JSON.stringify({ agentId }),
  })
}

// POST /api/conversations/{id}/resolve -> Conversation
export function resolveConversation(convId) {
  return request(`/conversations/${convId}/resolve`, {
    method: 'POST',
  })
}

// DELETE /api/conversations/{id} -> { message }
export function deleteConversation(convId) {
  return request(`/conversations/${convId}`, {
    method: 'DELETE',
  })
}

// POST /api/conversations/{id}/handoff { category, priority, subject } -> Conversation
export function handoffTicket(convId, { category, priority, subject }) {
  return request(`/conversations/${convId}/handoff`, {
    method: 'POST',
    body: JSON.stringify({ category, priority, subject }),
  })
}

// GET /api/agents -> Agent[]
export function listAgents() {
  return request('/agents')
}

// POST /api/agents { name, department, username, password } -> Agent
export function createAgentAPI({ name, department, username, password }) {
  return request('/agents', {
    method: 'POST',
    body: JSON.stringify({ name, department, username, password }),
  })
}

// PUT /api/agents/{id} { name, department } -> Agent
export function updateAgentAPI(id, { name, department }) {
  return request(`/agents/${id}`, {
    method: 'PUT',
    body: JSON.stringify({ name, department }),
  })
}

// DELETE /api/agents/{id} -> { message }
export function deleteAgentAPI(id) {
  return request(`/agents/${id}`, {
    method: 'DELETE',
  })
}

// POST /api/conversations/{id}/rating { rating, feedback } -> Conversation
export function submitCSATAPI(convId, { rating, feedback }) {
  return request(`/conversations/${convId}/rating`, {
    method: 'POST',
    body: JSON.stringify({ rating, feedback }),
  })
}

// GET /api/snippets -> Snippet[]
export function getSnippetsAPI() {
  return request('/snippets')
}

// POST /api/snippets { shortcut, title, content } -> Snippet
export function createSnippetAPI({ shortcut, title, content }) {
  return request('/snippets', {
    method: 'POST',
    body: JSON.stringify({ shortcut, title, content }),
  })
}

// PUT /api/snippets/{id} { shortcut, title, content } -> Snippet
export function updateSnippetAPI(id, { shortcut, title, content }) {
  return request(`/snippets/${id}`, {
    method: 'PUT',
    body: JSON.stringify({ shortcut, title, content }),
  })
}

// DELETE /api/snippets/{id} -> { message }
export function deleteSnippetAPI(id) {
  return request(`/snippets/${id}`, {
    method: 'DELETE',
  })
}

// GET /api/analytics -> AnalyticsData
export function getAnalyticsAPI() {
  return request('/analytics')
}

// GET /api/audit-logs -> AuditLog[]
export function getAuditLogsAPI() {
  return request('/audit-logs')
}

// POST /api/ai/summarize { convId, text } -> { summary }
export function summarizeConversationAPI(convId, text = '') {
  return request('/ai/summarize', {
    method: 'POST',
    body: JSON.stringify({ convId, text }),
  })
}

// POST /api/ai/polish { text } -> { polished }
export function polishMessageAPI(text) {
  return request('/ai/polish', {
    method: 'POST',
    body: JSON.stringify({ text }),
  })
}

// GET /api/models -> { activeModel, models }
export function getModelsAPI() {
  return request('/models')
}

// POST /api/upload (multipart, field "file") -> { url }
export async function uploadImage(file) {
  const token = getToken()
  const form = new FormData()
  form.append('file', file)

  const res = await fetch(`${API_BASE}/upload`, {
    method: 'POST',
    body: form,
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || 'Upload failed')
  }
  return data // { url: "/uploads/<name>" }
}
