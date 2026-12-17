import { useEffect, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Download, Eye, Lock, Search } from 'lucide-react'
import { Link, useLocation, useSearchParams } from 'react-router-dom'
import { downloadApi, downloadProtectedFile } from '../api/catalog'
import { BookmarkButton } from '../components/BookmarkButton'
import { PdfViewer } from '../components/PdfViewer'
import { Badge } from '../components/ui/Badge'
import { Modal } from '../components/ui/Modal'
import { Pagination } from '../components/ui/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/States'
import { useAuth } from '../context/AuthContext'
import type { DownloadCategory, DownloadItem } from '../types/api'
import {
  DOWNLOAD_CATEGORY_LABELS,
  formatDateId,
  formatFileSize,
  formatMimeLabel,
} from '../utils/format'

const CATEGORY_TABS: Array<{ value: '' | DownloadCategory; label: string }> = [
  { value: '', label: 'Semua' },
  { value: 'template', label: 'Template' },
  { value: 'guideline', label: 'Pedoman' },
  { value: 'form', label: 'Formulir' },
  { value: 'calendar', label: 'Kalender' },
]

export function DownloadsPage() {
  const { isAuthenticated } = useAuth()
  const location = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()

  const rawCategory = searchParams.get('category')
  const category: '' | DownloadCategory =
    rawCategory === 'template' ||
    rawCategory === 'guideline' ||
    rawCategory === 'form' ||
    rawCategory === 'calendar'
      ? rawCategory
      : ''
  const q = searchParams.get('q') ?? ''
  const page = Math.max(1, Number(searchParams.get('page') ?? '1') || 1)

  const [draftQuery, setDraftQuery] = useState(q)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)
  const [downloadErr, setDownloadErr] = useState<string | null>(null)
  const [previewItem, setPreviewItem] = useState<DownloadItem | null>(null)

  useEffect(() => {
    setDraftQuery(q)
  }, [q])

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['downloads', { category, q, page }],
    queryFn: () =>
      downloadApi.list({
        category: category || undefined,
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

  const handleDownload = async (item: DownloadItem) => {
    setDownloadErr(null)
    setDownloadingId(item.id)
    try {
      await downloadProtectedFile(
        'download',
        item.id,
        item.original_filename || `${item.title}.pdf`,
      )
      void refetch()
    } catch (err) {
      setDownloadErr(err instanceof Error ? err.message : 'Gagal mengunduh dokumen.')
    } finally {
      setDownloadingId(null)
    }
  }

  const resetFilters = () => {
    setDraftQuery('')
    setSearchParams({})
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">Pusat Unduhan</h1>
        <p className="mt-1 max-w-reading text-sm text-ink-secondary">
          Dokumen resmi kampus meliputi template penulisan, buku pedoman, formulir akademik, dan
          kalender akademik.
        </p>

        {/* Category Tabs */}
        <div role="tablist" aria-label="Kategori dokumen" className="mt-5 flex flex-wrap gap-2">
          {CATEGORY_TABS.map((tab) => (
            <button
              key={tab.value || 'all'}
              type="button"
              role="tab"
              aria-selected={category === tab.value}
              onClick={() => updateParams({ category: tab.value || null })}
              className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
                category === tab.value
                  ? 'border-accent-primary bg-accent-primary text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>

        <form onSubmit={handleSearchSubmit} className="mt-5 flex max-w-xl gap-2">
          <div className="relative flex-1">
            <label htmlFor="dwn-search" className="sr-only">
              Cari dokumen pusat unduhan
            </label>
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            />
            <input
              id="dwn-search"
              type="search"
              value={draftQuery}
              onChange={(e) => setDraftQuery(e.target.value)}
              placeholder="Cari nama template, pedoman, atau formulir..."
              className="min-h-[44px] w-full rounded border border-hairline bg-surface pl-9 pr-3 text-sm text-ink-primary focus:border-accent-primary"
            />
          </div>
          <button
            type="submit"
            className="inline-flex min-h-[44px] items-center rounded bg-accent-primary px-4 text-sm font-medium text-white hover:bg-accent-hover"
          >
            Cari
          </button>
        </form>
      </header>

      {downloadErr ? (
        <p
          role="alert"
          className="mt-4 rounded border border-status-errorInk/30 bg-status-errorBg px-4 py-3 text-sm text-status-errorInk"
        >
          {downloadErr}
        </p>
      ) : null}

      <div className="mt-6">
        {isLoading ? (
          <LoadingState label="Memuat daftar dokumen resmi..." />
        ) : isError ? (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat pusat unduhan.'}
            onRetry={() => void refetch()}
          />
        ) : !data || data.data.length === 0 ? (
          <EmptyState
            title="Belum ada dokumen yang sesuai"
            description="Tidak ditemukan dokumen di kategori atau kata kunci ini."
            action={
              <button
                type="button"
                onClick={resetFilters}
                className="inline-flex min-h-[44px] items-center rounded border border-hairline bg-surface px-4 text-sm font-medium text-ink-primary hover:bg-subtle"
              >
                Lihat Semua Dokumen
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
                      Nama Dokumen &amp; Kategori
                    </th>
                    <th scope="col" className="hidden px-4 py-3 md:table-cell">
                      Format &amp; Ukuran
                    </th>
                    <th scope="col" className="hidden px-4 py-3 sm:table-cell text-right">
                      Diunduh
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Aksi
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-hairline">
                  {data.data.map((item) => (
                    <tr key={item.id} className="transition-colors hover:bg-subtle/40">
                      <td className="px-4 py-3.5 align-top">
                        <div className="flex flex-wrap items-center gap-2">
                          <Badge variant="neutral">
                            {DOWNLOAD_CATEGORY_LABELS[item.category]}
                          </Badge>
                          {item.version_label ? (
                            <span className="font-mono text-xs text-ink-secondary">
                              {item.version_label}
                            </span>
                          ) : null}
                          <span className="text-xs text-ink-secondary">
                            {formatDateId(item.updated_at)}
                          </span>
                        </div>
                        <p className="mt-1.5 font-serif text-[17px] font-semibold text-ink-primary">
                          {item.title}
                        </p>
                        {item.description ? (
                          <p className="mt-1 max-w-reading text-sm text-ink-secondary">
                            {item.description}
                          </p>
                        ) : null}
                      </td>

                      <td className="hidden px-4 py-3.5 align-top font-mono text-xs text-ink-primary md:table-cell">
                        <p>{formatMimeLabel(item.file_mime, item.original_filename)}</p>
                        <p className="mt-0.5 tabular-nums text-ink-secondary">
                          {formatFileSize(item.file_size)}
                        </p>
                      </td>

                      <td className="hidden px-4 py-3.5 text-right align-top font-mono tabular-nums text-ink-primary sm:table-cell">
                        {item.download_count}
                      </td>

                      <td className="px-4 py-3.5 text-right align-top">
                        <div className="flex flex-wrap items-center justify-end gap-2">
                          {isAuthenticated ? (
                            <>
                              {item.file_mime === 'application/pdf' ? (
                                <button
                                  type="button"
                                  onClick={() => setPreviewItem(item)}
                                  className="inline-flex min-h-[44px] items-center gap-1.5 rounded border border-hairline bg-surface px-3.5 text-xs font-medium text-ink-primary transition-colors hover:bg-subtle"
                                >
                                  <Eye aria-hidden="true" className="h-3.5 w-3.5" />
                                  <span>Pratinjau</span>
                                </button>
                              ) : null}
                              <button
                                type="button"
                                onClick={() => void handleDownload(item)}
                                disabled={downloadingId === item.id}
                                className="inline-flex min-h-[44px] items-center gap-1.5 rounded bg-accent-primary px-3.5 text-xs font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
                              >
                                <Download aria-hidden="true" className="h-3.5 w-3.5" />
                                <span>
                                  {downloadingId === item.id ? 'Mengunduh...' : 'Unduh'}
                                </span>
                              </button>
                              <BookmarkButton
                                itemType="download"
                                itemId={item.id}
                                className="min-h-[44px] px-3 text-xs"
                              />
                            </>
                          ) : (
                            <Link
                              to="/login"
                              state={{ from: location }}
                              className="inline-flex min-h-[44px] items-center gap-1.5 rounded border border-hairline bg-surface px-3 text-xs font-medium text-ink-primary hover:bg-subtle"
                            >
                              <Lock aria-hidden="true" className="h-3.5 w-3.5" />
                              <span>Masuk untuk Unduh</span>
                            </Link>
                          )}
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
      <Modal
        open={Boolean(previewItem)}
        onClose={() => setPreviewItem(null)}
        title={previewItem ? `Pratinjau: ${previewItem.title}` : 'Pratinjau Dokumen'}
        maxWidthClass="max-w-4xl"
      >
        {previewItem ? (
          <PdfViewer
            resourceType="download"
            resourceId={previewItem.id}
            filename={previewItem.original_filename}
            allowDownload={true}
          />
        ) : null}
      </Modal>
    </div>
  )
}
