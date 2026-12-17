import { useState, type FormEvent } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { AlertCircle, Eye, EyeOff } from 'lucide-react'
import { ApiError } from '../api/client'
import { useAuth } from '../context/AuthContext'

interface LocationState {
  from?: {
    pathname: string
    search?: string
  }
}

export function LoginPage() {
  const { login, isAuthenticated, user } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const state = location.state as LocationState | null

  const [identifier, setIdentifier] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  if (isAuthenticated && user) {
    const defaultTarget = user.role === 'admin' || user.role === 'dosen' ? '/kelola' : '/'
    const target = state?.from ? `${state.from.pathname}${state.from.search ?? ''}` : defaultTarget
    return <Navigate to={target} replace />
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setErrorMessage(null)

    const trimmedIdentifier = identifier.trim()
    if (!trimmedIdentifier || !password) {
      setErrorMessage('Email, NIM, atau NIDN dan kata sandi wajib diisi.')
      return
    }

    setIsSubmitting(true)
    try {
      const loggedInUser = await login({
        identifier: trimmedIdentifier,
        password,
      })
      const defaultTarget =
        loggedInUser.role === 'admin' || loggedInUser.role === 'dosen' ? '/kelola' : '/'
      const target = state?.from ? `${state.from.pathname}${state.from.search ?? ''}` : defaultTarget
      navigate(target, { replace: true })
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 401) {
          setErrorMessage('Identifier atau kata sandi tidak sesuai.')
        } else if (err.status === 403) {
          setErrorMessage('Akun Anda sedang dinonaktifkan. Hubungi administrator perpustakaan.')
        } else {
          setErrorMessage(err.message)
        }
      } else {
        setErrorMessage('Tidak dapat terhubung ke server. Periksa koneksi Anda dan coba lagi.')
      }
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="mx-auto flex max-w-md flex-col px-4 py-12 sm:py-16">
      <div className="rounded border border-hairline bg-surface p-6 sm:p-8">
        <div className="mb-4 flex items-center gap-3">
          <img
            src="/logo-ti-unirow.png"
            alt="Logo Program Studi Teknik Informatika Universitas PGRI Ronggolawe"
            width={52}
            height={52}
            className="h-[52px] w-[52px] shrink-0 object-contain"
          />
          <div>
            <p className="text-xs font-medium text-accent-primary">
              Teknik Informatika, Unirow
            </p>
            <h1 className="font-serif text-2xl font-semibold text-ink-primary">
              Masuk ke Repotif
            </h1>
          </div>
        </div>
        <p className="mt-1.5 text-sm leading-relaxed text-ink-secondary">
          Gunakan Email kampus, NIM, atau NIDN untuk mengakses pratinjau dokumen, unduhan, dan bookmark.
        </p>

        {errorMessage ? (
          <div
            role="alert"
            className="mt-5 flex items-start gap-2.5 rounded border border-status-errorInk/25 bg-status-errorBg px-3.5 py-3 text-sm text-status-errorInk"
          >
            <AlertCircle aria-hidden="true" className="mt-0.5 h-4 w-4 shrink-0" />
            <span>{errorMessage}</span>
          </div>
        ) : null}

        <form onSubmit={(e) => void handleSubmit(e)} noValidate className="mt-6 space-y-4">
          <div>
            <label
              htmlFor="identifier"
              className="block text-sm font-medium text-ink-primary"
            >
              Email, NIM, atau NIDN
            </label>
            <input
              id="identifier"
              name="identifier"
              type="text"
              autoComplete="username"
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
              placeholder="Contoh: 202110370311001 atau nama@kampus.ac.id"
              required
              className="mt-1.5 block min-h-[44px] w-full rounded border border-hairline bg-surface px-3 py-2 text-sm text-ink-primary placeholder:text-ink-secondary focus:border-accent-primary"
            />
          </div>

          <div>
            <label
              htmlFor="password"
              className="block text-sm font-medium text-ink-primary"
            >
              Kata Sandi
            </label>
            <div className="relative mt-1.5">
              <input
                id="password"
                name="password"
                type={showPassword ? 'text' : 'password'}
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Masukkan kata sandi"
                required
                className="block min-h-[44px] w-full rounded border border-hairline bg-surface py-2 pl-3 pr-12 text-sm text-ink-primary placeholder:text-ink-secondary focus:border-accent-primary"
              />
              <button
                type="button"
                onClick={() => setShowPassword((prev) => !prev)}
                aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
                className="absolute right-0 top-0 inline-flex h-[44px] w-[44px] items-center justify-center text-ink-secondary hover:text-ink-primary"
              >
                {showPassword ? (
                  <EyeOff aria-hidden="true" className="h-4 w-4" />
                ) : (
                  <Eye aria-hidden="true" className="h-4 w-4" />
                )}
              </button>
            </div>
          </div>

          <button
            type="submit"
            disabled={isSubmitting}
            className="mt-2 inline-flex min-h-[44px] w-full items-center justify-center rounded bg-accent-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
          >
            {isSubmitting ? 'Memproses...' : 'Masuk'}
          </button>
        </form>

        <div className="mt-6 border-t border-hairline pt-4 text-sm text-ink-secondary">
          <Link to="/" className="font-medium text-accent-primary hover:underline">
            Kembali ke Beranda
          </Link>
        </div>
      </div>
    </div>
  )
}
