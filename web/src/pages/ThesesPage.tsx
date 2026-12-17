import { useEffect, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { Lock, Search } from 'lucide-react'
import { masterApi, thesisApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { Pagination } from '../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'

export function ThesesPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const prodiId = searchParams.get('prodi_id') ?? ''
  const graduationYear = searchParams.get('graduation_year') ?? ''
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
    queryKey: ['theses', { prodiId, graduationYear, q, page }],
    queryFn: () =>
      thesisApi.list({
        prodi_id: prodiId || undefined,
        graduation_year: graduationYear || undefined,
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

  const resetFilters = () => {
    setDraftQuery('')
    setSearchParams({})
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">
          Repositori Skripsi Alumni
        </h1>
        <p className="mt-1 max-w-reading text-sm text-ink-secondary">
          Arsip tugas akhir dan skripsi alumni. Dokumen bertanda Read-Only hanya dapat dibaca
          melalui pratinjau PDF oleh Mahasiswa.
        </p>

        {/* Filter Toolbar */}
        <form onSubmit={handleSearchSubmit} className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <label htmlFor="ths-search" className="mb-1 block text-xs font-medium text-ink-secondary">
              Cari Skripsi
            </label>
            <div className="flex gap-2">
              <div className="relative flex-1">
                <Search
                  aria-hidden="true"
                  className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
                />
                <input
                  id="ths-search"
                  type="search"
                  value={draftQuery}
                  onChange={(e) => setDraftQuery(e.target.value)}
                  placeholder="Cari judul, nama mahasiswa, NIM, atau pembimbing..."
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
            <label htmlFor="ths-prodi" className="mb-1 block text-xs font-medium text-ink-secondary">
              Program Studi
            </label>
            <select
              id="ths-prodi"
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
            <label htmlFor="ths-year" className="mb-1 block text-xs font-medium text-ink-secondary">
              Tahun Lulus
            </label>
            <input
              id="ths-year"
              type="number"
              min={1990}
              max={2100}
              value={graduationYear}
              onChange={(e) => updateParams({ graduation_year: e.target.value || null })}
              placeholder="Semua tahun"
              className="min-h-[44px] w-full rounded border border-hairline bg-surface px-3 font-mono text-sm text-ink-primary focus:border-accent-primary"
            />
          </div>
        </form>

        {(prodiId || graduationYear || q) ? (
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
          <LoadingState label="Memuat arsip skripsi..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat arsip skripsi.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada skripsi yang cocok"
            description="Tidak ditemukan arsip skripsi untuk filter tahun lulus atau program studi ini. Atur ulang filter untuk melihat semua arsip."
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
            <div className="overflow-x-auto rounded border border-hairline bg-surface">
              <table className="w-full border-collapse text-left text-sm">
                <thead className="border-b border-hairline bg-subtle text-xs font-medium text-ink-secondary">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      Judul &amp; Penulis
                    </th>
                    <th scope="col" className="hidden px-4 py-3 md:table-cell">
                      NIM &amp; Pembimbing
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
                  {data.data.map((thesis) => (
                    <tr key={thesis.id} className="transition-colors hover:bg-subtle/40">
                      <td className="px-4 py-3.5 align-top">
                        <div className="flex flex-wrap items-center gap-2">
                          {!thesis.is_downloadable ? (
                            <Badge variant="readonly">
                              <Lock aria-hidden="true" className="h-3 w-3" />
                              <span>Read-Only</span>
                            </Badge>
                          ) : null}
                          {thesis.prodi_name ? (
                            <span className="text-xs text-ink-secondary">{thesis.prodi_name}</span>
                          ) : null}
                        </div>

                        <Link
                          to={`/skripsi/${thesis.id}`}
                          className="mt-1.5 block font-serif text-[17px] font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                        >
                          {thesis.title}
                        </Link>

                        <p className="mt-1 text-sm text-ink-secondary">
                          {thesis.author_name}
                          <span className="ml-2 font-mono text-xs md:hidden">({thesis.nim})</span>
                        </p>
                      </td>

                      <td className="hidden px-4 py-3.5 align-top text-xs text-ink-secondary md:table-cell">
                        <p className="font-mono font-medium text-ink-primary">{thesis.nim}</p>
                        <p className="mt-1">Pembimbing 1: {thesis.supervisor_1}</p>
                        {thesis.supervisor_2 ? (
                          <p className="mt-0.5">Pembimbing 2: {thesis.supervisor_2}</p>
                        ) : null}
                      </td>

                      <td className="px-4 py-3.5 text-right align-top font-mono tabular-nums text-ink-primary">
                        {thesis.graduation_year}
                      </td>

                      <td className="px-4 py-3.5 text-right align-top">
                        <Link
                          to={`/skripsi/${thesis.id}`}
                          className="inline-flex min-h-[44px] items-center px-1 font-medium text-accent-primary hover:underline"
                        >
                          Lihat Detail
                        </Link>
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
