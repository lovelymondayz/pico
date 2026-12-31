import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { LogOut } from 'lucide-react'
import { useAuthStore } from '../stores/auth'
import Mark from './Mark'

/** Frame for the pages behind the login. */
export default function Layout({ children }: { children: ReactNode }) {
  const { user, logout } = useAuthStore()
  const { pathname } = useLocation()

  const links = [
    { to: '/dashboard', label: 'Events', active: pathname.startsWith('/dashboard') || pathname.startsWith('/events') },
    ...(user?.role === 'admin' ? [{ to: '/admin', label: 'Admin', active: pathname.startsWith('/admin') }] : []),
  ]

  return (
    <div className="min-h-full">
      <header className="border-b border-border bg-surface">
        <div className="mx-auto flex max-w-6xl items-center gap-1 px-4 py-2 md:px-8">
          <Link to="/" className="mr-2 flex min-h-11 items-center gap-2 text-lg font-semibold sm:mr-6">
            <Mark size={28} /> Pico
          </Link>
          <nav aria-label="Main" className="flex flex-1 gap-1">
            {links.map(({ to, label, active }) => (
              <Link
                key={to}
                to={to}
                aria-current={active ? 'page' : undefined}
                className={`flex min-h-11 items-center rounded-md px-3 transition-colors duration-fast ${
                  active ? 'bg-primary-subtle font-semibold text-primary' : 'text-text-muted hover:bg-surface-alt hover:text-text'
                }`}
              >
                {label}
              </Link>
            ))}
          </nav>
          <span className="hidden max-w-xs truncate px-2 text-sm text-text-muted sm:block">{user?.name}</span>
          <button onClick={logout} aria-label="Sign out" className="icon-btn text-text-muted hover:bg-surface-alt hover:text-text">
            <LogOut size={20} strokeWidth={1.5} aria-hidden="true" />
          </button>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6 md:px-8 md:py-10">{children}</main>
    </div>
  )
}
