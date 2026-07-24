import { useState } from 'react'
import Icon from '../../components/Icon.jsx'
import useAuthStore from '../../store/authStore.js'
import { loginAPI, signupAPI } from '../../lib/api.js'
import './LoginPage.css'

export default function LoginPage() {
  const [mode, setMode] = useState('signin') // 'signin' | 'signup'
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const setAuth = useAuthStore((s) => s.setAuth)

  const isSignup = mode === 'signup'

  const switchMode = (next) => {
    setMode(next)
    setError('')
    setPassword('')
    setConfirm('')
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!username.trim() || !password.trim()) {
      setError('Please enter username and password.')
      return
    }
    if (isSignup) {
      if (!name.trim()) {
        setError('Please enter your name.')
        return
      }
      if (password.length < 6) {
        setError('Password must be at least 6 characters.')
        return
      }
      if (password !== confirm) {
        setError('Passwords do not match.')
        return
      }
    }
    setError('')
    setLoading(true)
    try {
      const res = isSignup
        ? await signupAPI({
            username: username.trim(),
            password: password.trim(),
            name: name.trim(),
            email: email.trim(),
          })
        : await loginAPI(username.trim(), password.trim())
      setAuth(res.token, res.user)
    } catch (err) {
      setError(
        err.message ||
          (isSignup
            ? 'Sign up failed. Please try again.'
            : 'Login failed. Please check your credentials.')
      )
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

        <h2 className="login-title">
          {isSignup ? 'Create your account' : 'Welcome back'}
        </h2>
        <p className="login-subtitle">
          {isSignup
            ? 'Sign up as a customer to start chatting with us'
            : 'Sign in to access your dashboard'}
        </p>

        {/* Sign In / Sign Up toggle */}
        <div className="login-tabs">
          <button
            type="button"
            className={`login-tab ${!isSignup ? 'login-tab-active' : ''}`}
            onClick={() => switchMode('signin')}
          >
            Sign In
          </button>
          <button
            type="button"
            className={`login-tab ${isSignup ? 'login-tab-active' : ''}`}
            onClick={() => switchMode('signup')}
          >
            Sign Up
          </button>
        </div>

        <form className="login-form" onSubmit={handleSubmit}>
          {isSignup && (
            <>
              <div className="login-field-group">
                <label className="field-label" htmlFor="signup-name">
                  Full name
                </label>
                <div className="login-input-wrap">
                  <Icon name="user" size={16} />
                  <input
                    id="signup-name"
                    className="field login-input"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="e.g. Budi Santoso"
                    autoComplete="name"
                    autoFocus
                  />
                </div>
              </div>

              <div className="login-field-group">
                <label className="field-label" htmlFor="signup-email">
                  Email <span className="login-optional">(optional)</span>
                </label>
                <div className="login-input-wrap">
                  <Icon name="chat" size={16} />
                  <input
                    id="signup-email"
                    className="field login-input"
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="budi@example.com"
                    autoComplete="email"
                  />
                </div>
              </div>
            </>
          )}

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
                placeholder={isSignup ? 'Choose a username' : 'e.g. agent'}
                autoComplete="username"
                autoFocus={!isSignup}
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
                placeholder={isSignup ? 'At least 6 characters' : 'Enter your password'}
                autoComplete={isSignup ? 'new-password' : 'current-password'}
              />
            </div>
          </div>

          {isSignup && (
            <div className="login-field-group">
              <label className="field-label" htmlFor="signup-confirm">
                Confirm password
              </label>
              <div className="login-input-wrap">
                <Icon name="lock" size={16} />
                <input
                  id="signup-confirm"
                  className="field login-input"
                  type="password"
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  placeholder="Re-enter your password"
                  autoComplete="new-password"
                />
              </div>
            </div>
          )}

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
                {isSignup ? 'Creating account…' : 'Signing in…'}
              </>
            ) : isSignup ? (
              'Sign up'
            ) : (
              'Sign in'
            )}
          </button>
        </form>

        <div className="login-footer">
          {isSignup ? (
            <p className="login-switch">
              Already have an account?{' '}
              <button
                type="button"
                className="login-switch-link"
                onClick={() => switchMode('signin')}
              >
                Sign in
              </button>
            </p>
          ) : (
            <p className="login-switch">
              New customer?{' '}
              <button
                type="button"
                className="login-switch-link"
                onClick={() => switchMode('signup')}
              >
                Create an account
              </button>
            </p>
          )}
        </div>
      </div>
    </div>
  )
}
