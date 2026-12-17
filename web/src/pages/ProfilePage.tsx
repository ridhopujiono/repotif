import { useState, type FormEvent } from 'react'
import { AlertCircle, CheckCircle2 } from 'lucide-react'
import { changePasswordApi } from '../api/auth'
import { ApiError } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { UserRole } from '../types/api'

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Administrator',
  dosen: 'Dosen',
  mahasiswa: 'Mahasiswa',
}

export function ProfilePage() {
  const { user } = useAuth()

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [successMessage, setSuccessMessage] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  if (!user) {
    return null
  }

  const handlePasswordSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setErrorMessage(null)
    setSuccessMessage(null)

    if (!currentPassword || !newPassword || !confirmPassword) {
      setErrorMessage('Seluruh kolom kata sandi wajib diisi.')
      return
    }

    if (newPassword.length < 8) {
      setErrorMessage('Kata sandi baru minimal 8 karakter.')
      return
    }

    if (newPassword !== confirmPassword) {
      setErrorMessage('Konfirmasi kata sandi baru tidak cocok.')
      return
    }

    setIsSubmitting(true)
    try {
      const res = await changePasswordApi({
        current_password: currentPassword,
        new_password: newPassword,
      })
      setSuccessMessage(res.message || 'Kata sandi berhasil diperbarui.')
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message)
      } else {
        setErrorMessage('Gagal memperbarui kata sandi. Silakan coba lagi.')
      }
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6 sm:py-10">
      <h1 className="font-serif text-2xl font-semibold text-ink-primary sm:text-3xl">
        Profil Pengguna &amp; Keamanan Akun
      </h1>
      <p className="mt-1.5 text-sm text-ink-secondary">
        Informasi akun aktif dan pengaturan kata sandi Anda pada portal Repotif.
      </p>

      <div className="mt-8 grid gap-6 lg:grid-cols-12">
        <section
          aria-labelledby="profile-info-heading"
          className="rounded border border-hairline bg-surface p-6 lg:col-span-5"
        >
          <h2 id="profile-info-heading" className="font-serif text-lg font-semibold text-ink-primary">
            Identitas Akun
          </h2>

          <dl className="mt-4 divide-y divide-hairline text-sm">
            <div className="py-3">
              <dt className="text-ink-secondary">Nama Lengkap</dt>
              <dd className="mt-0.5 font-medium text-ink-primary">{user.name}</dd>
            </div>
            <div className="py-3">
              <dt className="text-ink-secondary">NIM / NIDN / ID</dt>
              <dd className="mt-0.5 font-mono text-ink-primary tabular-nums">{user.identifier}</dd>
            </div>
            <div className="py-3">
              <dt className="text-ink-secondary">Email</dt>
              <dd className="mt-0.5 break-all text-ink-primary">{user.email}</dd>
            </div>
            <div className="py-3">
              <dt className="text-ink-secondary">Peran Aktif</dt>
              <dd className="mt-0.5 font-medium text-accent-primary">{ROLE_LABELS[user.role]}</dd>
            </div>
          </dl>
        </section>

        <section
          aria-labelledby="change-password-heading"
          className="rounded border border-hairline bg-surface p-6 lg:col-span-7"
        >
          <h2
            id="change-password-heading"
            className="font-serif text-lg font-semibold text-ink-primary"
          >
            Ganti Kata Sandi
          </h2>
          <p className="mt-1 text-sm text-ink-secondary">
            Gunakan kata sandi minimal 8 karakter yang berbeda dari kata sandi sebelumnya.
          </p>

          {errorMessage ? (
            <div
              role="alert"
              className="mt-4 flex items-start gap-2.5 rounded border border-status-errorInk/25 bg-status-errorBg px-3.5 py-3 text-sm text-status-errorInk"
            >
              <AlertCircle aria-hidden="true" className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{errorMessage}</span>
            </div>
          ) : null}

          {successMessage ? (
            <div
              role="status"
              className="mt-4 flex items-start gap-2.5 rounded border border-accent-primary/30 bg-[#ECFDF5] px-3.5 py-3 text-sm text-accent-primary"
            >
              <CheckCircle2 aria-hidden="true" className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{successMessage}</span>
            </div>
          ) : null}

          <form onSubmit={(e) => void handlePasswordSubmit(e)} noValidate className="mt-5 space-y-4">
            <div>
              <label
                htmlFor="current_password"
                className="block text-sm font-medium text-ink-primary"
              >
                Kata Sandi Saat Ini
              </label>
              <input
                id="current_password"
                type="password"
                autoComplete="current-password"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
                required
                className="mt-1.5 block min-h-[44px] w-full rounded border border-hairline bg-surface px-3 py-2 text-sm text-ink-primary focus:border-accent-primary"
              />
            </div>

            <div>
              <label
                htmlFor="new_password"
                className="block text-sm font-medium text-ink-primary"
              >
                Kata Sandi Baru
              </label>
              <input
                id="new_password"
                type="password"
                autoComplete="new-password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                required
                className="mt-1.5 block min-h-[44px] w-full rounded border border-hairline bg-surface px-3 py-2 text-sm text-ink-primary focus:border-accent-primary"
              />
            </div>

            <div>
              <label
                htmlFor="confirm_password"
                className="block text-sm font-medium text-ink-primary"
              >
                Konfirmasi Kata Sandi Baru
              </label>
              <input
                id="confirm_password"
                type="password"
                autoComplete="new-password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                required
                className="mt-1.5 block min-h-[44px] w-full rounded border border-hairline bg-surface px-3 py-2 text-sm text-ink-primary focus:border-accent-primary"
              />
            </div>

            <div className="pt-1">
              <button
                type="submit"
                disabled={isSubmitting}
                className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-5 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
              >
                {isSubmitting ? 'Menyimpan...' : 'Simpan Kata Sandi Baru'}
              </button>
            </div>
          </form>
        </section>
      </div>
    </div>
  )
}
