import { Link, NavLink, Outlet } from 'react-router-dom'

import { useAuth } from '../context/useAuth'

export function AppLayout() {
  const { user, logout } = useAuth()

  return (
    <div className="app-shell">
      <header className="topbar">
        <Link className="brand" to="/dashboard">
          SoloPanel
        </Link>
        <div className="topbar-meta">
          <span>{user?.email ?? 'admin'}</span>
          <button className="button button-ghost" type="button" onClick={logout}>
            Logout
          </button>
        </div>
      </header>

      <div className="app-content">
        <nav className="sidebar">
          <NavLink
            to="/dashboard"
            className={({ isActive }) => (isActive ? 'nav-link nav-link-active' : 'nav-link')}
          >
            Dashboard
          </NavLink>
        </nav>

        <main className="panel">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
