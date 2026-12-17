import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { libraryApi, masterApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { Pagination } from '../../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import { useAuth } from '../../context/AuthContext'
import type { LibraryItem, LibraryItemType } from '../../types/api'
import { formatFileSize, formatMimeLabel } from '../../utils/format'

const MAX_BOOK_BYTES = 25 * 1024 * 1024
const MAX_MATERIAL_BYTES = 15 * 1024 * 1024

export function ManageLibraryPanel() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const queryClient = useQueryClient()

  const [filterType, setFilterType] = useState<'' | LibraryItemType>(
    isAdmin ? '' : 'teaching_material',
  )
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<LibraryItem | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  // Form states
  const [itemType, setItemType] = useState<LibraryItemType>('teaching_material')
  const [title, setTitle] = useState('')
  const [authorName, setAuthorName] = useState('')
  const [prodiId, setProdiId] = useState('')
  const [courseId, setCourseId] = useState('')
  const [year, setYear] = useState(String(new Date().getFullYear()))
  const [semester, setSemester] = useState('')
  const [publisher, setPublisher] = useState('')
  const [isbn, setIsbn] = useState('')
  const [shelfLocation, setShelfLocation] = useState('')
  const [description, setDescription] = useState('')
  const [file, setFile] = useState<File | null>(null)

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data: courses = [] } = useQuery({
    queryKey: ['courses', prodiId],
    queryFn: () => masterApi.listCourses(prodiId ? { prodi_id: prodiId } : undefined),
    enabled: itemType === 'teaching_material',
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['manage-library', { filterType, page }],
    queryFn: () =>
      libraryApi.list({
        item_type: filterType || undefined,
        page,
        per_page: 15,
      }),
  })

  const openCreate = () => {
    setEditing(null)
    setItemType(isAdmin ? 'book' : 'teaching_material')
    setTitle('')
    setAuthorName(user?.role === 'dosen' ? user.name : '')
    setProdiId(prodiList[0]?.id ?? '')
    setCourseId('')
    setYear(String(new Date().getFullYear()))
    setSemester('')
    setPublisher('')
    setIsbn('')
    setShelfLocation('')
    setDescription('')
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const openEdit = (item: LibraryItem) => {
    setEditing(item)
    setItemType(item.item_type)
    setTitle(item.title)
    setAuthorName(item.author_name)
    setProdiId(item.prodi_id)
    setCourseId(item.course_id ?? '')
    setYear(String(item.year))
    setSemester(item.semester ? String(item.semester) : '')
    setPublisher(item.publisher ?? '')
    setIsbn(item.isbn ?? '')
    setShelfLocation(item.shelf_location ?? '')
    setDescription(item.description)
    setFile(null)
    setFormError(null)
    setModalOpen(true)
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      const limit = itemType === 'book' ? MAX_BOOK_BYTES : MAX_MATERIAL_BYTES
      const limitLabel = itemType === 'book' ? '25 MB' : '15 MB'
      if (file && file.size > limit) {
        throw new Error(`Ukuran berkas melebihi batas maksimal ${limitLabel}.`)
      }

      const fd = new FormData()
      fd.append('item_type', itemType)
      fd.append('title', title.trim())
      fd.append('author_name', authorName.trim())
      fd.append('prodi_id', prodiId)
      fd.append('year', year)
      fd.append('description', description.trim())

      if (itemType === 'book') {
        if (publisher.trim()) fd.append('publisher', publisher.trim())
        if (isbn.trim()) fd.append('isbn', isbn.trim())
        if (shelfLocation.trim()) fd.append('shelf_location', shelfLocation.trim())
      } else {
        if (courseId) fd.append('course_id', courseId)
        if (semester) fd.append('semester', semester)
      }

      if (file) {
        fd.append('file', file)
      }

      if (editing) {
        return libraryApi.update(editing.id, fd)
      }
      return libraryApi.create(fd)
    },
    onSuccess: () => {
      setModalOpen(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-library'] })
      void queryClient.invalidateQueries({ queryKey: ['library'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan data koleksi.')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => libraryApi.remove(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-library'] })
      void queryClient.invalidateQueries({ queryKey: ['library'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus koleksi.')
    },
  })

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    if (!title.trim() || !authorName.trim() || !prodiId) {
      setFormError('Judul, penulis/dosen, dan program studi wajib diisi.')
      return
    }
    saveMutation.mutate()
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif text-xl font-semibold text-ink-primary">
            {isAdmin ? 'Kelola Buku & Bahan Ajar' : 'Bahan Ajar Saya'}
          </h2>
          <p className="text-sm text-ink-secondary">
            {isAdmin
              ? 'Tambah, ubah, atau hapus buku fisik, e-book (maks 25 MB), dan bahan ajar (maks 15 MB).'
              : 'Unggah dan kelola modul atau slide perkuliahan yang Anda ampu (maks 15 MB).'}
          </p>
        </div>

        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
        >
          <Plus aria-hidden="true" className="h-4 w-4" />
          <span>{isAdmin ? 'Tambah Koleksi' : 'Unggah Bahan Ajar'}</span>
        </button>
      </div>

      {isAdmin ? (
        <div className="mt-4 flex gap-2">
          {([
            { value: '', label: 'Semua Tipe' },
            { value: 'book', label: 'Buku & E-Book' },
            { value: 'teaching_material', label: 'Bahan Ajar' },
          ] as const).map((opt) => (
            <button
              key={opt.value || 'all'}
              type="button"
              onClick={() => {
                setFilterType(opt.value)
                setPage(1)
              }}
              className={`min-h-[44px] rounded border px-3 text-xs font-medium transition-colors ${
                filterType === opt.value
                  ? 'border-accent-primary bg-accent-primary text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>
      ) : null}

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
          <LoadingState label="Memuat daftar koleksi..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat data.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada koleksi"
            description="Klik tombol tambah di atas untuk mengunggah buku atau bahan ajar baru."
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
                      Tipe / Berkas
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
                  {data.data.map((item) => {
                    const canModify = isAdmin || item.created_by === user?.id
                    return (
                      <tr key={item.id} className="hover:bg-subtle/40">
                        <td className="px-4 py-3 align-top">
                          <p className="font-serif font-semibold text-ink-primary">{item.title}</p>
                          <p className="text-xs text-ink-secondary">
                            {item.author_name}
                            {item.prodi_name ? ` • ${item.prodi_name}` : ''}
                          </p>
                        </td>
                        <td className="px-4 py-3 align-top">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <Badge variant="neutral">
                              {item.item_type === 'book' ? 'Buku' : 'Bahan Ajar'}
                            </Badge>
                            {item.has_file ? (
                              <span className="font-mono text-xs text-ink-secondary">
                                {formatMimeLabel(item.file_mime, item.original_filename)} (
                                {formatFileSize(item.file_size)})
                              </span>
                            ) : item.shelf_location ? (
                              <span className="font-mono text-xs text-ink-secondary">
                                Rak: {item.shelf_location}
                              </span>
                            ) : null}
                          </div>
                        </td>
                        <td className="px-4 py-3 text-right align-top font-mono tabular-nums">
                          {item.year}
                        </td>
                        <td className="px-4 py-3 text-right align-top">
                          {canModify ? (
                            <div className="flex justify-end gap-1.5">
                              <button
                                type="button"
                                onClick={() => openEdit(item)}
                                aria-label={`Edit ${item.title}`}
                                className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium text-ink-primary hover:bg-subtle"
                              >
                                <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                                <span>Edit</span>
                              </button>
                              <button
                                type="button"
                                onClick={() => {
                                  if (window.confirm(`Hapus "${item.title}"?`)) {
                                    setActionError(null)
                                    deleteMutation.mutate(item.id)
                                  }
                                }}
                                aria-label={`Hapus ${item.title}`}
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
        title={editing ? 'Edit Koleksi' : 'Tambah Koleksi Baru'}
        maxWidthClass="max-w-2xl"
      >
        <form onSubmit={handleSubmit} className="max-h-[75vh] space-y-4 overflow-y-auto pr-1">
          {formError ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {formError}
            </div>
          ) : null}

          {isAdmin && !editing ? (
            <div>
              <label htmlFor="m-lib-type" className="mb-1 block text-xs font-medium text-ink-secondary">
                Tipe Koleksi
              </label>
              <select
                id="m-lib-type"
                value={itemType}
                onChange={(e) => setItemType(e.target.value as LibraryItemType)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              >
                <option value="book">Buku / E-Book</option>
                <option value="teaching_material">Bahan Ajar</option>
              </select>
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label htmlFor="m-lib-title" className="mb-1 block text-xs font-medium text-ink-secondary">
                Judul
              </label>
              <input
                id="m-lib-title"
                required
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-lib-author" className="mb-1 block text-xs font-medium text-ink-secondary">
                {itemType === 'book' ? 'Penulis' : 'Dosen Pengampu'}
              </label>
              <input
                id="m-lib-author"
                required
                value={authorName}
                onChange={(e) => setAuthorName(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
              />
            </div>

            <div>
              <label htmlFor="m-lib-year" className="mb-1 block text-xs font-medium text-ink-secondary">
                Tahun
              </label>
              <input
                id="m-lib-year"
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
              <label htmlFor="m-lib-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
                Program Studi
              </label>
              <select
                id="m-lib-prodi"
                required
                value={prodiId}
                onChange={(e) => {
                  setProdiId(e.target.value)
                  setCourseId('')
                }}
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

            {itemType === 'teaching_material' ? (
              <>
                <div>
                  <label htmlFor="m-lib-course" className="mb-1 block text-xs font-medium text-ink-secondary">
                    Mata Kuliah (Opsional)
                  </label>
                  <select
                    id="m-lib-course"
                    value={courseId}
                    onChange={(e) => setCourseId(e.target.value)}
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
                  >
                    <option value="">Tanpa Mata Kuliah</option>
                    {courses.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.code} - {c.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="m-lib-sem" className="mb-1 block text-xs font-medium text-ink-secondary">
                    Semester (1-8)
                  </label>
                  <input
                    id="m-lib-sem"
                    type="number"
                    min={1}
                    max={14}
                    value={semester}
                    onChange={(e) => setSemester(e.target.value)}
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
                  />
                </div>
              </>
            ) : (
              <>
                <div>
                  <label htmlFor="m-lib-pub" className="mb-1 block text-xs font-medium text-ink-secondary">
                    Penerbit
                  </label>
                  <input
                    id="m-lib-pub"
                    value={publisher}
                    onChange={(e) => setPublisher(e.target.value)}
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="m-lib-isbn" className="mb-1 block text-xs font-medium text-ink-secondary">
                    ISBN
                  </label>
                  <input
                    id="m-lib-isbn"
                    value={isbn}
                    onChange={(e) => setIsbn(e.target.value)}
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="m-lib-shelf" className="mb-1 block text-xs font-medium text-ink-secondary">
                    Lokasi Rak Fisik
                  </label>
                  <input
                    id="m-lib-shelf"
                    value={shelfLocation}
                    onChange={(e) => setShelfLocation(e.target.value)}
                    placeholder="Contoh: Lt. 2 - Rak TI-04"
                    className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
                  />
                </div>
              </>
            )}

            <div className="sm:col-span-2">
              <label htmlFor="m-lib-desc" className="mb-1 block text-xs font-medium text-ink-secondary">
                Deskripsi
              </label>
              <textarea
                id="m-lib-desc"
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                className="w-full rounded border border-hairline bg-surface p-3 text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label htmlFor="m-lib-file" className="mb-1 block text-xs font-medium text-ink-secondary">
                {itemType === 'book'
                  ? 'Berkas E-Book PDF (Opsional, maks 25 MB)'
                  : 'Berkas Materi PDF/DOCX/PPTX (Maks 15 MB)'}
              </label>
              <input
                id="m-lib-file"
                type="file"
                accept={itemType === 'book' ? '.pdf' : '.pdf,.docx,.pptx'}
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
