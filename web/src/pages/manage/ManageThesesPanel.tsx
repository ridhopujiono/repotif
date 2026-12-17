import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Lock, Pencil, Plus, Trash2 } from 'lucide-react'
import { masterApi, thesisApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { Pagination } from '../../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import type { Thesis } from '../../types/api'

const MAX_THESIS_BYTES = 25 * 1024 * 1024

export function ManageThesesPanel() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Thesis | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const [title, setTitle] = useState('')
  const [authorName, setAuthorName] = useState('')
  const [nim, setNim] = useState('')
  const [prodiId, setProdiId] = useState('')
  const [graduationYear, setGraduationYear] = useState(String(new Date().getFullYear()))
  const [supervisor1, setSupervisor1] = useState('')
  const [supervisor2, setSupervisor2] = useState('')
  const [isDownloadable, setIsDownloadable] = useState(false)
  const [abstract, setAbstract] = useState('')
  const [keywords, setKeywords] = useState('')
  const [file, setFile] = useState<File | null>(null)

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['manage-theses', { page }],
    queryFn: () => thesisApi.list({ page, per_page: 15 }),
  })

  const openCreate = () => {
    setEditing(null)
    setTitle('')
    setAuthorName('')
    setNim('')
    setProdiId(prodiList[0]?.id ?? '')
    setGraduationYear(String(new Date().getFullYear()))
    setSupervisor1('')
    setSupervisor2('')
    setIsDownloadable(false)
    setAbstract('')
    setKeywords('')
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const openEdit = (t: Thesis) => {
    setEditing(t)
    setTitle(t.title)
    setAuthorName(t.author_name)
    setNim(t.nim)
    setProdiId(t.prodi_id)
    setGraduationYear(String(t.graduation_year))
    setSupervisor1(t.supervisor_1)
    setSupervisor2(t.supervisor_2 ?? '')
    setIsDownloadable(t.is_downloadable)
    setAbstract(t.abstract)
    setKeywords(t.keywords)
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (!editing && !file) {
        throw new Error('Arsip skripsi wajib melampirkan berkas PDF.')
      }
      if (file && file.size > MAX_THESIS_BYTES) {
        throw new Error('Ukuran PDF skripsi melebihi batas maksimal 25 MB.')
      }

      const fd = new FormData()
      fd.append('title', title.trim())
      fd.append('author_name', authorName.trim())
      fd.append('nim', nim.trim())
      fd.append('prodi_id', prodiId)
      fd.append('graduation_year', graduationYear)
      fd.append('supervisor_1', supervisor1.trim())
      if (supervisor2.trim()) fd.append('supervisor_2', supervisor2.trim())
      fd.append('is_downloadable', String(isDownloadable))
      fd.append('abstract', abstract.trim())
      fd.append('keywords', keywords.trim())
      if (file) fd.append('file', file)

      return editing ? thesisApi.update(editing.id, fd) : thesisApi.create(fd)
    },
    onSuccess: () => {
      setModalOpen(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-theses'] })
      void queryClient.invalidateQueries({ queryKey: ['theses'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan skripsi.')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => thesisApi.remove(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-theses'] })
      void queryClient.invalidateQueries({ queryKey: ['theses'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus skripsi.')
    },
  })

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    if (!title.trim() || !authorName.trim() || !nim.trim() || !prodiId || !supervisor1.trim()) {
      setFormError('Judul, penulis, NIM, program studi, dan pembimbing 1 wajib diisi.')
      return
    }
    saveMutation.mutate()
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif text-xl font-semibold text-ink-primary">Kelola Arsip Skripsi</h2>
          <p className="text-sm text-ink-secondary">
            Unggah naskah skripsi PDF (maks 25 MB) dan atur izin unduh (Read-Only untuk
            Mahasiswa).
          </p>
        </div>

        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
        >
          <Plus aria-hidden="true" className="h-4 w-4" />
          <span>Tambah Skripsi</span>
        </button>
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
          <LoadingState label="Memuat arsip skripsi..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat skripsi.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada arsip skripsi"
            description="Klik tombol Tambah Skripsi untuk mengunggah arsip alumni."
          />
        ) : (
          <>
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Judul &amp; Penulis
                    </th>
                    <th scope="col" className="px-4 py-3">
                      NIM &amp; Status
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Lulus
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {data.data.map((t) => (
                    <tr key={t.id} className="hover:bg-subtle/40">
                      <td className="px-4 py-3 align-top">
                        <p className="font-serif font-semibold text-ink-primary">{t.title}</p>
                        <p className="text-xs text-ink-secondary">
                          {t.author_name}
                          {t.prodi_name ? ` • ${t.prodi_name}` : ''}
                        </p>
                      </td>
                      <td className="px-4 py-3 align-top">
                        <p className="font-mono text-xs text-ink-primary">{t.nim}</p>
                        <div className="mt-1">
                          {t.is_downloadable ? (
                            <Badge variant="ebook">Boleh Diunduh</Badge>
                          ) : (
                            <Badge variant="readonly">
                              <Lock aria-hidden="true" className="h-3 w-3" />
                              <span>Read-Only</span>
                            </Badge>
                          )}
                        </div>
                      </td>
                      <td className="px-4 py-3 text-right align-top font-mono tabular-nums">
                        {t.graduation_year}
                      </td>
                      <td className="px-4 py-3 text-right align-top">
                        <div className="flex justify-end gap-1.5">
                          <button
                            type="button"
                            onClick={() => openEdit(t)}
                            aria-label={`Edit ${t.title}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium text-ink-primary hover:bg-subtle"
                          >
                            <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Edit</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              if (window.confirm(`Hapus skripsi "${t.title}"?`)) {
                                setActionError(null)
                                deleteMutation.mutate(t.id)
                              }
                            }}
                            aria-label={`Hapus ${t.title}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-status-errorInk/30 bg-surface px-3 text-xs font-medium text-status-errorInk hover:bg-status-errorBg"
                          >
                            <Trash2 aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Hapus</span>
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

      <Modal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title={editing ? 'Edit Arsip Skripsi' : 'Tambah Arsip Skripsi'}
        maxWidthClass="max-w-2xl"
      >
        <form onSubmit={handleSubmit} className="max-h-[75vh] space-y-4 overflow-y-auto pr-1">
          {formError ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {formError}
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label htmlFor="m-ths-title" className="mb-1 block text-xs font-medium text-ink-secondary">
                Judul Skripsi
              </label>
              <input
                id="m-ths-title"
                required
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-ths-author" className="mb-1 block text-xs font-medium text-ink-secondary">
                Nama Penulis (Alumni)
              </label>
              <input
                id="m-ths-author"
                required
                value={authorName}
                onChange={(e) => setAuthorName(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-ths-nim" className="mb-1 block text-xs font-medium text-ink-secondary">
                NIM
              </label>
              <input
                id="m-ths-nim"
                required
                value={nim}
                onChange={(e) => setNim(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-ths-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
                Program Studi
              </label>
              <select
                id="m-ths-prodi"
                required
                value={prodiId}
                onChange={(e) => setProdiId(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              >
                <option value="">Pilih Prodi</option>
                {prodiList.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label htmlFor="m-ths-year" className="mb-1 block text-xs font-medium text-ink-secondary">
                Tahun Lulus
              </label>
              <input
                id="m-ths-year"
                type="number"
                required
                min={1990}
                max={2100}
                value={graduationYear}
                onChange={(e) => setGraduationYear(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-ths-sup1" className="mb-1 block text-xs font-medium text-ink-secondary">
                Pembimbing 1
              </label>
              <input
                id="m-ths-sup1"
                required
                value={supervisor1}
                onChange={(e) => setSupervisor1(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-ths-sup2" className="mb-1 block text-xs font-medium text-ink-secondary">
                Pembimbing 2 (Opsional)
              </label>
              <input
                id="m-ths-sup2"
                value={supervisor2}
                onChange={(e) => setSupervisor2(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label className="flex min-h-[44px] cursor-pointer items-center gap-2.5 rounded border border-hairline bg-subtle/50 px-3 text-sm text-ink-primary">
                <input
                  type="checkbox"
                  checked={isDownloadable}
                  onChange={(e) => setIsDownloadable(e.target.checked)}
                  className="h-4 w-4 accent-accent-primary"
                />
                <span>
                  Izinkan Mahasiswa mengunduh PDF (jika tidak dicentang, dokumen berstatus Read-Only)
                </span>
              </label>
            </div>

            <div className="sm:col-span-2">
              <label htmlFor="m-ths-abs" className="mb-1 block text-xs font-medium text-ink-secondary">
                Abstrak
              </label>
              <textarea
                id="m-ths-abs"
                rows={3}
                value={abstract}
                onChange={(e) => setAbstract(e.target.value)}
                className="w-full rounded border border-hairline bg-surface p-3 text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label htmlFor="m-ths-kw" className="mb-1 block text-xs font-medium text-ink-secondary">
                Kata Kunci (pisahkan dengan koma)
              </label>
              <input
                id="m-ths-kw"
                value={keywords}
                onChange={(e) => setKeywords(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label htmlFor="m-ths-file" className="mb-1 block text-xs font-medium text-ink-secondary">
                Berkas PDF Skripsi (Maks 25 MB){editing ? ', kosongkan jika tidak diganti' : ''}
              </label>
              <input
                id="m-ths-file"
                type="file"
                accept=".pdf"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                className="block w-full text-sm text-ink-secondary file:mr-3 file:min-h-[40px] file:rounded file:border file:border-hairline file:bg-subtle file:px-3 file:text-xs file:font-medium file:text-ink-primary"
              />
            </div>
          </div>

          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setModalOpen(false)}
              className="min-h-[44px] rounded border border-hairline bg-surface px-4 text-sm font-medium text-ink-primary hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saveMutation.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {saveMutation.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>
    </section>
  )
}
