import { create } from 'zustand'

const TOKEN_KEY = 'daychat_token'
const USER_KEY = 'daychat_user'

// Auth state store using Zustand.
export const useAuthStore = create((set, get) => ({
  token: localStorage.getItem(TOKEN_KEY) || null,
  user: JSON.parse(localStorage.getItem(USER_KEY) || 'null'),
  isAuthenticated: Boolean(localStorage.getItem(TOKEN_KEY)),
  loading: false,
  error: null,

  setAuth: (token, user) => {
    localStorage.setItem(TOKEN_KEY, token)
    localStorage.setItem(USER_KEY, JSON.stringify(user))
    set({ token, user, isAuthenticated: true, error: null })
  },

  logout: () => {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
    set({ token: null, user: null, isAuthenticated: false, error: null })
  },

  setError: (error) => set({ error }),
  setLoading: (loading) => set({ loading }),

  getRole: () => get().user?.role || null,
  getEntityId: () => get().user?.entityId || null,
  getToken: () => get().token,
}))

export default useAuthStore
