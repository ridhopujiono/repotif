import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { downloadApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { Pagination } from '../../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import type { DownloadCategory, DownloadItem } from '../../types/api'
import { DOWNLOAD_CATEGORY_LABELS, formatFileSize, formatMimeLabel } from '../../utils/format'

const MAX_DOWNLOAD_BYTES = 15 * 1024 * 1024

export function ManageDownloadsPanel() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<DownloadItem | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const [category, setCategory] = useState<DownloadCategory>('template')
  const [title, setTitle] = useState('')
  const [versionLabel, setVersionLabel] = useState('')
  const [description, setDescription] = useState('')
  const [file, setFile] = useState<File | null>(null)

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['manage-downloads', { page }],
    queryFn: () => downloadApi.list({ page, per_page: 15 }),
  })

  const openCreate = () => {
    setEditing(null)
    setCategory('template')
    setTitle('')
    setVersionLabel('')
    setDescription('')
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const openEdit = (d: DownloadItem) => {
    setEditing(d)
    setCategory(d.category)
    setTitle(d.title)
    setVersionLabel(d.version_label ?? '')
    setDescription(d.description)
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (!editing && !file) {
        throw new Error('Dokumen pusat unduhan wajib melampirkan berkas.')
      }
      if (file && file.size > MAX_DOWNLOAD_BYTES) {
        throw new Error('Ukuran berkas melebihi batas maksimal 15 MB.')
      }

      const fd = new FormData()
      fd.append('category', category)
      fd.append('title', title.trim())
      if (versionLabel.trim()) fd.append('version_label', versionLabel.trim())
      fd.append('description', description.trim())
      if (file) fd.append('file', file)

      return editing ? downloadApi.update(editing.id, fd) : downloadApi.create(fd)
    },
    onSuccess: () => {
      setModalOpen(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-downloads'] })
      void queryClient.invalidateQueries({ queryKey: ['downloads'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan dokumen.')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => downloadApi.remove(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-downloads'] })
      void queryClient.invalidateQueries({ queryKey: ['downloads'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus dokumen.')
    },
  })

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    if (!title.trim()) {
      setFormError('Judul dokumen wajib diisi.')
      return
    }
    saveMutation.mutate()
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif text-xl font-semibold text-ink-primary">Kelola Pusat Unduhan</h2>
          <p className="text-sm text-ink-secondary">
            Unggah template, pedoman akademik, formulir, dan kalender (maks 15 MB).
          </p>
        </div>

        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
        >
          <Plus aria-hidden="true" className="h-4 w-4" />
          <span>Tambah Dokumen</span>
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
          <LoadingState label="Memuat daftar pusat unduhan..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat dokumen.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada dokumen"
            description="Klik Tambah Dokumen untuk mengunggah file resmi."
          />
        ) : (
          <>
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Dokumen
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Kategori
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Berkas
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {data.data.map((d) => (
                    <tr key={d.id} className="hover:bg-subtle/40">
                      <td className="px-4 py-3 align-top">
                        <p className="font-serif font-semibold text-ink-primary">{d.title}</p>
                        {d.version_label ? (
                          <span className="font-mono text-xs text-ink-secondary">
                            {d.version_label}
                          </span>
                        ) : null}
                      </td>
                      <td className="px-4 py-3 align-top">
                        <Badge variant="neutral">{DOWNLOAD_CATEGORY_LABELS[d.category]}</Badge>
                      </td>
                      <td className="px-4 py-3 align-top font-mono text-xs text-ink-secondary">
                        {formatMimeLabel(d.file_mime, d.original_filename)} (
                        {formatFileSize(d.file_size)})
                      </td>
                      <td className="px-4 py-3 text-right align-top">
                        <div className="flex justify-end gap-1.5">
                          <button
                            type="button"
                            onClick={() => openEdit(d)}
                            aria-label={`Edit ${d.title}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium text-ink-primary hover:bg-subtle"
                          >
                            <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Edit</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              if (window.confirm(`Hapus dokumen "${d.title}"?`)) {
                                setActionError(null)
                                deleteMutation.mutate(d.id)
                              }
                            }}
                            aria-label={`Hapus ${d.title}`}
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
        title={editing ? 'Edit Dokumen' : 'Tambah Dokumen Resmi'}
      >
        <form onSubmit={handleSubmit} className="space-y-4">
          {formError ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {formError}
            </div>
          ) : null}

          <div>
            <label htmlFor="m-dwn-cat" className="mb-1 block text-xs font-medium text-ink-secondary">
              Kategori
            </label>
            <select
              id="m-dwn-cat"
              value={category}
              onChange={(e) => setCategory(e.target.value as DownloadCategory)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            >
              <option value="template">Template</option>
              <option value="guideline">Pedoman</option>
              <option value="form">Formulir</option>
              <option value="calendar">Kalender</option>
            </select>
          </div>

          <div>
            <label htmlFor="m-dwn-title" className="mb-1 block text-xs font-medium text-ink-secondary">
              Judul Dokumen
            </label>
            <input
              id="m-dwn-title"
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>

          <div>
            <label htmlFor="m-dwn-ver" className="mb-1 block text-xs font-medium text-ink-secondary">
              Label Versi (Opsional)
            </label>
            <input
              id="m-dwn-ver"
              value={versionLabel}
              onChange={(e) => setVersionLabel(e.target.value)}
              placeholder="Contoh: v2.1 / TA 2026-2027"
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
            />
          </div>

          <div>
            <label htmlFor="m-dwn-desc" className="mb-1 block text-xs font-medium text-ink-secondary">
              Deskripsi Singkat
            </label>
            <textarea
              id="m-dwn-desc"
              rows={2}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full rounded border border-hairline bg-surface p-3 text-sm"
            />
          </div>

          <div>
            <label htmlFor="m-dwn-file" className="mb-1 block text-xs font-medium text-ink-secondary">
              Berkas (PDF/DOCX/PPTX/XLSX, maks 15 MB){editing ? ', kosongkan jika tidak diganti' : ''}
            </label>
            <input
              id="m-dwn-file"
              type="file"
              accept=".pdf,.docx,.pptx,.xlsx"
              onChange={(e) => setFile(e.target.files?.[0] ?? null)}
              className="block w-full text-sm text-ink-secondary file:mr-3 file:min-h-[40px] file:rounded file:border file:border-hairline file:bg-subtle file:px-3 file:text-xs file:font-medium file:text-ink-primary"
            />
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
