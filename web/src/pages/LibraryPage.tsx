import { useEffect, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { MapPin, Search } from 'lucide-react'
import { libraryApi, masterApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { Pagination } from '../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import type { LibraryItemType } from '../types/api'
import { formatFileSize, formatMimeLabel } from '../utils/format'

export function LibraryPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const activeTab: LibraryItemType =
    searchParams.get('tab') === 'teaching_material' ? 'teaching_material' : 'book'
  const prodiId = searchParams.get('prodi_id') ?? ''
  const courseId = searchParams.get('course_id') ?? ''
  const year = searchParams.get('year') ?? ''
  const hasEbook = searchParams.get('has_ebook') ?? ''
  const q = searchParams.get('q') ?? ''
  const page = Math.max(1, Number(searchParams.get('page') ?? '1') || 1)

  const [draftQuery, setDraftQuery] = useState(q)

  useEffect(() => {
    setDraftQuery(q)
  }, [q])

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data: courses = [] } = useQuery({
    queryKey: ['courses', prodiId],
    queryFn: () => masterApi.listCourses(prodiId ? { prodi_id: prodiId } : undefined),
    enabled: activeTab === 'teaching_material',
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: [
      'library',
      { activeTab, prodiId, courseId, year, hasEbook, q, page },
    ],
    queryFn: () =>
      libraryApi.list({
        item_type: activeTab,
        prodi_id: prodiId || undefined,
        course_id: activeTab === 'teaching_material' && courseId ? courseId : undefined,
        year: year || undefined,
        has_ebook:
          activeTab === 'book' && hasEbook === 'true'
            ? true
            : activeTab === 'book' && hasEbook === 'false'
              ? false
              : undefined,
        q: q || undefined,
        page,
        per_page: 20,
      }),
  })

  const updateParams = (updates: Record<string, string | null>) => {
    const next = new URLSearchParams(searchParams)
    for (const [key, val] of Object.entries(updates)) {
      if (val === null || val === '') {
        next.delete(key)
      } else {
        next.set(key, val)
      }
    }
    if (!('page' in updates)) {
      next.delete('page')
    }
    setSearchParams(next)
  }

  const switchTab = (tab: LibraryItemType) => {
    const next = new URLSearchParams()
    next.set('tab', tab)
    if (q) next.set('q', q)
    if (prodiId) next.set('prodi_id', prodiId)
    setSearchParams(next)
  }

  const handleSearchSubmit = (e: FormEvent) => {
    e.preventDefault()
    updateParams({ q: draftQuery.trim() || null })
  }

  const resetFilters = () => {
    setDraftQuery('')
    setSearchParams({ tab: activeTab })
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">
          Perpustakaan &amp; Bahan Ajar
        </h1>
        <p className="mt-1 max-w-reading text-sm text-ink-secondary">
          Jelajahi koleksi buku fisik beserta lokasi rak, e-book digital, serta materi perkuliahan
          per program studi dan mata kuliah.
        </p>

        {/* Tabs */}
        <div role="tablist" aria-label="Kategori perpustakaan" className="mt-5 flex gap-2">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'book'}
            onClick={() => switchTab('book')}
            className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
              activeTab === 'book'
                ? 'border-accent-primary bg-accent-primary text-white'
                : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
            }`}
          >
            Buku &amp; E-Book
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'teaching_material'}
            onClick={() => switchTab('teaching_material')}
            className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
              activeTab === 'teaching_material'
                ? 'border-accent-primary bg-accent-primary text-white'
                : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
            }`}
          >
            Bahan Ajar
          </button>
        </div>

        {/* Filter Toolbar */}
        <form onSubmit={handleSearchSubmit} className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
          <div className="lg:col-span-2">
            <label htmlFor="lib-search" className="mb-1 block text-xs font-medium text-ink-secondary">
              Kata Kunci
            </label>
            <div className="relative flex gap-2">
              <div className="relative flex-1">
                <Search
                  aria-hidden="true"
                  className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
                />
                <input
                  id="lib-search"
                  type="search"
                  value={draftQuery}
                  onChange={(e) => setDraftQuery(e.target.value)}
                  placeholder={
                    activeTab === 'book'
                      ? 'Cari judul buku, penulis, atau ISBN...'
                      : 'Cari judul materi atau nama dosen...'
                  }
                  className="min-h-[44px] w-full rounded border border-hairline bg-surface pl-9 pr-3 text-sm text-ink-primary focus:border-accent-primary"
                />
              </div>
              <button
                type="submit"
                className="inline-flex min-h-[44px] items-center rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
              >
                Cari
              </button>
            </div>
          </div>

          <div>
            <label htmlFor="lib-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi
            </label>
            <select
              id="lib-prodi"
              value={prodiId}
              onChange={(e) =>
                updateParams({
                  prodi_id: e.target.value || null,
                  course_id: null,
                })
              }
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
            >
              <option value="">Semua Prodi</option>
              {prodiList.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </div>

          {activeTab === 'teaching_material' ? (
            <div>
              <label htmlFor="lib-course" className="mb-1 block text-xs font-medium text-ink-secondary">
                Mata Kuliah
              </label>
              <select
                id="lib-course"
                value={courseId}
                onChange={(e) => updateParams({ course_id: e.target.value || null })}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
              >
                <option value="">Semua Mata Kuliah</option>
                {courses.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.code} - {c.name}
                  </option>
                ))}
              </select>
            </div>
          ) : (
            <div>
              <label htmlFor="lib-ebook" className="mb-1 block text-xs font-medium text-ink-secondary">
                Format Koleksi
              </label>
              <select
                id="lib-ebook"
                value={hasEbook}
                onChange={(e) => updateParams({ has_ebook: e.target.value || null })}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
              >
                <option value="">Semua Format</option>
                <option value="true">Tersedia E-Book (PDF)</option>
                <option value="false">Buku Fisik Saja</option>
              </select>
            </div>
          )}

          <div>
            <label htmlFor="lib-year" className="mb-1 block text-xs font-medium text-ink-secondary">
              Tahun
            </label>
            <input
              id="lib-year"
              type="number"
              min={1990}
              max={2100}
              value={year}
              onChange={(e) => updateParams({ year: e.target.value || null })}
              placeholder="Semua tahun"
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm text-ink-primary focus:border-accent-primary"
            />
          </div>
        </form>

        {(prodiId || courseId || year || hasEbook || q) ? (
          <div className="mt-3 flex justify-end">
            <button
              type="button"
              onClick={resetFilters}
              className="text-xs font-medium text-accent-primary hover:underline"
            >
              Reset Filter
            </button>
          </div>
        ) : null}
      </header>

      <div className="mt-6">
        {isLoading ? (
          <LoadingState
            label={
              activeTab === 'book' ? 'Memuat daftar buku dan e-book...' : 'Memuat daftar bahan ajar...'
            }
          />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat koleksi perpustakaan.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title={activeTab === 'book' ? 'Belum ada buku yang sesuai' : 'Belum ada bahan ajar yang sesuai'}
            description="Tidak ditemukan koleksi dengan kriteria filter saat ini. Atur ulang filter untuk melihat semua koleksi."
            action={
              <button
                type="button"
                onClick={resetFilters}
                className="inline-flex min-h-[44px] items-center rounded border border-hairline bg-surface px-4 text-sm font-medium text-ink-primary hover:bg-subtle"
              >
                Reset Filter
              </button>
            }
          />
        ) : (
          <>
            <div className="overflow-hidden rounded border border-hairline bg-surface">
              <ul className="divide-y divide-hairline">
                {data.data.map((item) => (
                  <li key={item.id} className="px-4 py-4 transition-colors hover:bg-subtle/50">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          {item.has_file ? (
                            <Badge variant="ebook">
                              {formatMimeLabel(item.file_mime, item.original_filename)}
                            </Badge>
                          ) : null}
                          {item.shelf_location ? (
                            <Badge variant="physical">
                              <MapPin aria-hidden="true" className="h-3 w-3" />
                              <span className="font-mono">{item.shelf_location}</span>
                            </Badge>
                          ) : null}
                          {item.item_type === 'teaching_material' && item.semester ? (
                            <Badge variant="neutral">Semester {item.semester}</Badge>
                          ) : null}
                        </div>

                        <Link
                          to={`/perpustakaan/${item.id}`}
                          className="mt-1.5 block font-serif text-lg font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                        >
                          {item.title}
                        </Link>

                        <p className="mt-1 text-sm text-ink-secondary">
                          {item.author_name}
                          {item.prodi_name ? ` • ${item.prodi_name}` : ''}
                          {item.course_name
                            ? ` • ${item.course_code ? `${item.course_code} ` : ''}${item.course_name}`
                            : ''}
                        </p>

                        {item.isbn ? (
                          <p className="mt-1 font-mono text-xs text-ink-secondary">
                            ISBN: {item.isbn}
                          </p>
                        ) : null}
                      </div>

                      <div className="flex shrink-0 items-center justify-between gap-4 sm:flex-col sm:items-end sm:gap-1.5">
                        <span className="font-mono text-sm font-medium tabular-nums text-ink-primary">
                          {item.year}
                        </span>
                        {item.has_file && item.file_size ? (
                          <span className="font-mono text-xs tabular-nums text-ink-secondary">
                            {formatFileSize(item.file_size)}
                          </span>
                        ) : null}
                        <Link
                          to={`/perpustakaan/${item.id}`}
                          className="text-sm font-medium text-accent-primary hover:underline"
                        >
                          Lihat Detail
                        </Link>
                      </div>
                    </div>
                  </li>
                ))}
              </ul>
            </div>

            <Pagination
              meta={data.meta}
              onPageChange={(nextPage) => updateParams({ page: String(nextPage) })}
              className="mt-6"
            />
          </>
        )}
      </div>
    </div>
  )
}
