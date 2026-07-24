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
    // If 401, clear auth and redirect to login.
    if (res.status === 401) {
      localStorage.removeItem('daychat_token')
      localStorage.removeItem('daychat_user')
      // Trigger a page reload to go back to login if needed.
      if (window.location.pathname !== '/') {
        window.location.href = '/'
      }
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

// GET /api/auth/me -> AuthClaims
export function checkAuthAPI() {
  return request('/auth/me')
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

// GET /api/agents -> Agent[]
export function listAgents() {
  return request('/agents')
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
