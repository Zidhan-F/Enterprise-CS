import { useState, useEffect } from 'react'
import Icon from '../../components/Icon.jsx'
import Logo from '../../components/Logo.jsx'
import useAuthStore from '../../store/authStore.js'
import { loginAPI, signupAPI, googleAuthAPI } from '../../lib/api.js'
import './LoginPage.css'

export default function LoginPage() {
  const [mode, setMode] = useState('signin') // 'signin' | 'signup'
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const [rememberMe, setRememberMe] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const setAuth = useAuthStore((s) => s.setAuth)

  useEffect(() => {
    const savedRemember = localStorage.getItem('daychat_remember_me') === 'true'
    const savedUsername = localStorage.getItem('daychat_remember_username') || ''
    if (savedRemember && savedUsername) {
      setUsername(savedUsername)
      setRememberMe(true)
    }

    if (window.google?.accounts?.id) {
      window.google.accounts.id.initialize({
        client_id: import.meta.env.VITE_GOOGLE_CLIENT_ID || 'google-client-id',
        callback: async (response) => {
          if (response.credential) {
            setLoading(true)
            try {
              const res = await googleAuthAPI({ credential: response.credential })
              setAuth(res.token, res.user)
            } catch (err) {
              setError(err.message || 'Google sign-in failed.')
            } finally {
              setLoading(false)
            }
          }
        },
      })
    }
  }, [setAuth])

  const isSignup = mode === 'signup'

  const switchMode = (next) => {
    setMode(next)
    setError('')
    setName('')
    setEmail('')
    setUsername('')
    setPassword('')
    setConfirm('')
    setShowPassword(false)
    setShowConfirm(false)
  }

  const [showGoogleModal, setShowGoogleModal] = useState(false)
  const [googleEmail, setGoogleEmail] = useState('zidanmuhammad759@gmail.com')
  const [googleName, setGoogleName] = useState('Zidhan Fadillah')
  const [useOtherAccount, setUseOtherAccount] = useState(false)

  const directGoogleLogin = async (customEmail, customName) => {
    const emailToUse = customEmail || 'zidanmuhammad759@gmail.com'
    const nameToUse = customName || 'Zidhan Fadillah'

    setLoading(true)
    setShowGoogleModal(false)
    setError('')
    try {
      const res = await googleAuthAPI({
        email: emailToUse.trim(),
        name: nameToUse.trim(),
        googleId: 'google_' + Date.now(),
      })
      setAuth(res.token, res.user)
    } catch (err) {
      setError(err.message || 'Gagal terhubung dengan akun Google.')
    } finally {
      setLoading(false)
    }
  }

  const handleGoogleSignIn = () => {
    setError('')
    setUseOtherAccount(false)

    const googleClientId = import.meta.env.VITE_GOOGLE_CLIENT_ID

    // If a Google Client ID is configured, trigger Google's real OAuth Token Client popup!
    if (googleClientId && window.google?.accounts?.oauth2) {
      try {
        const client = window.google.accounts.oauth2.initTokenClient({
          client_id: googleClientId,
          scope: 'email profile openid',
          callback: async (tokenResponse) => {
            if (tokenResponse.access_token) {
              setLoading(true)
              try {
                const userInfoRes = await fetch('https://www.googleapis.com/oauth2/v3/userinfo', {
                  headers: { Authorization: `Bearer ${tokenResponse.access_token}` },
                })
                const googleUser = await userInfoRes.json()
                const res = await googleAuthAPI({
                  email: googleUser.email,
                  name: googleUser.name,
                  googleId: googleUser.sub,
                })
                setAuth(res.token, res.user)
              } catch (err) {
                setError('Gagal mengambil profil dari Google.')
              } finally {
                setLoading(false)
              }
            }
          },
        })
        client.requestAccessToken()
        return
      } catch (err) {
        console.warn('Google OAuth error, using fallback modal:', err)
      }
    }

    // Fallback: Open "Pilih akun" modal window
    setShowGoogleModal(true)
  }

  const handleConfirmGoogleAuth = async (e) => {
    if (e && e.preventDefault) e.preventDefault()
    await directGoogleLogin(googleEmail, googleName)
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

    if (!isSignup) {
      if (rememberMe) {
        localStorage.setItem('daychat_remember_me', 'true')
        localStorage.setItem('daychat_remember_username', username.trim())
      } else {
        localStorage.removeItem('daychat_remember_me')
        localStorage.removeItem('daychat_remember_username')
      }
    }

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
        <div className="login-brand-wrapper">
          <Logo variant="full" size={44} showTagline={true} />
        </div>

        <h2 className="login-title">
          {isSignup ? 'Create your account' : 'Welcome back'}
        </h2>
        <p className="login-subtitle">
          {isSignup
            ? 'Sign up as a customer to start chatting with us'
            : 'Sign in to access your dashboard'}
        </p>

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
                    placeholder="e.g. Customer"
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
                    placeholder="customer@example.com"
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
                placeholder="e.g. customer"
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
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder={isSignup ? 'At least 6 characters' : 'Enter your password'}
                autoComplete={isSignup ? 'new-password' : 'current-password'}
              />
              <button
                type="button"
                className="login-toggle-password"
                onClick={() => setShowPassword(!showPassword)}
                title={showPassword ? 'Hide password' : 'Show password'}
                aria-label={showPassword ? 'Hide password' : 'Show password'}
              >
                <Icon name={showPassword ? 'eyeOff' : 'eye'} size={18} />
              </button>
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
                  type={showConfirm ? 'text' : 'password'}
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  placeholder="Re-enter your password"
                  autoComplete="new-password"
                />
                <button
                  type="button"
                  className="login-toggle-password"
                  onClick={() => setShowConfirm(!showConfirm)}
                  title={showConfirm ? 'Hide password' : 'Show password'}
                  aria-label={showConfirm ? 'Hide password' : 'Show password'}
                >
                  <Icon name={showConfirm ? 'eyeOff' : 'eye'} size={18} />
                </button>
              </div>
            </div>
          )}

          {!isSignup && (
            <div className="login-options-row">
              <label className="login-remember-me">
                <input
                  type="checkbox"
                  checked={rememberMe}
                  onChange={(e) => setRememberMe(e.target.checked)}
                />
                <span>Remember me</span>
              </label>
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

          <div className="login-divider">
            <span>atau</span>
          </div>

          <button
            type="button"
            className="btn login-google-btn"
            onClick={handleGoogleSignIn}
            disabled={loading}
          >
            <Icon name="google" size={18} />
            <span>Lanjutkan dengan Google</span>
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

      {/* Authentic Google Account Chooser Modal (Pilih Akun) */}
      {showGoogleModal && (
        <div className="google-chooser-overlay" onClick={() => setShowGoogleModal(false)}>
          <div className="google-chooser-card" onClick={(e) => e.stopPropagation()}>
            {/* Header */}
            <div className="google-chooser-header">
              <div className="google-chooser-brand">
                <Icon name="google" size={20} />
                <span>Login dengan Google</span>
              </div>
              <button
                type="button"
                className="google-chooser-close"
                onClick={() => setShowGoogleModal(false)}
                title="Tutup"
              >
                ✕
              </button>
            </div>

            {/* Title & Subtitle */}
            <div className="google-chooser-body">
              <h2 className="google-chooser-title">Pilih akun</h2>
              <p className="google-chooser-sub">
                Lanjutkan ke <span className="google-chooser-link">dayantra-cs.app</span>
              </p>

              {/* Account Item 1 */}
              <div
                className="google-account-item"
                onClick={handleConfirmGoogleAuth}
              >
                <div className="google-account-avatar">
                  <span>Z</span>
                </div>
                <div className="google-account-info">
                  <div className="google-account-name">{googleName || 'Zidhan Fadillah'}</div>
                  <div className="google-account-email">{googleEmail || 'zidanmuhammad759@gmail.com'}</div>
                </div>
              </div>

              <div className="google-chooser-divider" />

              {/* Use Another Account */}
              {!useOtherAccount ? (
                <div
                  className="google-account-item google-other-item"
                  onClick={() => setUseOtherAccount(true)}
                >
                  <div className="google-other-icon">
                    <Icon name="user" size={18} />
                  </div>
                  <span className="google-other-text">Gunakan akun lain</span>
                </div>
              ) : (
                <form onSubmit={handleConfirmGoogleAuth} className="google-other-form">
                  <input
                    type="email"
                    className="google-other-input"
                    placeholder="Masukan email Google lain..."
                    value={googleEmail}
                    onChange={(e) => {
                      setGoogleEmail(e.target.value)
                      setGoogleName(e.target.value.split('@')[0])
                    }}
                    required
                    autoFocus
                  />
                  <button type="submit" className="btn btn-primary google-other-submit">
                    Lanjutkan
                  </button>
                </form>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
