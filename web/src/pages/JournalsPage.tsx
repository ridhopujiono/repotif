import { useEffect, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { ExternalLink, Search } from 'lucide-react'
import { journalApi, masterApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { Pagination } from '../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import type { Journal, JournalType } from '../types/api'

const JOURNAL_TABS: Array<{ value: '' | JournalType; label: string }> = [
  { value: '', label: 'Semua' },
  { value: 'internal_student', label: 'Jurnal Mahasiswa' },
  { value: 'external', label: 'Jurnal Eksternal' },
]

export function JournalsPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const rawType = searchParams.get('journal_type')
  const journalType: '' | JournalType =
    rawType === 'internal_student' || rawType === 'external' ? rawType : ''
  const prodiId = searchParams.get('prodi_id') ?? ''
  const year = searchParams.get('year') ?? ''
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

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['journals', { journalType, prodiId, year, q, page }],
    queryFn: () =>
      journalApi.list({
        journal_type: journalType || undefined,
        prodi_id: prodiId || undefined,
        year: year || undefined,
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

  const handleSearchSubmit = (e: FormEvent) => {
    e.preventDefault()
    updateParams({ q: draftQuery.trim() || null })
  }

  const handleExternalClick = async (journal: Journal) => {
    if (!journal.external_url) return
    try {
      const res = await journalApi.recordExternalClick(journal.id)
      window.open(res.external_url || journal.external_url, '_blank', 'noopener,noreferrer')
    } catch {
      window.open(journal.external_url, '_blank', 'noopener,noreferrer')
    }
  }

  const resetFilters = () => {
    setDraftQuery('')
    setSearchParams({})
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">Jurnal Ilmiah</h1>
        <p className="mt-1 max-w-reading text-sm text-ink-secondary">
          Indeks publikasi ilmiah mahasiswa dan referensi jurnal eksternal terindeks (DOI / URL
          penerbit).
        </p>

        {/* Tabs */}
        <div role="tablist" aria-label="Jenis jurnal" className="mt-5 flex flex-wrap gap-2">
          {JOURNAL_TABS.map((tab) => (
            <button
              key={tab.value || 'all'}
              type="button"
              role="tab"
              aria-selected={journalType === tab.value}
              onClick={() => updateParams({ journal_type: tab.value || null })}
              className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
                journalType === tab.value
                  ? 'border-accent-primary bg-accent-primary text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>

        {/* Filter Toolbar */}
        <form onSubmit={handleSearchSubmit} className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <label htmlFor="jrn-search" className="mb-1 block text-xs font-medium text-ink-secondary">
              Cari Jurnal
            </label>
            <div className="flex gap-2">
              <div className="relative flex-1">
                <Search
                  aria-hidden="true"
                  className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
                />
                <input
                  id="jrn-search"
                  type="search"
                  value={draftQuery}
                  onChange={(e) => setDraftQuery(e.target.value)}
                  placeholder="Cari judul artikel, penulis, kata kunci, atau DOI..."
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
            <label htmlFor="jrn-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi
            </label>
            <select
              id="jrn-prodi"
              value={prodiId}
              onChange={(e) => updateParams({ prodi_id: e.target.value || null })}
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

          <div>
            <label htmlFor="jrn-year" className="mb-1 block text-xs font-medium text-ink-secondary">
              Tahun Terbit
            </label>
            <input
              id="jrn-year"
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

        {(journalType || prodiId || year || q) ? (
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
          <LoadingState label="Memuat daftar jurnal..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat daftar jurnal.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada jurnal yang cocok"
            description="Tidak ada artikel jurnal yang sesuai dengan filter saat ini. Atur ulang filter untuk melihat semua publikasi."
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
            {/* Structured Editorial Table/List */}
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Judul &amp; Penulis
                    </th>
                    <th scope="col" className="hidden px-4 py-3 md:table-cell">
                      Sumber / Identitas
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
                  {data.data.map((journal) => (
                    <tr key={journal.id} className="transition-colors hover:bg-subtle/40">
                      <td className="px-4 py-3.5 align-top">
                        <div className="flex flex-wrap items-center gap-2">
                          {journal.journal_type === 'internal_student' ? (
                            <Badge variant="ebook">Internal PDF</Badge>
                          ) : (
                            <Badge variant="external">
                              <ExternalLink aria-hidden="true" className="h-3 w-3" />
                              <span>Eksternal</span>
                            </Badge>
                          )}
                          {journal.prodi_name ? (
                            <span className="text-xs text-ink-secondary">{journal.prodi_name}</span>
                          ) : null}
                        </div>

                        <Link
                          to={`/jurnal/${journal.id}`}
                          className="mt-1.5 block font-serif text-[17px] font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                        >
                          {journal.title}
                        </Link>
                        <p className="mt-1 text-sm text-ink-secondary">{journal.authors}</p>
                      </td>

                      <td className="hidden px-4 py-3.5 align-top text-xs text-ink-secondary md:table-cell">
                        {journal.publisher_journal ? (
                          <p className="font-medium text-ink-primary">{journal.publisher_journal}</p>
                        ) : null}
                        {journal.volume_issue ? (
                          <p className="mt-0.5 font-mono">{journal.volume_issue}</p>
                        ) : null}
                        {journal.doi ? (
                          <p className="mt-0.5 break-all font-mono">DOI: {journal.doi}</p>
                        ) : null}
                      </td>

                      <td className="px-4 py-3.5 text-right align-top font-mono tabular-nums text-ink-primary">
                        {journal.year}
                      </td>

                      <td className="px-4 py-3.5 text-right align-top">
                        <div className="flex flex-col items-end gap-1.5">
                          <Link
                            to={`/jurnal/${journal.id}`}
                            className="inline-flex min-h-[44px] items-center px-1 font-medium text-accent-primary hover:underline"
                          >
                            Detail
                          </Link>
                          {journal.journal_type === 'external' && journal.external_url ? (
                            <button
                              type="button"
                              onClick={() => void handleExternalClick(journal)}
                              className="inline-flex min-h-[44px] items-center gap-1 px-1 text-xs font-medium text-ink-primary hover:text-accent-primary hover:underline"
                            >
                              <ExternalLink aria-hidden="true" className="h-3.5 w-3.5" />
                              <span>Buka Tautan</span>
                            </button>
                          ) : null}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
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
