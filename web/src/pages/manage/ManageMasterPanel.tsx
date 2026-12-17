import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { adminApi } from '../../api/admin'
import { masterApi } from '../../api/catalog'
import { Badge } from '../../components/ui/Badge'
import { Modal } from '../../components/ui/Modal'
import { EmptyState, ErrorState, LoadingState } from '../../components/ui/States'
import type { Announcement, Course, Prodi } from '../../types/api'
import { formatDateId } from '../../utils/format'

export function ManageMasterPanel() {
  const queryClient = useQueryClient()
  const [actionError, setActionError] = useState<string | null>(null)

  // Prodi state
  const [prodiModal, setProdiModal] = useState(false)
  const [editingProdi, setEditingProdi] = useState<Prodi | null>(null)
  const [prodiCode, setProdiCode] = useState('')
  const [prodiName, setProdiName] = useState('')
  const [prodiErr, setProdiErr] = useState<string | null>(null)

  // Course state
  const [courseModal, setCourseModal] = useState(false)
  const [editingCourse, setEditingCourse] = useState<Course | null>(null)
  const [courseProdiId, setCourseProdiId] = useState('')
  const [courseCode, setCourseCode] = useState('')
  const [courseName, setCourseName] = useState('')
  const [courseSemester, setCourseSemester] = useState('1')
  const [courseErr, setCourseErr] = useState<string | null>(null)

  // Announcement state
  const [annModal, setAnnModal] = useState(false)
  const [editingAnn, setEditingAnn] = useState<Announcement | null>(null)
  const [annTitle, setAnnTitle] = useState('')
  const [annContent, setAnnContent] = useState('')
  const [annPublished, setAnnPublished] = useState(true)
  const [annErr, setAnnErr] = useState<string | null>(null)

  const prodiQuery = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const coursesQuery = useQuery({
    queryKey: ['courses', 'all'],
    queryFn: () => masterApi.listCourses(),
  })

  const annQuery = useQuery({
    queryKey: ['manage-announcements'],
    queryFn: () => adminApi.listAnnouncements(),
  })

  // Prodi mutations
  const saveProdi = useMutation({
    mutationFn: () =>
      editingProdi
        ? adminApi.updateProdi(editingProdi.id, {
            code: prodiCode.trim(),
            name: prodiName.trim(),
          })
        : adminApi.createProdi({ code: prodiCode.trim(), name: prodiName.trim() }),
    onSuccess: () => {
      setProdiModal(false)
      void queryClient.invalidateQueries({ queryKey: ['prodi'] })
    },
    onError: (err) => setProdiErr(err instanceof Error ? err.message : 'Gagal menyimpan prodi.'),
  })

  const deleteProdi = useMutation({
    mutationFn: (id: string) => adminApi.deleteProdi(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['prodi'] })
    },
    onError: (err) =>
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus program studi.'),
  })

  // Course mutations
  const saveCourse = useMutation({
    mutationFn: () => {
      const payload = {
        prodi_id: courseProdiId,
        code: courseCode.trim(),
        name: courseName.trim(),
        semester: Number(courseSemester),
      }
      return editingCourse
        ? adminApi.updateCourse(editingCourse.id, payload)
        : adminApi.createCourse(payload)
    },
    onSuccess: () => {
      setCourseModal(false)
      void queryClient.invalidateQueries({ queryKey: ['courses'] })
    },
    onError: (err) =>
      setCourseErr(err instanceof Error ? err.message : 'Gagal menyimpan mata kuliah.'),
  })

  const deleteCourse = useMutation({
    mutationFn: (id: string) => adminApi.deleteCourse(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['courses'] })
    },
    onError: (err) =>
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus mata kuliah.'),
  })

  // Announcement mutations
  const saveAnn = useMutation({
    mutationFn: () => {
      const payload = {
        title: annTitle.trim(),
        content: annContent.trim(),
        is_published: annPublished,
      }
      return editingAnn
        ? adminApi.updateAnnouncement(editingAnn.id, payload)
        : adminApi.createAnnouncement(payload)
    },
    onSuccess: () => {
      setAnnModal(false)
      void queryClient.invalidateQueries({ queryKey: ['manage-announcements'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) =>
      setAnnErr(err instanceof Error ? err.message : 'Gagal menyimpan pengumuman.'),
  })

  const deleteAnn = useMutation({
    mutationFn: (id: string) => adminApi.deleteAnnouncement(id),
    onSuccess: () => {
      setActionError(null)
      void queryClient.invalidateQueries({ queryKey: ['manage-announcements'] })
      void queryClient.invalidateQueries({ queryKey: ['home'] })
    },
    onError: (err) =>
      setActionError(err instanceof Error ? err.message : 'Gagal menghapus pengumuman.'),
  })

  const prodiList = prodiQuery.data ?? []
  const courseList = coursesQuery.data ?? []
  const annList = annQuery.data ?? []

  return (
    <div className="space-y-10">
      {actionError ? (
        <div
          role="alert"
          className="rounded border border-status-errorInk/30 bg-status-errorBg px-4 py-3 text-sm text-status-errorInk"
        >
          {actionError}
        </div>
      ) : null}
      {/* Prodi Section */}
      <section>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="font-serif text-xl font-semibold text-ink-primary">Program Studi</h2>
            <p className="text-sm text-ink-secondary">
              Daftar program studi yang digunakan sebagai filter seluruh katalog.
            </p>
          </div>
          <button
            type="button"
            onClick={() => {
              setEditingProdi(null)
              setProdiCode('')
              setProdiName('')
              setProdiErr(null)
              setProdiModal(true)
            }}
            className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
          >
            <Plus aria-hidden="true" className="h-4 w-4" />
            <span>Tambah Prodi</span>
          </button>
        </div>

        <div className="mt-4">
          {prodiQuery.isLoading ? (
            <LoadingState label="Memuat program studi..." />
          ) : prodiQuery.isError ? (
            <ErrorState message="Gagal memuat program studi." onRetry={() => void prodiQuery.refetch()} />
          ) : prodiList.length === 0 ? (
            <EmptyState title="Belum ada program studi" description="Tambahkan program studi baru." />
          ) : (
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Kode
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Nama Program Studi
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {prodiList.map((p) => (
                    <tr key={p.id} className="hover:bg-subtle/40">
                      <td className="px-4 py-3 font-mono text-xs font-medium text-ink-primary">
                        {p.code}
                      </td>
                      <td className="px-4 py-3 font-medium text-ink-primary">{p.name}</td>
                      <td className="px-4 py-3 text-right">
                        <div className="flex justify-end gap-1.5">
                          <button
                            type="button"
                            onClick={() => {
                              setEditingProdi(p)
                              setProdiCode(p.code)
                              setProdiName(p.name)
                              setProdiErr(null)
                              setProdiModal(true)
                            }}
                            aria-label={`Edit prodi ${p.name}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium hover:bg-subtle"
                          >
                            <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Edit</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              if (window.confirm(`Hapus prodi "${p.name}"?`)) {
                                setActionError(null)
                                deleteProdi.mutate(p.id)
                              }
                            }}
                            aria-label={`Hapus prodi ${p.name}`}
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
          )}
        </div>
      </section>

      {/* Courses Section */}
      <section>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="font-serif text-xl font-semibold text-ink-primary">Mata Kuliah</h2>
            <p className="text-sm text-ink-secondary">
              Referensi mata kuliah untuk pengelompokan Bahan Ajar.
            </p>
          </div>
          <button
            type="button"
            onClick={() => {
              setEditingCourse(null)
              setCourseProdiId(prodiList[0]?.id ?? '')
              setCourseCode('')
              setCourseName('')
              setCourseSemester('1')
              setCourseErr(null)
              setCourseModal(true)
            }}
            className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
          >
            <Plus aria-hidden="true" className="h-4 w-4" />
            <span>Tambah Mata Kuliah</span>
          </button>
        </div>

        <div className="mt-4">
          {coursesQuery.isLoading ? (
            <LoadingState label="Memuat mata kuliah..." />
          ) : coursesQuery.isError ? (
            <ErrorState message="Gagal memuat mata kuliah." onRetry={() => void coursesQuery.refetch()} />
          ) : courseList.length === 0 ? (
            <EmptyState title="Belum ada mata kuliah" description="Tambahkan mata kuliah baru." />
          ) : (
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Kode
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Nama Mata Kuliah
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Prodi
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Sem
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {courseList.map((c) => (
                    <tr key={c.id} className="hover:bg-subtle/40">
                      <td className="px-4 py-3 font-mono text-xs font-medium text-ink-primary">
                        {c.code}
                      </td>
                      <td className="px-4 py-3 font-medium text-ink-primary">{c.name}</td>
                      <td className="px-4 py-3 text-xs text-ink-secondary">{c.prodi_name || '-'}</td>
                      <td className="px-4 py-3 text-right font-mono tabular-nums">{c.semester}</td>
                      <td className="px-4 py-3 text-right">
                        <div className="flex justify-end gap-1.5">
                          <button
                            type="button"
                            onClick={() => {
                              setEditingCourse(c)
                              setCourseProdiId(c.prodi_id)
                              setCourseCode(c.code)
                              setCourseName(c.name)
                              setCourseSemester(String(c.semester))
                              setCourseErr(null)
                              setCourseModal(true)
                            }}
                            aria-label={`Edit mata kuliah ${c.name}`}
                            className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium hover:bg-subtle"
                          >
                            <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                            <span>Edit</span>
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              if (window.confirm(`Hapus mata kuliah "${c.name}"?`)) {
                                setActionError(null)
                                deleteCourse.mutate(c.id)
                              }
                            }}
                            aria-label={`Hapus mata kuliah ${c.name}`}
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
          )}
        </div>
      </section>

      {/* Announcements Section */}
      <section>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="font-serif text-xl font-semibold text-ink-primary">
              Pengumuman Beranda
            </h2>
            <p className="text-sm text-ink-secondary">
              Kelola pengumuman singkat yang ditampilkan di halaman Beranda.
            </p>
          </div>
          <button
            type="button"
            onClick={() => {
              setEditingAnn(null)
              setAnnTitle('')
              setAnnContent('')
              setAnnPublished(true)
              setAnnErr(null)
              setAnnModal(true)
            }}
            className="inline-flex min-h-[44px] items-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
          >
            <Plus aria-hidden="true" className="h-4 w-4" />
            <span>Buat Pengumuman</span>
          </button>
        </div>

        <div className="mt-4">
          {annQuery.isLoading ? (
            <LoadingState label="Memuat pengumuman..." />
          ) : annQuery.isError ? (
            <ErrorState message="Gagal memuat pengumuman." onRetry={() => void annQuery.refetch()} />
          ) : annList.length === 0 ? (
            <EmptyState title="Belum ada pengumuman" description="Buat pengumuman pertama Anda." />
          ) : (
            <ul className="divide-y divide-hairline rounded border border-hairline bg-surface">
              {annList.map((a) => (
                <li key={a.id} className="flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <Badge variant={a.is_published ? 'ebook' : 'neutral'}>
                        {a.is_published ? 'Terbit' : 'Draf'}
                      </Badge>
                      <span className="font-mono text-xs text-ink-secondary">
                        {formatDateId(a.created_at)}
                      </span>
                    </div>
                    <p className="mt-1 font-serif font-semibold text-ink-primary">{a.title}</p>
                    <p className="mt-0.5 line-clamp-2 text-sm text-ink-secondary">{a.content}</p>
                  </div>
                  <div className="flex shrink-0 gap-1.5">
                    <button
                      type="button"
                      onClick={() => {
                        setEditingAnn(a)
                        setAnnTitle(a.title)
                        setAnnContent(a.content)
                        setAnnPublished(a.is_published)
                        setAnnErr(null)
                        setAnnModal(true)
                      }}
                      aria-label={`Edit pengumuman ${a.title}`}
                      className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-xs font-medium hover:bg-subtle"
                    >
                      <Pencil aria-hidden="true" className="h-3.5 w-3.5" />
                      <span>Edit</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        if (window.confirm(`Hapus pengumuman "${a.title}"?`)) {
                          setActionError(null)
                          deleteAnn.mutate(a.id)
                        }
                      }}
                      aria-label={`Hapus pengumuman ${a.title}`}
                      className="inline-flex min-h-[44px] items-center gap-1 rounded border border-status-errorInk/30 bg-surface px-3 text-xs font-medium text-status-errorInk hover:bg-status-errorBg"
                    >
                      <Trash2 aria-hidden="true" className="h-3.5 w-3.5" />
                      <span>Hapus</span>
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>

      {/* Modals */}
      <Modal
        open={prodiModal}
        onClose={() => setProdiModal(false)}
        title={editingProdi ? 'Edit Program Studi' : 'Tambah Program Studi'}
      >
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            setProdiErr(null)
            saveProdi.mutate()
          }}
          className="space-y-4"
        >
          {prodiErr ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {prodiErr}
            </div>
          ) : null}
          <div>
            <label htmlFor="m-prd-code" className="mb-1 block text-xs font-medium text-ink-secondary">
              Kode Prodi
            </label>
            <input
              id="m-prd-code"
              required
              value={prodiCode}
              onChange={(e) => setProdiCode(e.target.value)}
              placeholder="Contoh: TI"
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
            />
          </div>
          <div>
            <label htmlFor="m-prd-name" className="mb-1 block text-xs font-medium text-ink-secondary">
              Nama Program Studi
            </label>
            <input
              id="m-prd-name"
              required
              value={prodiName}
              onChange={(e) => setProdiName(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>
          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setProdiModal(false)}
              className="min-h-[44px] rounded border border-hairline px-4 text-sm font-medium hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saveProdi.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {saveProdi.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>

      <Modal
        open={courseModal}
        onClose={() => setCourseModal(false)}
        title={editingCourse ? 'Edit Mata Kuliah' : 'Tambah Mata Kuliah'}
      >
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            setCourseErr(null)
            saveCourse.mutate()
          }}
          className="space-y-4"
        >
          {courseErr ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {courseErr}
            </div>
          ) : null}
          <div>
            <label htmlFor="m-crs-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi
            </label>
            <select
              id="m-crs-prodi"
              required
              value={courseProdiId}
              onChange={(e) => setCourseProdiId(e.target.value)}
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
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label htmlFor="m-crs-code" className="mb-1 block text-xs font-medium text-ink-secondary">
                Kode MK
              </label>
              <input
                id="m-crs-code"
                required
                value={courseCode}
                onChange={(e) => setCourseCode(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>
            <div>
              <label htmlFor="m-crs-sem" className="mb-1 block text-xs font-medium text-ink-secondary">
                Semester
              </label>
              <input
                id="m-crs-sem"
                type="number"
                required
                min={1}
                max={14}
                value={courseSemester}
                onChange={(e) => setCourseSemester(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm"
              />
            </div>
          </div>
          <div>
            <label htmlFor="m-crs-name" className="mb-1 block text-xs font-medium text-ink-secondary">
              Nama Mata Kuliah
            </label>
            <input
              id="m-crs-name"
              required
              value={courseName}
              onChange={(e) => setCourseName(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>
          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setCourseModal(false)}
              className="min-h-[44px] rounded border border-hairline px-4 text-sm font-medium hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saveCourse.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {saveCourse.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>

      <Modal
        open={annModal}
        onClose={() => setAnnModal(false)}
        title={editingAnn ? 'Edit Pengumuman' : 'Buat Pengumuman'}
      >
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            setAnnErr(null)
            saveAnn.mutate()
          }}
          className="space-y-4"
        >
          {annErr ? (
            <div role="alert" className="rounded bg-status-errorBg px-3 py-2 text-sm text-status-errorInk">
              {annErr}
            </div>
          ) : null}
          <div>
            <label htmlFor="m-ann-title" className="mb-1 block text-xs font-medium text-ink-secondary">
              Judul Pengumuman
            </label>
            <input
              id="m-ann-title"
              required
              value={annTitle}
              onChange={(e) => setAnnTitle(e.target.value)}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm"
            />
          </div>
          <div>
            <label htmlFor="m-ann-body" className="mb-1 block text-xs font-medium text-ink-secondary">
              Isi Pengumuman
            </label>
            <textarea
              id="m-ann-body"
              required
              rows={4}
              value={annContent}
              onChange={(e) => setAnnContent(e.target.value)}
              className="w-full rounded border border-hairline bg-surface p-3 text-sm"
            />
          </div>
          <label className="flex min-h-[44px] cursor-pointer items-center gap-2 text-sm text-ink-primary">
            <input
              type="checkbox"
              checked={annPublished}
              onChange={(e) => setAnnPublished(e.target.checked)}
              className="h-4 w-4 accent-accent-primary"
            />
            <span>Publikasikan di halaman Beranda</span>
          </label>
          <div className="flex justify-end gap-2 border-t border-hairline pt-4">
            <button
              type="button"
              onClick={() => setAnnModal(false)}
              className="min-h-[44px] rounded border border-hairline px-4 text-sm font-medium hover:bg-subtle"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={saveAnn.isPending}
              className="min-h-[44px] rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover disabled:opacity-60"
            >
              {saveAnn.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
