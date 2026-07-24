import { useState } from 'react'
import Icon from '../../components/Icon.jsx'
import useAuthStore from '../../store/authStore.js'
import { loginAPI } from '../../lib/api.js'
import './LoginPage.css'

export default function LoginPage() {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const setAuth = useAuthStore((s) => s.setAuth)

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!username.trim() || !password.trim()) {
      setError('Please enter username and password.')
      return
    }
    setError('')
    setLoading(true)
    try {
      const res = await loginAPI(username.trim(), password.trim())
      setAuth(res.token, res.user)
    } catch (err) {
      setError(err.message || 'Login failed. Please check your credentials.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      {/* Animated background shapes */}
      <div className="login-bg-shapes">
        <div className="login-shape login-shape-1" />
        <div className="login-shape login-shape-2" />
        <div className="login-shape login-shape-3" />
      </div>

      <div className="login-card">
        {/* Brand header */}
        <div className="login-brand">
          <span className="login-brand-mark">
            <Icon name="chat" size={28} />
          </span>
          <div className="login-brand-text">
            <span className="login-brand-name">Dayantara CS</span>
            <span className="login-brand-tag">Customer Service Platform</span>
          </div>
        </div>

        <h2 className="login-title">Welcome back</h2>
        <p className="login-subtitle">Sign in to access your dashboard</p>

        <form className="login-form" onSubmit={handleSubmit}>
          <div className="login-field-group">
            <label className="field-label" htmlFor="login-username">
              Username
            </label>
            <div className="login-input-wrap">
              <Icon name="user" size={16} />
              <input
                id="login-username"
                className="field login-input"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="e.g. agent"
                autoComplete="username"
                autoFocus
              />
            </div>
          </div>

          <div className="login-field-group">
            <label className="field-label" htmlFor="login-password">
              Password
            </label>
            <div className="login-input-wrap">
              <Icon name="lock" size={16} />
              <input
                id="login-password"
                className="field login-input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Enter your password"
                autoComplete="current-password"
              />
            </div>
          </div>

          {error && (
            <div className="login-error">
              <Icon name="error" size={14} />
              <span>{error}</span>
            </div>
          )}

          <button
            type="submit"
            className="btn btn-primary login-submit"
            disabled={loading}
          >
            {loading ? (
              <>
                <span className="login-spinner" />
                Signing in…
              </>
            ) : (
              'Sign in'
            )}
          </button>
        </form>

        <div className="login-footer">
          <div className="login-hint">
            <span className="login-hint-label">Demo accounts:</span>
            <div className="login-hint-accounts">
              <code>agent / agent123</code>
              <span className="login-hint-divider">•</span>
              <code>customer / customer123</code>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
