import { useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router-dom'
import { Lock, Search } from 'lucide-react'
import { homeApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import { formatDateId, getDetailRoute, RESOURCE_TYPE_LABELS } from '../utils/format'

const SEARCH_SCOPES = [
  { value: 'all', label: 'Semua Koleksi' },
  { value: 'book', label: 'Buku & E-Book' },
  { value: 'teaching_material', label: 'Bahan Ajar' },
  { value: 'journal', label: 'Jurnal' },
  { value: 'thesis', label: 'Skripsi' },
  { value: 'download', label: 'Pusat Unduhan' },
] as const

export function HomePage() {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [scope, setScope] = useState('all')

  const {
    data: homeData,
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: ['home'],
    queryFn: () => homeApi.getHome(),
  })

  const handleSearch = (e: FormEvent) => {
    e.preventDefault()
    const params = new URLSearchParams()
    if (query.trim()) params.set('q', query.trim())
    if (scope !== 'all') params.set('type', scope)
    navigate(`/cari?${params.toString()}`)
  }

  const statItems = homeData
    ? [
        { label: 'Buku & E-Book', value: homeData.stats.total_books, to: '/perpustakaan?tab=book' },
        {
          label: 'Bahan Ajar',
          value: homeData.stats.total_teaching_materials,
          to: '/perpustakaan?tab=teaching_material',
        },
        { label: 'Jurnal Ilmiah', value: homeData.stats.total_journals, to: '/jurnal' },
        { label: 'Arsip Skripsi', value: homeData.stats.total_theses, to: '/skripsi' },
        { label: 'Pusat Unduhan', value: homeData.stats.total_downloads, to: '/unduhan' },
      ]
    : []

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-10">
      {/* Global Search Section */}
      <section className="border-b border-hairline pb-8">
        <div className="max-w-3xl">
          <h1 className="font-serif text-[28px] font-semibold leading-tight text-ink-primary sm:text-[32px]">
            Portal Repositori Akademik &amp; Perpustakaan Digital
          </h1>
          <p className="mt-2 max-w-reading text-sm leading-relaxed text-ink-secondary sm:text-base">
            Cari buku, e-book, bahan ajar mata kuliah, publikasi jurnal, arsip skripsi, serta
            dokumen pedoman kampus dalam satu indeks katalog.
          </p>
        </div>

        <form
          onSubmit={handleSearch}
          role="search"
          aria-label="Pencarian katalog global"
          className="mt-6 max-w-[720px]"
        >
          <div className="flex flex-col gap-2.5 sm:flex-row">
            <div className="relative flex-1">
              <label htmlFor="home-global-search" className="sr-only">
                Kata kunci pencarian
              </label>
              <Search
                aria-hidden="true"
                className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
              />
              <input
                id="home-global-search"
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Cari judul buku, jurnal, NIM, atau nama dosen..."
                className="min-h-[44px] w-full rounded border border-hairline bg-surface pl-10 pr-3.5 text-sm text-ink-primary placeholder:text-ink-secondary focus:border-accent-primary"
              />
            </div>

            <div className="sm:w-48">
              <label htmlFor="home-search-scope" className="sr-only">
                Cakupan koleksi
              </label>
              <select
                id="home-search-scope"
                value={scope}
                onChange={(e) => setScope(e.target.value)}
                className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 text-sm text-ink-primary focus:border-accent-primary"
              >
                {SEARCH_SCOPES.map((item) => (
                  <option key={item.value} value={item.value}>
                    {item.label}
                  </option>
                ))}
              </select>
            </div>

            <button
              type="submit"
              className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-6 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
            >
              Cari
            </button>
          </div>
        </form>
      </section>

      {isLoading ? (
        <div className="mt-8">
          <LoadingState label="Memuat ringkasan katalog dan pengumuman..." />
        </div>
      ) : isError ? (
        <div className="mt-8">
          <ErrorState
            message={
              error instanceof Error
                ? error.message
                : 'Gagal memuat data beranda. Periksa koneksi Anda.'
            }
            onRetry={() => void refetch()}
          />
        </div>
      ) : homeData ? (
        <>
          {/* Real Stats Strip */}
          <section aria-label="Ringkasan jumlah koleksi" className="mt-8">
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
              {statItems.map((item) => (
                <Link
                  key={item.label}
                  to={item.to}
                  className="group rounded border border-hairline bg-surface px-4 py-3.5 transition-colors hover:border-accent-primary/50 hover:bg-subtle/60"
                >
                  <p className="text-xs font-medium text-ink-secondary">{item.label}</p>
                  <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink-primary group-hover:text-accent-primary">
                    {item.value.toLocaleString('id-ID')}
                  </p>
                </Link>
              ))}
            </div>
          </section>

          {/* Main Asymmetric Grid: Recent Collections (Left) & Announcements (Right) */}
          <div className="mt-8 grid grid-cols-1 gap-8 lg:grid-cols-12">
            <section className="lg:col-span-8">
              <div className="flex items-baseline justify-between border-b border-hairline pb-3">
                <h2 className="font-serif text-xl font-semibold text-ink-primary">
                  Koleksi Terbaru
                </h2>
                <Link
                  to="/cari"
                  className="text-sm font-medium text-accent-primary hover:underline"
                >
                  Lihat seluruh indeks
                </Link>
              </div>

              {homeData.recent_collections.length === 0 ? (
                <div className="mt-4">
                  <EmptyState
                    title="Belum ada koleksi"
                    description="Katalog repositori belum memiliki entri yang dipublikasikan."
                  />
                </div>
              ) : (
                <ul className="divide-y divide-hairline rounded-b border-x border-b border-hairline bg-surface">
                  {homeData.recent_collections.map((item) => {
                    const detailPath = getDetailRoute(item.resource_type, item.id)
                    const typeLabel =
                      RESOURCE_TYPE_LABELS[item.resource_type] ?? item.resource_type
                    return (
                      <li key={`${item.resource_type}-${item.id}`} className="px-4 py-3.5 transition-colors hover:bg-subtle/50">
                        <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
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
                              to={detailPath}
                              className="mt-1.5 block font-serif text-[17px] font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                            >
                              {item.title}
                            </Link>

                            <p className="mt-1 text-sm text-ink-secondary">
                              {item.author}
                              {item.prodi_name ? ` • ${item.prodi_name}` : ''}
                            </p>
                          </div>

                          <div className="flex shrink-0 items-center gap-4 text-xs text-ink-secondary sm:flex-col sm:items-end sm:gap-1">
                            <span className="font-mono tabular-nums text-ink-primary">
                              {item.year > 0 ? item.year : '-'}
                            </span>
                            <span>{formatDateId(item.created_at)}</span>
                          </div>
                        </div>
                      </li>
                    )
                  })}
                </ul>
              )}
            </section>

            <aside className="lg:col-span-4">
              <div className="border-b border-hairline pb-3">
                <h2 className="font-serif text-xl font-semibold text-ink-primary">
                  Pengumuman Kampus
                </h2>
              </div>

              {homeData.announcements.length === 0 ? (
                <div className="mt-4">
                  <EmptyState
                    title="Tidak ada pengumuman"
                    description="Belum ada pengumuman perpustakaan atau akademik yang aktif saat ini."
                  />
                </div>
              ) : (
                <div className="divide-y divide-hairline rounded-b border-x border-b border-hairline bg-surface">
                  {homeData.announcements.map((ann) => (
                    <article key={ann.id} className="px-4 py-4">
                      <p className="font-mono text-xs text-ink-secondary">
                        {formatDateId(ann.created_at)}
                      </p>
                      <h3 className="mt-1 font-serif text-base font-semibold text-ink-primary">
                        {ann.title}
                      </h3>
                      <p className="mt-1.5 whitespace-pre-line text-sm leading-relaxed text-ink-secondary">
                        {ann.content}
                      </p>
                    </article>
                  ))}
                </div>
              )}
            </aside>
          </div>
        </>
      ) : null}
    </div>
  )
}
