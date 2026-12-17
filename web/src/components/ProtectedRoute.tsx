import { Link, Navigate, useLocation } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import type { UserRole } from '../types/api'
import { LoadingState } from './ui/States'

interface ProtectedRouteProps {
  children: React.ReactNode
  allowedRoles?: UserRole[]
}

export function ProtectedRoute({ children, allowedRoles }: ProtectedRouteProps) {
  const { user, isAuthenticated, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-12">
        <LoadingState label="Memverifikasi sesi pengguna..." />
      </div>
    )
  }

  if (!isAuthenticated || !user) {
    return <Navigate to="/login" replace state={{ from: location }} />
  }

  if (allowedRoles && !allowedRoles.includes(user.role)) {
    return (
      <div className="mx-auto max-w-xl px-4 py-14">
        <div className="rounded border border-hairline bg-surface p-6 text-center">
          <p className="font-mono text-xs font-medium text-status-errorInk">403 FORBIDDEN</p>
          <h1 className="mt-2 font-serif text-2xl font-semibold text-ink-primary">
            Akses Ditolak
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-ink-secondary">
            Akun Anda dengan peran <span className="font-medium text-ink-primary">{user.role}</span>{' '}
            tidak memiliki izin untuk membuka halaman ini.
          </p>
          <div className="mt-6">
            <Link
              to="/"
              className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-5 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
            >
              Kembali ke Beranda
            </Link>
          </div>
        </div>
      </div>
    )
  }

  return <>{children}</>
}
