import Icon from './components/Icon.jsx'
import Logo from './components/Logo.jsx'
import CustomerChat from './features/chat/CustomerChat.jsx'
import AgentDashboard from './features/admin/AgentDashboard.jsx'
import AdminDashboard from './features/admin/AdminDashboard.jsx'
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

  const role = user?.role || 'customer'
  const isStaff = role === 'agent' || role === 'admin'
  const roleLabel = role === 'admin' ? 'Super Admin' : role === 'agent' ? 'Agent CS' : 'Customer'

  return (
    <div className="app-root">
      <nav className="app-nav">
        <div className="app-brand">
          <Logo variant="full" size={32} />
        </div>

        <div className="app-user-section">
          <div className="app-user-info">
            <span className="app-user-badge">
              <Icon name={isStaff ? 'agent' : 'user'} size={14} />
              {roleLabel}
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
        {role === 'admin' ? (
          <AdminDashboard />
        ) : role === 'agent' ? (
          <AgentDashboard />
        ) : (
          <CustomerChat />
        )}
      </main>
    </div>
  )
}
