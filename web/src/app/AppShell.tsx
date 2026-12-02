import { Clock, LogOut, Menu, ScanLine, Search, X } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { Link, Navigate, NavLink, Outlet, useNavigate } from 'react-router'
import { Brand } from '../components/Brand'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { Modal } from '../components/Modal'
import { api } from '../lib/api'
import { formatClock, initials } from '../lib/format'
import { can, type User } from '../lib/types'
import { useAuth } from './AuthProvider'
import { menu } from './menu'

export function AppShell() {
  const { user, setUser } = useAuth()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [leaving, setLeaving] = useState(false)

  if (!user) return <Navigate to="/login" replace />

  async function logout() {
    await api('POST', '/logout')
    setUser(null)
  }

  function askLogout() {
    setDrawerOpen(false)
    setLeaving(true)
  }

  return (
    <div className="min-h-dvh lg:pl-[260px]">
      <aside className="fixed inset-y-0 left-0 hidden w-[260px] bg-navy lg:block">
        <Sidebar user={user} onLogout={askLogout} />
      </aside>
      <header className="sticky top-0 z-10 flex h-16 items-center gap-3 border-b border-line bg-surface px-4 lg:px-8">
        <button
          type="button"
          aria-label="Buka menu"
          onClick={() => setDrawerOpen(true)}
          className="grid size-11 shrink-0 place-items-center rounded-lg lg:hidden"
        >
          <Menu size={20} strokeWidth={1.75} aria-hidden />
        </button>
        {can(user, 'visitor:view') && <VisitorSearch />}
        <LiveClock />
        {can(user, 'scan:create') && (
          <Link
            to="/scan"
            aria-label="Pindai Identitas"
            className="inline-flex h-11 shrink-0 items-center gap-2 rounded-lg bg-primary px-4 font-semibold text-white hover:bg-primary-hover lg:h-10"
          >
            <ScanLine size={20} strokeWidth={1.75} aria-hidden />
            <span className="hidden md:inline">Pindai Identitas</span>
          </Link>
        )}
      </header>
      <main className="mx-auto max-w-[1440px] p-4 lg:p-8">
        <Outlet />
      </main>
      {drawerOpen && (
        <Modal label="Menu" onClose={() => setDrawerOpen(false)} className="m-0 h-dvh max-h-none w-[260px] bg-navy">
          <button
            type="button"
            aria-label="Tutup menu"
            onClick={() => setDrawerOpen(false)}
            className="absolute top-4 right-2 grid size-11 place-items-center rounded-lg text-white"
          >
            <X size={20} strokeWidth={1.75} aria-hidden />
          </button>
          <Sidebar user={user} onLogout={askLogout} onNavigate={() => setDrawerOpen(false)} />
        </Modal>
      )}
      {leaving && (
        <ConfirmDialog
          title="Keluar dari Aplikasi?"
          message={`Sesi kerja ${user.name} sebagai ${user.role} akan diakhiri.`}
          confirmLabel="Ya, Keluar"
          onConfirm={logout}
          onClose={() => setLeaving(false)}
        />
      )}
    </div>
  )
}

function VisitorSearch() {
  const navigate = useNavigate()

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const query = new FormData(event.currentTarget).get('query')
    navigate('/tamu', { state: { query } })
    event.currentTarget.reset()
  }

  return (
    <form
      role="search"
      onSubmit={submit}
      className="flex h-11 min-w-0 max-w-md flex-1 items-center gap-2 rounded-lg border border-line px-3 focus-within:ring-2 focus-within:ring-primary lg:h-10"
    >
      <Search size={20} strokeWidth={1.75} className="shrink-0" aria-hidden />
      <input
        name="query"
        aria-label="Cari tamu"
        autoComplete="off"
        placeholder="Cari NIK, nama, atau perusahaan"
        className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-muted"
      />
    </form>
  )
}

type SidebarProps = { user: User; onLogout: () => void; onNavigate?: () => void }

function Sidebar({ user, onLogout, onNavigate }: SidebarProps) {
  return (
    <div className="flex h-full flex-col overflow-y-auto p-4">
      <div className="px-1 py-2 pr-10 lg:pr-1">
        <Brand />
      </div>
      <nav aria-label="Menu utama" className="mt-8 mb-4 space-y-1">
        {menu
          .filter((item) => can(user, item.permission))
          .map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              end
              onClick={onNavigate}
              className={({ isActive }) =>
                `flex h-12 items-center gap-3 rounded-lg px-4 font-medium ${isActive ? 'bg-accent text-white' : 'text-nav-text hover:bg-navy-soft'}`
              }
            >
              <Icon size={20} strokeWidth={1.75} aria-hidden />
              {label}
            </NavLink>
          ))}
      </nav>
      <div className="mt-auto border-t border-white/10 pt-4">
        <div className="flex items-center gap-3 px-1">
          <span
            aria-hidden
            className="grid size-9 shrink-0 place-items-center rounded-full bg-accent font-bold text-white"
          >
            {initials(user.name)}
          </span>
          <div className="min-w-0">
            <p className="truncate font-semibold text-white">{user.name}</p>
            <p className="truncate text-xs text-nav-text">{user.role}</p>
          </div>
        </div>
        <button
          type="button"
          onClick={onLogout}
          className="mt-3 flex h-11 w-full items-center gap-3 rounded-lg px-3 text-nav-text hover:bg-navy-soft"
        >
          <LogOut size={20} strokeWidth={1.75} aria-hidden />
          Keluar
        </button>
      </div>
    </div>
  )
}

function LiveClock() {
  const [now, setNow] = useState(() => new Date())

  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), 1000)
    return () => clearInterval(timer)
  }, [])

  return (
    <time
      dateTime={now.toISOString()}
      className="ml-auto hidden items-center gap-2 rounded-full bg-info-soft px-4 py-2 text-xs font-semibold whitespace-nowrap text-primary md:flex"
    >
      <Clock size={16} strokeWidth={1.75} aria-hidden />
      {formatClock(now)}
    </time>
  )
}
