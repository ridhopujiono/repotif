import { useEffect, useRef, useState } from 'react'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { Bookmark, ChevronDown, LogOut, Menu, Settings, User as UserIcon, X } from 'lucide-react'
import { useAuth } from '../../context/AuthContext'
import type { UserRole } from '../../types/api'

const PRIMARY_NAV_ITEMS = [
  { to: '/', label: 'Beranda', end: true },
  { to: '/perpustakaan', label: 'Perpustakaan & Bahan Ajar', end: false },
  { to: '/jurnal', label: 'Jurnal', end: false },
  { to: '/skripsi', label: 'Skripsi', end: false },
  { to: '/unduhan', label: 'Pusat Unduhan', end: false },
] as const

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Admin',
  dosen: 'Dosen',
  mahasiswa: 'Mahasiswa',
}

export function MainLayout() {
  const { user, isAuthenticated, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [profileMenuOpen, setProfileMenuOpen] = useState(false)
  const profileMenuRef = useRef<HTMLDivElement>(null)
  const location = useLocation()
  const navigate = useNavigate()

  useEffect(() => {
    setMobileOpen(false)
    setProfileMenuOpen(false)
  }, [location.pathname])

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setMobileOpen(false)
        setProfileMenuOpen(false)
      }
    }

    const handleClickOutside = (event: MouseEvent) => {
      if (
        profileMenuRef.current &&
        !profileMenuRef.current.contains(event.target as Node)
      ) {
        setProfileMenuOpen(false)
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    document.addEventListener('mousedown', handleClickOutside)
    return () => {
      window.removeEventListener('keydown', handleKeyDown)
      document.removeEventListener('mousedown', handleClickOutside)
    }
  }, [])

  const handleLogout = async () => {
    await logout()
    setProfileMenuOpen(false)
    setMobileOpen(false)
    navigate('/')
  }

  const canManage = user?.role === 'admin' || user?.role === 'dosen'

  return (
    <div className="flex min-h-screen flex-col bg-paper text-ink-primary">
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded focus:bg-accent-primary focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-white"
      >
        Langsung ke konten utama
      </a>

      <header className="sticky top-0 z-40 h-16 border-b border-hairline bg-surface">
        <div className="mx-auto flex h-full max-w-7xl items-center justify-between gap-4 px-4 sm:px-6">
          <Link
            to="/"
            className="flex shrink-0 items-center gap-2.5"
          >
            <img
              src="/logo-ti-unirow.png"
              alt="Logo Program Studi Teknik Informatika Universitas PGRI Ronggolawe"
              width={38}
              height={38}
              className="h-[38px] w-[38px] shrink-0 object-contain"
            />
            <span className="flex flex-col leading-none">
              <span className="font-serif text-xl font-semibold tracking-tight text-ink-primary">
                Repotif
              </span>
              <span className="hidden text-[11px] font-medium text-ink-secondary sm:block">
                Teknik Informatika, Unirow
              </span>
            </span>
          </Link>

          <nav aria-label="Navigasi utama" className="hidden lg:flex lg:items-center lg:gap-1">
            {PRIMARY_NAV_ITEMS.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `inline-flex h-16 items-center border-b-2 px-3 text-sm transition-colors ${
                    isActive
                      ? 'border-accent-primary font-semibold text-accent-primary'
                      : 'border-transparent font-medium text-ink-secondary hover:text-ink-primary'
                  }`
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>

          <div className="hidden lg:flex lg:items-center lg:gap-3">
            {isAuthenticated && user ? (
              <>
                <NavLink
                  to="/bookmark"
                  className={({ isActive }) =>
                    `inline-flex min-h-[44px] items-center gap-1.5 rounded px-3 text-sm font-medium transition-colors ${
                      isActive
                        ? 'bg-subtle text-accent-primary font-semibold'
                        : 'text-ink-secondary hover:bg-subtle hover:text-ink-primary'
                    }`
                  }
                >
                  <Bookmark aria-hidden="true" className="h-4 w-4" />
                  <span>Bookmark</span>
                </NavLink>

                <div ref={profileMenuRef} className="relative">
                  <button
                    type="button"
                    onClick={() => setProfileMenuOpen((prev) => !prev)}
                    aria-expanded={profileMenuOpen}
                    aria-haspopup="menu"
                    className="inline-flex min-h-[44px] items-center gap-2 rounded border border-hairline bg-surface px-3 py-1.5 text-left text-sm transition-colors hover:bg-subtle"
                  >
                    <span className="max-w-[140px] truncate font-medium text-ink-primary">
                      {user.name}
                    </span>
                    <span className="rounded bg-subtle px-1.5 py-0.5 font-mono text-xs text-ink-secondary">
                      {ROLE_LABELS[user.role]}
                    </span>
                    <ChevronDown aria-hidden="true" className="h-4 w-4 text-ink-secondary" />
                  </button>

                  {profileMenuOpen ? (
                    <div
                      role="menu"
                      className="absolute right-0 mt-1.5 w-56 rounded border border-hairline bg-surface py-1 shadow-sm"
                    >
                      <div className="border-b border-hairline px-3.5 py-2">
                        <p className="truncate text-sm font-medium text-ink-primary">{user.name}</p>
                        <p className="truncate font-mono text-xs text-ink-secondary">
                          {user.identifier}
                        </p>
                      </div>

                      {canManage ? (
                        <Link
                          to="/kelola"
                          role="menuitem"
                          className="flex min-h-[44px] items-center gap-2 px-3.5 text-sm text-ink-primary transition-colors hover:bg-subtle"
                        >
                          <Settings aria-hidden="true" className="h-4 w-4 text-ink-secondary" />
                          <span>Dashboard Kelola</span>
                        </Link>
                      ) : null}

                      <Link
                        to="/profil"
                        role="menuitem"
                        className="flex min-h-[44px] items-center gap-2 px-3.5 text-sm text-ink-primary transition-colors hover:bg-subtle"
                      >
                        <UserIcon aria-hidden="true" className="h-4 w-4 text-ink-secondary" />
                        <span>Profil &amp; Ganti Password</span>
                      </Link>

                      <button
                        type="button"
                        role="menuitem"
                        onClick={() => void handleLogout()}
                        className="flex min-h-[44px] w-full items-center gap-2 px-3.5 text-left text-sm text-status-errorInk transition-colors hover:bg-status-errorBg"
                      >
                        <LogOut aria-hidden="true" className="h-4 w-4" />
                        <span>Keluar</span>
                      </button>
                    </div>
                  ) : null}
                </div>
              </>
            ) : (
              <Link
                to="/login"
                className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
              >
                Masuk
              </Link>
            )}
          </div>

          <button
            type="button"
            onClick={() => setMobileOpen((prev) => !prev)}
            aria-expanded={mobileOpen}
            aria-controls="mobile-nav-drawer"
            className="inline-flex min-h-[44px] items-center gap-2 rounded border border-hairline bg-surface px-3 text-sm font-medium text-ink-primary transition-colors hover:bg-subtle lg:hidden"
          >
            {mobileOpen ? (
              <X aria-hidden="true" className="h-5 w-5" />
            ) : (
              <Menu aria-hidden="true" className="h-5 w-5" />
            )}
            <span>Menu</span>
          </button>
        </div>
      </header>

      {mobileOpen ? (
        <div
          id="mobile-nav-drawer"
          className="border-b border-hairline bg-surface px-4 py-3 lg:hidden"
        >
          <nav aria-label="Navigasi mobile" className="flex flex-col gap-1">
            {PRIMARY_NAV_ITEMS.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `flex min-h-[44px] items-center rounded px-3 text-sm transition-colors ${
                    isActive
                      ? 'bg-subtle font-semibold text-accent-primary'
                      : 'font-medium text-ink-primary hover:bg-subtle'
                  }`
                }
              >
                {item.label}
              </NavLink>
            ))}

            <div className="my-2 border-t border-hairline" />

            {isAuthenticated && user ? (
              <>
                <div className="px-3 py-1.5">
                  <p className="text-sm font-medium text-ink-primary">{user.name}</p>
                  <p className="font-mono text-xs text-ink-secondary">
                    {ROLE_LABELS[user.role]} ({user.identifier})
                  </p>
                </div>

                <NavLink
                  to="/bookmark"
                  className={({ isActive }) =>
                    `flex min-h-[44px] items-center gap-2 rounded px-3 text-sm transition-colors ${
                      isActive
                        ? 'bg-subtle font-semibold text-accent-primary'
                        : 'font-medium text-ink-primary hover:bg-subtle'
                    }`
                  }
                >
                  <Bookmark aria-hidden="true" className="h-4 w-4" />
                  <span>Bookmark</span>
                </NavLink>

                {canManage ? (
                  <NavLink
                    to="/kelola"
                    className={({ isActive }) =>
                      `flex min-h-[44px] items-center gap-2 rounded px-3 text-sm transition-colors ${
                        isActive
                          ? 'bg-subtle font-semibold text-accent-primary'
                          : 'font-medium text-ink-primary hover:bg-subtle'
                      }`
                    }
                  >
                    <Settings aria-hidden="true" className="h-4 w-4" />
                    <span>Dashboard Kelola</span>
                  </NavLink>
                ) : null}

                <NavLink
                  to="/profil"
                  className={({ isActive }) =>
                    `flex min-h-[44px] items-center gap-2 rounded px-3 text-sm transition-colors ${
                      isActive
                        ? 'bg-subtle font-semibold text-accent-primary'
                        : 'font-medium text-ink-primary hover:bg-subtle'
                    }`
                  }
                >
                  <UserIcon aria-hidden="true" className="h-4 w-4" />
                  <span>Profil &amp; Ganti Password</span>
                </NavLink>

                <button
                  type="button"
                  onClick={() => void handleLogout()}
                  className="flex min-h-[44px] w-full items-center gap-2 rounded px-3 text-left text-sm font-medium text-status-errorInk transition-colors hover:bg-status-errorBg"
                >
                  <LogOut aria-hidden="true" className="h-4 w-4" />
                  <span>Keluar</span>
                </button>
              </>
            ) : (
              <Link
                to="/login"
                className="flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
              >
                Masuk
              </Link>
            )}
          </nav>
        </div>
      ) : null}

      <main id="main-content" className="flex-1">
        <Outlet />
      </main>

      <footer className="border-t border-hairline bg-surface">
        <div className="mx-auto flex max-w-7xl flex-col gap-3 px-4 py-6 text-sm text-ink-secondary sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <div className="flex items-center gap-2.5">
            <img
              src="/logo-ti-unirow.png"
              alt=""
              width={24}
              height={24}
              className="h-6 w-6 shrink-0 object-contain"
            />
            <div>
              <span className="font-serif font-semibold text-ink-primary">Repotif</span>
              <span className="ml-2">
                Program Studi Teknik Informatika, Universitas PGRI Ronggolawe
              </span>
            </div>
          </div>
          <nav aria-label="Tautan footer" className="flex flex-wrap gap-x-5 gap-y-2">
            <Link to="/perpustakaan" className="hover:text-ink-primary">
              Perpustakaan
            </Link>
            <Link to="/jurnal" className="hover:text-ink-primary">
              Jurnal
            </Link>
            <Link to="/skripsi" className="hover:text-ink-primary">
              Skripsi
            </Link>
            <Link to="/unduhan" className="hover:text-ink-primary">
              Pusat Unduhan
            </Link>
          </nav>
        </div>
      </footer>
    </div>
  )
}
