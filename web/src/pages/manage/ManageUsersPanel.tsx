import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Pencil, Plus } from 'lucide-react'
import { adminApi } from '../../api/admin'
import { masterApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { Pagination } from '../../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import type { User, UserRole } from '../../types/api'

export function ManageUsersPanel() {
  const queryClient = useQueryClient()
  const [roleFilter, setRoleFilter] = useState<'' | UserRole>('')
  const [q, setQ] = useState('')
  const [page, setPage] = useState(1)

  const [userModal, setUserModal] = useState(false)
  const [editing, setEditing] = useState<User | null>(null)
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [identifier, setIdentifier] = useState('')
  const [role, setRole] = useState<UserRole>('mahasiswa')
  const [prodiId, setProdiId] = useState('')
  const [password, setPassword] = useState('')
  const [formErr, setFormErr] = useState<string | null>(null)

  const [resetModalUser, setResetModalUser] = useState<User | null>(null)
  const [newPassword, setNewPassword] = useState('')
  const [resetErr, setResetErr] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['manage-users', { roleFilter, q, page }],
    queryFn: () =>
      adminApi.listUsers({
        role: roleFilter || undefined,
        q: q || undefined,
        page,
        per_page: 20,
      }),
  })

  const openCreate = () => {
    setEditing(null)
    setName('')
    setEmail('')
    setIdentifier('')
    setRole('mahasiswa')
    setProdiId('')
    setPassword('')
    setFormErr(null)
    setUserModal(true)
  }

  const openEdit = (u: User) => {
    setEditing(u)
    setName(u.name)
    setEmail(u.email)
    setIdentifier(u.identifier)
    setRole(u.role)
    setProdiId(u.prodi_id ?? '')
    setPassword('')
    setFormErr(null)
    setUserModal(true)
  }

  const saveUserMutation = useMutation({
    mutationFn: () => {
      if (editing) {
        return adminApi.updateUser(editing.id, {
          name: name.trim(),
          email: email.trim(),
          identifier: identifier.trim(),
          role,
          prodi_id: prodiId || null,
        })
      }
      return adminApi.createUser({
        name: name.trim(),
        email: email.trim(),
        identifier: identifier.trim(),
        password,
        role,
        prodi_id: prodiId || null,
        is_active: true,
      })
    },
    onSuccess: () => {
      setUserModal(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-users'] })
    },
    onError: (err) => setFormErr(err instanceof Error ? err.message : 'Gagal menyimpan pengguna.'),
  })

  const toggleStatusMutation = useMutation({
    mutationFn: ({ id, nextActive }: { id: string; nextActive: boolean }) =>
      adminApi.updateUserStatus(id, nextActive),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-users'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Gagal mengubah status pengguna.')
    },
  })

  const resetPwdMutation = useMutation({
    mutationFn: () => {
      if (!resetModalUser) throw new Error('Pengguna tidak dipilih.')
      return adminApi.resetUserPassword(resetModalUser.id, newPassword)
    },
    onSuccess: () => {
      setResetModalUser(null)
      setNewPassword('')
    },
    onError: (err) => setResetErr(err instanceof Error ? err.message : 'Gagal mereset password.'),
  })

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif text-xl font-semibold text-ink-primary">Manajemen Pengguna</h2>
          <p className="text-sm text-ink-secondary">
            Buat akun Mahasiswa, Dosen, atau Admin, ubah peran, aktifkan/nonaktifkan, dan reset
            password.
          </p>
        </div>

        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
        >
          <Plus aria-hidden="true" className="h-4 w-4" />
          <span>Tambah Pengguna</span>
        </button>
      </div>

      <div className="mt-4 flex flex-wrap gap-3">
        <div className="flex-1 min-w-[220px]">
          <label htmlFor="usr-search" className="sr-only">
            Cari pengguna
          </label>
          <input
            id="usr-search"
            type="search"
            value={q}
            onChange={(e) => {
              setQ(e.target.value)
              setPage(1)
            }}
            placeholder="Cari nama, email, atau NIM/NIDN..."
            className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
          />
        </div>
        <div>
          <label htmlFor="usr-role" className="sr-only">
            Filter role
          </label>
          <select
            id="usr-role"
            value={roleFilter}
            onChange={(e) => {
              setRoleFilter(e.target.value as '' | UserRole)
              setPage(1)
            }}
            className="min-h-[44px] rounded border border-hairline bg-surface px-3 text-sm"
          >
            <option value="">Semua Role</option>
            <option value="mahasiswa">Mahasiswa</option>
            <option value="dosen">Dosen</option>
            <option value="admin">Admin</option>
          </select>
        </div>
      </div>

      <div className="mt-4">
        {actionError ? (
          <div
            role="alert"
            className="mb-4 rounded border border-status-errorInk/30 bg-status-errorBg px-4 py-3 text-sm text-status-errorInk"
          >
            {actionError}
          </div>
        ) : null}
        {isLoading ? (
          <LoadingState label="Memuat daftar pengguna..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat daftar pengguna.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Tidak ada pengguna ditemukan"
            description="Coba ubah kata kunci pencarian atau filter role."
          />
        ) : (
          <>
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Nama &amp; Email
                    </th>
                    <th scope="col" className="px-4 py-3">
                      NIM / NIDN
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Role &amp; Status
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {data.data.map((u) => (
                    <tr key={u.id} className="hover:bg-subtle/40">
                      <td className="px-4 py-3 align-top">
                        <p className="font-medium text-ink-primary">{u.name}</p>
                        <p className="text-xs text-ink-secondary">{u.email}</p>
                      </td>
                      <td className="px-4 py-3 align-top font-mono text-xs text-ink-primary">
                        {u.identifier}
                      </td>
                      <td className="px-4 py-3 align-top">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <Badge variant="neutral">{u.role}</Badge>
                          <Badge variant={u.is_active ? 'ebook' : 'error'}>
                            {u.is_active ? 'Aktif' : 'Nonaktif'}
                          </Badge>
                        </div>
                      </td>
                      <td className="px-4 py-3 text-right align-top">
                        <div className="flex flex-wrap justify-end gap-1.5">
                          <button
                            type="button"
                            onClick={() => openEdit(u)}
                            aria-label={`Edit pengguna ${u.name}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium hover:bg-subtle"
                          >
                            <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Edit</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              setResetModalUser(u)
                              setNewPassword('')
                              setResetErr(null)
                            }}
                            aria-label={`Reset password ${u.name}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium hover:bg-subtle"
                          >
                            <KeyRound aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Reset</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              setActionError(null)
                              toggleStatusMutation.mutate({
                                id: u.id,
                                nextActive: !u.is_active,
                              })
                            }}
                            aria-label={`${u.is_active ? 'Nonaktifkan' : 'Aktifkan'} ${u.name}`}
                            className={`inline-flex min-h-[44px] items-center rounded border px-3 text-xs font-medium ${
                              u.is_active
                                ? 'border-status-errorInk/30 text-status-errorInk hover:bg-status-errorBg'
                                : 'border-accent-primary/40 text-accent-primary hover:bg-subtle'
                            }`}
                          >
                            {u.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <Pagination meta={data.meta} onPageChange={setPage} className="mt-4" />
          </>
        )}
      </div>

      {/* Create / Edit User Modal */}
      <Modal
        open={userModal}
        onClose={() => setUserModal(false)}
        title={editing ? 'Edit Pengguna' : 'Tambah Pengguna Baru'}
      >
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            setFormErr(null)
            saveUserMutation.mutate()
          }}
          className="space-y-4"
        >
          {formErr ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {formErr}
            </div>
          ) : null}

          <div>
            <label htmlFor="m-usr-name" className="mb-1 block text-xs font-medium text-ink-secondary">
              Nama Lengkap
            </label>
            <input
              id="m-usr-name"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>

          <div>
            <label htmlFor="m-usr-email" className="mb-1 block text-xs font-medium text-ink-secondary">
              Email
            </label>
            <input
              id="m-usr-email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label htmlFor="m-usr-id" className="mb-1 block text-xs font-medium text-ink-secondary">
                NIM / NIDN / NIP
              </label>
              <input
                id="m-usr-id"
                required
                value={identifier}
                onChange={(e) => setIdentifier(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-usr-role" className="mb-1 block text-xs font-medium text-ink-secondary">
                Peran (Role)
              </label>
              <select
                id="m-usr-role"
                value={role}
                onChange={(e) => setRole(e.target.value as UserRole)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              >
                <option value="mahasiswa">Mahasiswa</option>
                <option value="dosen">Dosen</option>
                <option value="admin">Admin</option>
              </select>
            </div>
          </div>

          <div>
            <label htmlFor="m-usr-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi (Opsional)
            </label>
            <select
              id="m-usr-prodi"
              value={prodiId}
              onChange={(e) => setProdiId(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            >
              <option value="">Tidak ditentukan</option>
              {prodiList.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </div>

          {!editing ? (
            <div>
              <label htmlFor="m-usr-pwd" className="mb-1 block text-xs font-medium text-ink-secondary">
                Password Awal (min 8 karakter)
              </label>
              <input
                id="m-usr-pwd"
                type="password"
                required
                minLength={8}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>
          ) : null}

          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setUserModal(false)}
              className="min-h-[44px] rounded border border-hairline px-4 text-sm font-medium hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saveUserMutation.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {saveUserMutation.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>

      {/* Reset Password Modal */}
      <Modal
        open={Boolean(resetModalUser)}
        onClose={() => setResetModalUser(null)}
        title={`Reset Password: ${resetModalUser?.name ?? ''}`}
      >
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            setResetErr(null)
            resetPwdMutation.mutate()
          }}
          className="space-y-4"
        >
          {resetErr ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {resetErr}
            </div>
          ) : null}
          <div>
            <label htmlFor="m-rst-pwd" className="mb-1 block text-xs font-medium text-ink-secondary">
              Password Baru (min 8 karakter)
            </label>
            <input
              id="m-rst-pwd"
              type="password"
              required
              minLength={8}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>
          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setResetModalUser(null)}
              className="min-h-[44px] rounded border border-hairline px-4 text-sm font-medium hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={resetPwdMutation.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {resetPwdMutation.isPending ? 'Menyimpan...' : 'Simpan Password'}
            </button>
          </div>
        </form>
      </Modal>
    </section>
  )
}
