import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowLeft, Download, ExternalLink, Lock } from 'lucide-react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { downloadProtectedFile, journalApi } from '../api/catalog'
import { BookmarkButton } from '../components/BookmarkButton'
import { PdfViewer } from '../components/PdfViewer'
import { Badge } from '../components/ui/Badge'
import { ErrorState, LoadingState } from '../components/ui/States'
import { useAuth } from '../context/AuthContext'
import { formatFileSize, splitKeywords } from '../utils/format'

export function JournalDetailPage() {
  const { id = '' } = useParams()
  const { isAuthenticated } = useAuth()
  const location = useLocation()
  const [downloading, setDownloading] = useState(false)
  const [openingExternal, setOpeningExternal] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  const { data: journal, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['journal-detail', id],
    queryFn: () => journalApi.get(id),
    enabled: Boolean(id),
  })

  const handleDownload = async () => {
    if (!journal) return
    setActionError(null)
    setDownloading(true)
    try {
      await downloadProtectedFile(
        'journal',
        journal.id,
        journal.original_filename || `${journal.title}.pdf`,
      )
      void refetch()
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'Gagal mengunduh PDF jurnal.')
    } finally {
      setDownloading(false)
    }
  }

  const handleOpenExternal = async () => {
    if (!journal?.external_url) return
    setActionError(null)
    setOpeningExternal(true)
    try {
      const res = await journalApi.recordExternalClick(journal.id)
      window.open(res.external_url || journal.external_url, '_blank', 'noopener,noreferrer')
      void refetch()
    } catch {
      window.open(journal.external_url, '_blank', 'noopener,noreferrer')
    } finally {
      setOpeningExternal(false)
    }
  }

  const keywords = splitKeywords(journal?.keywords)

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <Link
        to="/jurnal"
        className="inline-flex min-h-[44px] items-center gap-1.5 text-sm font-medium text-ink-secondary hover:text-ink-primary"
      >
        <ArrowLeft aria-hidden="true" className="h-4 w-4" />
        <span>Kembali ke Daftar Jurnal</span>
      </Link>

      {isLoading ? (
        <div className="mt-4">
          <LoadingState label="Memuat detail jurnal..." />
        </div>
      ) : isError || !journal ? (
        <div className="mt-4">
          <ErrorState
            message={
              error instanceof Error ? error.message : 'Jurnal tidak ditemukan atau gagal dimuat.'
            }
            onRetry={() => void refetch()}
          />
        </div>
      ) : (
        <div className="mt-4 grid grid-cols-1 gap-8 lg:grid-cols-12">
          {/* Left Column (~68%) */}
          <div className="space-y-6 lg:col-span-8">
            <header className="border-b border-hairline pb-5">
              <div className="flex flex-wrap items-center gap-2">
                {journal.journal_type === 'internal_student' ? (
                  <Badge variant="ebook">Jurnal Mahasiswa (Internal)</Badge>
                ) : (
                  <Badge variant="external">
                    <ExternalLink aria-hidden="true" className="h-3 w-3" />
                    <span>Link Eksternal</span>
                  </Badge>
                )}
              </div>

              <h1 className="mt-3 font-serif text-2xl font-semibold leading-snug text-ink-primary sm:text-[28px]">
                {journal.title}
              </h1>
              <p className="mt-2 text-base text-ink-secondary">{journal.authors}</p>
            </header>

            <section>
              <h2 className="font-serif text-lg font-semibold text-ink-primary">Abstrak</h2>
              <p className="mt-2 max-w-reading whitespace-pre-line text-[15px] leading-[1.65] text-ink-primary">
                {journal.abstract || 'Abstrak belum tersedia.'}
              </p>

              {keywords.length > 0 ? (
                <div className="mt-4 flex flex-wrap items-center gap-2">
                  <span className="text-xs font-medium text-ink-secondary">Kata kunci:</span>
                  {keywords.map((kw) => (
                    <Badge key={kw} variant="neutral">
                      {kw}
                    </Badge>
                  ))}
                </div>
              ) : null}
            </section>

            {journal.journal_type === 'internal_student' && journal.has_file ? (
              <section>
                <h2 className="mb-3 font-serif text-lg font-semibold text-ink-primary">
                  Pratinjau Artikel (PDF)
                </h2>
                <PdfViewer
                  resourceType="journal"
                  resourceId={journal.id}
                  filename={journal.original_filename}
                  allowDownload={true}
                />
              </section>
            ) : null}
          </div>

          {/* Right Column (~32%) */}
          <aside className="space-y-4 lg:col-span-4">
            <div className="rounded border border-hairline bg-surface p-5">
              <h2 className="border-b border-hairline pb-3 font-serif text-base font-semibold text-ink-primary">
                Metadata Publikasi
              </h2>

              <dl className="mt-4 space-y-3 text-sm">
                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Program Studi</dt>
                  <dd className="text-right font-medium text-ink-primary">
                    {journal.prodi_name || '-'}
                  </dd>
                </div>

                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Tahun Terbit</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">{journal.year}</dd>
                </div>

                {journal.publisher_journal ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Penerbit / Jurnal</dt>
                    <dd className="text-right text-ink-primary">{journal.publisher_journal}</dd>
                  </div>
                ) : null}

                {journal.volume_issue ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Volume / Edisi</dt>
                    <dd className="text-right font-mono text-xs text-ink-primary">
                      {journal.volume_issue}
                    </dd>
                  </div>
                ) : null}

                {journal.doi ? (
                  <div className="flex flex-col gap-1 border-t border-hairline pt-3">
                    <dt className="text-ink-secondary">DOI</dt>
                    <dd className="break-all font-mono text-xs text-ink-primary">{journal.doi}</dd>
                  </div>
                ) : null}

                {journal.has_file && journal.file_size ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Ukuran PDF</dt>
                    <dd className="font-mono text-xs tabular-nums text-ink-primary">
                      {formatFileSize(journal.file_size)}
                    </dd>
                  </div>
                ) : null}

                <div className="flex justify-between gap-4 border-t border-hairline pt-3">
                  <dt className="text-ink-secondary">
                    {journal.journal_type === 'external' ? 'Dilihat / Klik Tautan' : 'Dilihat / Diunduh'}
                  </dt>
                  <dd className="font-mono tabular-nums text-ink-primary">
                    {journal.view_count} / {journal.download_count}
                  </dd>
                </div>
              </dl>

              {actionError ? (
                <p role="alert" className="mt-4 rounded bg-status-errorBg px-3 py-2 text-xs text-status-errorInk">
                  {actionError}
                </p>
              ) : null}

              <div className="mt-5 flex flex-col gap-2.5">
                {journal.journal_type === 'external' && journal.external_url ? (
                  <button
                    type="button"
                    onClick={() => void handleOpenExternal()}
                    disabled={openingExternal}
                    className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
                  >
                    <ExternalLink aria-hidden="true" className="h-4 w-4" />
                    <span>{openingExternal ? 'Membuka...' : 'Buka Tautan Jurnal / DOI'}</span>
                  </button>
                ) : journal.has_file ? (
                  isAuthenticated ? (
                    <button
                      type="button"
                      onClick={() => void handleDownload()}
                      disabled={downloading}
                      className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
                    >
                      <Download aria-hidden="true" className="h-4 w-4" />
                      <span>{downloading ? 'Mengunduh...' : 'Unduh PDF'}</span>
                    </button>
                  ) : (
                    <Link
                      to="/login"
                      state={{ from: location }}
                      className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
                    >
                      <Lock aria-hidden="true" className="h-4 w-4" />
                      <span>Masuk untuk Mengunduh</span>
                    </Link>
                  )
                ) : null}

                <BookmarkButton itemType="journal" itemId={journal.id} className="w-full" />
              </div>
            </div>
          </aside>
        </div>
      )}
    </div>
  )
}
