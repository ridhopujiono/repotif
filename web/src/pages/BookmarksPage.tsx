import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Trash2 } from 'lucide-react'
import { bookmarkApi } from '../api/catalog'
import { Badge } from '../components/ui/Badge'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import type { CatalogResourceType } from '../types/api'
import { formatDateId, getDetailRoute, RESOURCE_TYPE_LABELS } from '../utils/format'

const BOOKMARK_FILTERS: Array<{ value: '' | CatalogResourceType; label: string }> = [
  { value: '', label: 'Semua' },
  { value: 'library', label: 'Perpustakaan' },
  { value: 'journal', label: 'Jurnal' },
  { value: 'thesis', label: 'Skripsi' },
  { value: 'download', label: 'Pusat Unduhan' },
]

export function BookmarksPage() {
  const [filterType, setFilterType] = useState<'' | CatalogResourceType>('')
  const queryClient = useQueryClient()

  const { data: bookmarks = [], isLoading, isError, error, refetch } = useQuery({
    queryKey: ['bookmarks', filterType],
    queryFn: () => bookmarkApi.list(filterType || undefined),
  })

  const removeMutation = useMutation({
    mutationFn: ({ itemType, itemId }: { itemType: CatalogResourceType; itemId: string }) =>
      bookmarkApi.remove(itemType, itemId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['bookmarks'] })
    },
  })

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">Bookmark Saya</h1>
        <p className="mt-1 text-sm text-ink-secondary">
          Daftar koleksi referensi yang Anda simpan untuk diakses kembali dengan cepat.
        </p>

        <div role="tablist" aria-label="Filter tipe bookmark" className="mt-5 flex flex-wrap gap-2">
          {BOOKMARK_FILTERS.map((f) => (
            <button
              key={f.value || 'all'}
              type="button"
              role="tab"
              aria-selected={filterType === f.value}
              onClick={() => setFilterType(f.value)}
              className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
                filterType === f.value
                  ? 'border-accent-primary bg-accent-primary text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {f.label}
            </button>
          ))}
        </div>
      </header>

      <div className="mt-6">
        {isLoading ? (
          <LoadingState label="Memuat daftar bookmark..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat bookmark Anda.'}
            onRetry={() => void refetch()}
          />
        ) : bookmarks.length === 0 ? (
          <EmptyState
            title="Belum ada koleksi tersimpan"
            description="Simpan buku, bahan ajar, jurnal, atau skripsi dari halaman detail untuk menampilkannya di sini."
            action={
              <Link
                to="/cari"
                className="inline-flex min-h-[44px] items-center rounded bg-accent-primary px-5 text-sm font-medium text-white hover:bg-accent-hover"
              >
                Telusuri Katalog
              </Link>
            }
          />
        ) : (
          <ul className="divide-y divide-hairline rounded border border-hairline bg-surface">
            {bookmarks.map((bm) => {
              const target = getDetailRoute(bm.item_type, bm.item_id)
              return (
                <li
                  key={bm.id}
                  className="flex flex-col gap-3 px-4 py-4 transition-colors hover:bg-subtle/40 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="neutral">
                        {RESOURCE_TYPE_LABELS[bm.item_type] ?? bm.item_type}
                      </Badge>
                      <span className="text-xs text-ink-secondary">
                        Disimpan {formatDateId(bm.created_at)}
                      </span>
                    </div>

                    <Link
                      to={target}
                      className="mt-1.5 block font-serif text-lg font-semibold leading-snug text-ink-primary hover:text-accent-primary hover:underline"
                    >
                      {bm.title || 'Koleksi Tersimpan'}
                    </Link>

                    <p className="mt-1 text-sm text-ink-secondary">
                      {bm.author || '-'}
                      {bm.prodi_name ? ` • ${bm.prodi_name}` : ''}
                      {bm.year ? (
                        <>
                          {' • '}
                          <span className="font-mono tabular-nums">{bm.year}</span>
                        </>
                      ) : null}
                    </p>
                  </div>

                  <div className="flex shrink-0 items-center gap-2">
                    <Link
                      to={target}
                      className="inline-flex min-h-[44px] items-center rounded border border-hairline bg-surface px-3.5 text-xs font-medium text-ink-primary hover:bg-subtle"
                    >
                      Buka
                    </Link>
                    <button
                      type="button"
                      onClick={() =>
                        removeMutation.mutate({ itemType: bm.item_type, itemId: bm.item_id })
                      }
                      disabled={removeMutation.isPending}
                      aria-label={`Hapus bookmark ${bm.title ?? ''}`}
                      className="inline-flex min-h-[44px] items-center gap-1.5 rounded border border-status-errorInk/30 bg-surface px-3 text-xs font-medium text-status-errorInk transition-colors hover:bg-status-errorBg disabled:opacity-60"
                    >
                      <Trash2 aria-hidden="true" className="h-3.5 w-3.5" />
                      <span>Hapus</span>
                    </button>
                  </div>
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </div>
  )
}
