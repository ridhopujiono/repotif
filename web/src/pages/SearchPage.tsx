import { useEffect, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { Lock, Search } from 'lucide-react'
import { homeApi, masterApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { Pagination } from '../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import { getDetailRoute, RESOURCE_TYPE_LABELS } from '../utils/format'

const TYPE_OPTIONS = [
  { value: 'all', label: 'Semua Koleksi' },
  { value: 'book', label: 'Buku & E-Book' },
  { value: 'teaching_material', label: 'Bahan Ajar' },
  { value: 'journal', label: 'Jurnal' },
  { value: 'thesis', label: 'Skripsi' },
  { value: 'download', label: 'Pusat Unduhan' },
]

export function SearchPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const q = searchParams.get('q') ?? ''
  const type = searchParams.get('type') ?? 'all'
  const prodiId = searchParams.get('prodi_id') ?? ''
  const year = searchParams.get('year') ?? ''
  const sort = searchParams.get('sort') ?? (q ? 'relevance' : 'latest')
  const page = Math.max(1, Number(searchParams.get('page') ?? '1') || 1)

  const [draftQuery, setDraftQuery] = useState(q)

  useEffect(() => {
    setDraftQuery(q)
  }, [q])

  const { data: prodiList = [] } = useQuery({
    queryKey: ['prodi'],
    queryFn: () => masterApi.listProdi(),
  })

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['search', { q, type, prodiId, year, sort, page }],
    queryFn: () =>
      homeApi.search({
        q: q || undefined,
        type: type !== 'all' ? type : undefined,
        prodi_id: prodiId || undefined,
        year: year || undefined,
        sort,
        page,
        per_page: 20,
      }),
  })

  const updateParams = (updates: Record<string, string | null>) => {
    const next = new URLSearchParams(searchParams)
    for (const [key, val] of Object.entries(updates)) {
      if (val === null || val === '' || (key === 'type' && val === 'all')) {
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

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    updateParams({ q: draftQuery.trim() || null })
  }

  const resetFilters = () => {
    setDraftQuery('')
    setSearchParams({})
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <div className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">
          Pencarian Katalog Global
        </h1>
        <p className="mt-1 text-sm text-ink-secondary">
          Telusuri seluruh koleksi perpustakaan, bahan ajar, jurnal, skripsi, dan dokumen resmi.
        </p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-3 sm:flex-row">
          <div className="relative flex-1">
            <label htmlFor="search-page-input" className="sr-only">
              Kata kunci
            </label>
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            />
            <input
              id="search-page-input"
              type="search"
              value={draftQuery}
              onChange={(e) => setDraftQuery(e.target.value)}
              placeholder="Cari judul, penulis, abstrak, NIM, ISBN, atau DOI..."
              className="min-h-[44px] w-full rounded border border-hairline bg-surface pl-10 pr-3.5 text-sm text-ink-primary focus:border-accent-primary"
            />
          </div>
          <button
            type="submit"
            className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-6 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
          >
            Cari
          </button>
        </form>

        {/* Filter Toolbar */}
        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <label htmlFor="filter-type" className="mb-1 block text-xs font-medium text-ink-secondary">
              Jenis Koleksi
            </label>
            <select
              id="filter-type"
              value={type}
              onChange={(e) => updateParams({ type: e.target.value })}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
            >
              {TYPE_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label htmlFor="filter-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi
            </label>
            <select
              id="filter-prodi"
              value={prodiId}
              onChange={(e) => updateParams({ prodi_id: e.target.value || null })}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
            >
              <option value="">Semua Program Studi</option>
              {prodiList.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label htmlFor="filter-year" className="mb-1 block text-xs font-medium text-ink-secondary">
              Tahun
            </label>
            <input
              id="filter-year"
              type="number"
              min={1990}
              max={2100}
              value={year}
              onChange={(e) => updateParams({ year: e.target.value || null })}
              placeholder="Contoh: 2025"
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm text-ink-primary focus:border-accent-primary"
            />
          </div>

          <div>
            <label htmlFor="filter-sort" className="mb-1 block text-xs font-medium text-ink-secondary">
              Urutkan
            </label>
            <select
              id="filter-sort"
              value={sort}
              onChange={(e) => updateParams({ sort: e.target.value })}
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
            >
              {q ? <option value="relevance">Paling Relevan</option> : null}
              <option value="latest">Terbaru</option>
              <option value="oldest">Terlama</option>
              <option value="popular_views">Paling Banyak Dilihat</option>
              <option value="popular_downloads">Paling Banyak Diunduh</option>
            </select>
          </div>
        </div>

        {(q || type !== 'all' || prodiId || year) ? (
          <div className="mt-3 flex items-center justify-between text-xs text-ink-secondary">
            <span>
              {data ? `Ditemukan ${data.meta.total} hasil` : 'Menelusuri indeks...'}
              {q ? ` untuk "${q}"` : ''}
            </span>
            <button
              type="button"
              onClick={resetFilters}
              className="font-medium text-accent-primary hover:underline"
            >
              Reset Filter
            </button>
          </div>
        ) : null}
      </div>

      <div className="mt-6">
        {isLoading ? (
          <LoadingState label="Menelusuri indeks katalog..." />
        ) : isError ? (
          <ErrorState
            message={
              error instanceof Error ? error.message : 'Gagal menjalankan pencarian katalog.'
            }
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Tidak ada hasil yang cocok"
            description="Coba ubah kata kunci atau atur ulang filter Program Studi, Tahun, dan Jenis Koleksi."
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
            <ul className="divide-y divide-hairline rounded border border-hairline bg-surface">
              {data.data.map((item) => {
                const detailRoute = getDetailRoute(item.resource_type, item.id)
                const typeLabel = RESOURCE_TYPE_LABELS[item.resource_type] ?? item.resource_type
                return (
                  <li key={`${item.resource_type}-${item.id}`} className="px-4 py-4 transition-colors hover:bg-subtle/50">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <Badge variant="neutral">{typeLabel}</Badge>
                          {item.resource_type === 'thesis' && !item.is_downloadable ? (
                            <Badge variant="readonly">
                              <Lock aria-hidden="true" className="h-3 w-3" />
                              <span>Read-Only</span>
                            </Badge>
                          ) : null}
                        </div>

                        <Link
                          to={detailRoute}
                          className="mt-1.5 block font-serif text-lg font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                        >
                          {item.title}
                        </Link>

                        <p className="mt-1 text-sm text-ink-secondary">
                          {item.author}
                          {item.prodi_name ? ` • ${item.prodi_name}` : ''}
                        </p>

                        {item.snippet ? (
                          <p className="mt-2 line-clamp-2 max-w-reading text-sm text-ink-secondary">
                            {item.snippet}
                          </p>
                        ) : null}
                      </div>

                      <div className="flex shrink-0 items-center gap-4 text-xs text-ink-secondary sm:flex-col sm:items-end sm:gap-1.5">
                        <span className="font-mono text-sm font-medium tabular-nums text-ink-primary">
                          {item.year > 0 ? item.year : '-'}
                        </span>
                        <span className="font-mono tabular-nums">
                          {item.view_count} dilihat • {item.download_count} unduh
                        </span>
                        <Link
                          to={detailRoute}
                          className="text-sm font-medium text-accent-primary hover:underline"
                        >
                          Lihat Detail
                        </Link>
                      </div>
                    </div>
                  </li>
                )
              })}
            </ul>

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
