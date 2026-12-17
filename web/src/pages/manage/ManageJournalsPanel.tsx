import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { journalApi, masterApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { Pagination } from '../../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import { useAuth } from '../../context/AuthContext'
import type { Journal, JournalType } from '../../types/api'

const MAX_JOURNAL_BYTES = 15 * 1024 * 1024

export function ManageJournalsPanel() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const queryClient = useQueryClient()

  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Journal | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const [journalType, setJournalType] = useState<JournalType>('internal_student')
  const [title, setTitle] = useState('')
  const [authors, setAuthors] = useState('')
  const [prodiId, setProdiId] = useState('')
  const [year, setYear] = useState(String(new Date().getFullYear()))
  const [publisherJournal, setPublisherJournal] = useState('')
  const [volumeIssue, setVolumeIssue] = useState('')
  const [doi, setDoi] = useState('')
  const [externalUrl, setExternalUrl] = useState('')
  const [abstract, setAbstract] = useState('')
  const [keywords, setKeywords] = useState('')
  const [file, setFile] = useState<File | null>(null)

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['manage-journals', { page }],
    queryFn: () => journalApi.list({ page, per_page: 15 }),
  })

  const openCreate = () => {
    setEditing(null)
    setJournalType('internal_student')
    setTitle('')
    setAuthors(user?.role === 'dosen' ? user.name : '')
    setProdiId(prodiList[0]?.id ?? '')
    setYear(String(new Date().getFullYear()))
    setPublisherJournal('')
    setVolumeIssue('')
    setDoi('')
    setExternalUrl('')
    setAbstract('')
    setKeywords('')
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const openEdit = (j: Journal) => {
    setEditing(j)
    setJournalType(j.journal_type)
    setTitle(j.title)
    setAuthors(j.authors)
    setProdiId(j.prodi_id)
    setYear(String(j.year))
    setPublisherJournal(j.publisher_journal ?? '')
    setVolumeIssue(j.volume_issue ?? '')
    setDoi(j.doi ?? '')
    setExternalUrl(j.external_url ?? '')
    setAbstract(j.abstract)
    setKeywords(j.keywords)
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (journalType === 'internal_student') {
        if (!editing && !file) {
          throw new Error('Jurnal Mahasiswa (Internal) wajib melampirkan berkas PDF.')
        }
        if (file && file.size > MAX_JOURNAL_BYTES) {
          throw new Error('Ukuran PDF jurnal melebihi batas maksimal 15 MB.')
        }
        const fd = new FormData()
        fd.append('journal_type', 'internal_student')
        fd.append('title', title.trim())
        fd.append('authors', authors.trim())
        fd.append('prodi_id', prodiId)
        fd.append('year', year)
        if (volumeIssue.trim()) fd.append('volume_issue', volumeIssue.trim())
        fd.append('abstract', abstract.trim())
        fd.append('keywords', keywords.trim())
        if (file) fd.append('file', file)

        return editing ? journalApi.update(editing.id, fd) : journalApi.create(fd)
      }

      if (!externalUrl.trim() && !doi.trim()) {
        throw new Error('Jurnal Eksternal wajib mengisi URL eksternal atau DOI.')
      }

      const payload = {
        journal_type: 'external',
        title: title.trim(),
        authors: authors.trim(),
        publisher_journal: publisherJournal.trim() || null,
        prodi_id: prodiId,
        year: Number(year),
        volume_issue: volumeIssue.trim() || null,
        doi: doi.trim() || null,
        external_url: externalUrl.trim() || null,
        abstract: abstract.trim(),
        keywords: keywords.trim(),
      }
      return editing ? journalApi.update(editing.id, payload) : journalApi.create(payload)
    },
    onSuccess: () => {
      setModalOpen(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-journals'] })
      void queryClient.invalidateQueries({ queryKey: ['journals'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan jurnal.')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => journalApi.remove(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-journals'] })
      void queryClient.invalidateQueries({ queryKey: ['journals'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus jurnal.')
    },
  })

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    if (!title.trim() || !authors.trim() || !prodiId) {
      setFormError('Judul, penulis, dan program studi wajib diisi.')
      return
    }
    saveMutation.mutate()
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif text-xl font-semibold text-ink-primary">
            {isAdmin ? 'Kelola Publikasi Jurnal' : 'Submit & Kelola Jurnal'}
          </h2>
          <p className="text-sm text-ink-secondary">
            Dukung jurnal internal mahasiswa (upload PDF maks 15 MB) dan jurnal eksternal (tautan
            URL/DOI).
          </p>
        </div>

        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
        >
          <Plus aria-hidden="true" className="h-4 w-4" />
          <span>Submit Jurnal</span>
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
          <LoadingState label="Memuat daftar jurnal..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat jurnal.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada jurnal"
            description="Submit jurnal internal atau referensi jurnal eksternal melalui tombol di atas."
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
                      Jenis
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Tahun
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {data.data.map((j) => {
                    const canModify = isAdmin || j.created_by === user?.id
                    return (
                      <tr key={j.id} className="hover:bg-subtle/40">
                        <td className="px-4 py-3 align-top">
                          <p className="font-serif font-semibold text-ink-primary">{j.title}</p>
                          <p className="text-xs text-ink-secondary">{j.authors}</p>
                        </td>
                        <td className="px-4 py-3 align-top">
                          {j.journal_type === 'internal_student' ? (
                            <Badge variant="ebook">Internal PDF</Badge>
                          ) : (
                            <Badge variant="external">Eksternal</Badge>
                          )}
                        </td>
                        <td className="px-4 py-3 text-right align-top font-mono tabular-nums">
                          {j.year}
                        </td>
                        <td className="px-4 py-3 text-right align-top">
                          {canModify ? (
                            <div className="flex justify-end gap-1.5">
                              <button
                                type="button"
                                onClick={() => openEdit(j)}
                                aria-label={`Edit ${j.title}`}
                                className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium text-ink-primary hover:bg-subtle"
                              >
                                <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                                <span>Edit</span>
                              </button>
                              <button
                                type="button"
                                onClick={() => {
                                  if (window.confirm(`Hapus jurnal "${j.title}"?`)) {
                                    setActionError(null)
                                    deleteMutation.mutate(j.id)
                                  }
                                }}
                                aria-label={`Hapus ${j.title}`}
                                className="inline-flex min-h-[44px] items-center gap-1 rounded border border-status-errorInk/30 bg-surface px-3 text-xs font-medium text-status-errorInk hover:bg-status-errorBg"
                              >
                                <Trash2 aria-hidden="true" className="h-3.5 w-3.5" />
                                <span>Hapus</span>
                              </button>
                            </div>
                          ) : (
                            <span className="text-xs text-ink-secondary">Milik dosen lain</span>
                          )}
                        </td>
                      </tr>
                    )
                  })}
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
        title={editing ? 'Edit Jurnal' : 'Submit Jurnal Baru'}
        maxWidthClass="max-w-2xl"
      >
        <form onSubmit={handleSubmit} className="max-h-[75vh] space-y-4 overflow-y-auto pr-1">
          {formError ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {formError}
            </div>
          ) : null}

          {!editing ? (
            <div>
              <label htmlFor="m-jrn-type" className="mb-1 block text-xs font-medium text-ink-secondary">
                Jenis Jurnal
              </label>
              <select
                id="m-jrn-type"
                value={journalType}
                onChange={(e) => setJournalType(e.target.value as JournalType)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              >
                <option value="internal_student">Jurnal Mahasiswa / Internal (Upload PDF)</option>
                <option value="external">Jurnal Eksternal (Link URL / DOI)</option>
              </select>
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label htmlFor="m-jrn-title" className="mb-1 block text-xs font-medium text-ink-secondary">
                Judul Artikel
              </label>
              <input
                id="m-jrn-title"
                required
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-jrn-authors" className="mb-1 block text-xs font-medium text-ink-secondary">
                Penulis
              </label>
              <input
                id="m-jrn-authors"
                required
                value={authors}
                onChange={(e) => setAuthors(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-jrn-year" className="mb-1 block text-xs font-medium text-ink-secondary">
                Tahun Terbit
              </label>
              <input
                id="m-jrn-year"
                type="number"
                required
                min={1990}
                max={2100}
                value={year}
                onChange={(e) => setYear(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-jrn-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
                Program Studi
              </label>
              <select
                id="m-jrn-prodi"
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
              <label htmlFor="m-jrn-vol" className="mb-1 block text-xs font-medium text-ink-secondary">
                Volume / Edisi
              </label>
              <input
                id="m-jrn-vol"
                value={volumeIssue}
                onChange={(e) => setVolumeIssue(e.target.value)}
                placeholder="Vol. 5 No. 2"
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>

            {journalType === 'external' ? (
              <>
                <div>
                  <label htmlFor="m-jrn-pub" className="mb-1 block text-xs font-medium text-ink-secondary">
                    Nama Jurnal / Penerbit
                  </label>
                  <input
                    id="m-jrn-pub"
                    value={publisherJournal}
                    onChange={(e) => setPublisherJournal(e.target.value)}
                    placeholder="Contoh: IEEE Access"
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="m-jrn-doi" className="mb-1 block text-xs font-medium text-ink-secondary">
                    DOI
                  </label>
                  <input
                    id="m-jrn-doi"
                    value={doi}
                    onChange={(e) => setDoi(e.target.value)}
                    placeholder="10.1109/..."
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
                  />
                </div>
                <div className="sm:col-span-2">
                  <label htmlFor="m-jrn-url" className="mb-1 block text-xs font-medium text-ink-secondary">
                    URL Eksternal
                  </label>
                  <input
                    id="m-jrn-url"
                    type="url"
                    value={externalUrl}
                    onChange={(e) => setExternalUrl(e.target.value)}
                    placeholder="https://..."
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
                  />
                </div>
              </>
            ) : (
              <div className="sm:col-span-2">
                <label htmlFor="m-jrn-file" className="mb-1 block text-xs font-medium text-ink-secondary">
                  Berkas PDF Artikel (Maks 15 MB){editing ? ', kosongkan jika tidak diganti' : ''}
                </label>
                <input
                  id="m-jrn-file"
                  type="file"
                  accept=".pdf"
                  onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                  className="block w-full text-sm text-ink-secondary file:mr-3 file:min-h-[40px] file:rounded file:border file:border-hairline file:bg-subtle file:px-3 file:text-xs file:font-medium file:text-ink-primary"
                />
              </div>
            )}

            <div className="sm:col-span-2">
              <label htmlFor="m-jrn-abs" className="mb-1 block text-xs font-medium text-ink-secondary">
                Abstrak
              </label>
              <textarea
                id="m-jrn-abs"
                rows={3}
                value={abstract}
                onChange={(e) => setAbstract(e.target.value)}
                className="w-full rounded border border-hairline bg-surface p-3 text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label htmlFor="m-jrn-kw" className="mb-1 block text-xs font-medium text-ink-secondary">
                Kata Kunci (pisahkan dengan koma)
              </label>
              <input
                id="m-jrn-kw"
                value={keywords}
                onChange={(e) => setKeywords(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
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
