import Icon from './components/Icon.jsx'
import CustomerChat from './features/chat/CustomerChat.jsx'
import AgentDashboard from './features/admin/AgentDashboard.jsx'
import LoginPage from './features/auth/LoginPage.jsx'
import useAuthStore from './store/authStore.js'
import './App.css'

export default function App() {
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated)
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)

  if (!isAuthenticated) {
    return <LoginPage />
  }

  const isAgent = user?.role === 'agent'

  return (
    <div className="app-root">
      <nav className="app-nav">
        <div className="app-brand">
          <span className="app-brand-mark">
            <Icon name="chat" size={20} />
          </span>
          <div className="app-brand-text">
            <span className="app-brand-name">Dayantara CS</span>
            <span className="app-brand-tag">
              {isAgent ? 'Agent Portal' : 'Customer Support'}
            </span>
          </div>
        </div>

        <div className="app-user-section">
          <div className="app-user-info">
            <span className="app-user-badge">
              <Icon name={isAgent ? 'agent' : 'user'} size={14} />
              {isAgent ? 'Agent' : 'Customer'}
            </span>
            <span className="app-user-name">{user?.name || user?.username}</span>
          </div>
          <button
            className="btn btn-ghost app-logout-btn"
            onClick={logout}
            title="Sign out"
          >
            <Icon name="logout" size={16} />
            <span>Logout</span>
          </button>
        </div>
      </nav>

      <main className="app-main">
        {isAgent ? <AgentDashboard /> : <CustomerChat />}
      </main>
    </div>
  )
}
