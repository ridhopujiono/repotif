import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowLeft, Download, Lock } from 'lucide-react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { downloadProtectedFile, thesisApi } from '../api/catalog'
import { BookmarkButton } from '../components/BookmarkButton'
import { PdfViewer } from '../components/PdfViewer'
import { Badge } from '../components/ui/Badge'
import { ErrorState, LoadingState } from '../components/ui/States'
import { useAuth } from '../context/AuthContext'
import { formatFileSize, splitKeywords } from '../utils/format'

export function ThesisDetailPage() {
  const { id = '' } = useParams()
  const { user, isAuthenticated } = useAuth()
  const location = useLocation()
  const [downloading, setDownloading] = useState(false)
  const [downloadErr, setDownloadErr] = useState<string | null>(null)

  const { data: thesis, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['thesis-detail', id],
    queryFn: () => thesisApi.get(id),
    enabled: Boolean(id),
  })

  const isReadOnlyForUser = Boolean(
    thesis && !thesis.is_downloadable && user?.role === 'mahasiswa',
  )
  const canDownload = Boolean(thesis?.has_file && isAuthenticated && !isReadOnlyForUser)

  const handleDownload = async () => {
    if (!thesis || !canDownload) return
    setDownloadErr(null)
    setDownloading(true)
    try {
      await downloadProtectedFile(
        'thesis',
        thesis.id,
        thesis.original_filename || `skripsi-${thesis.nim}.pdf`,
      )
      void refetch()
    } catch (err) {
      setDownloadErr(err instanceof Error ? err.message : 'Gagal mengunduh berkas skripsi.')
    } finally {
      setDownloading(false)
    }
  }

  const keywords = splitKeywords(thesis?.keywords)

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <Link
        to="/skripsi"
        className="inline-flex min-h-[44px] items-center gap-1.5 text-sm font-medium text-ink-secondary hover:text-ink-primary"
      >
        <ArrowLeft aria-hidden="true" className="h-4 w-4" />
        <span>Kembali ke Arsip Skripsi</span>
      </Link>

      {isLoading ? (
        <div className="mt-4">
          <LoadingState label="Memuat detail skripsi..." />
        </div>
      ) : isError || !thesis ? (
        <div className="mt-4">
          <ErrorState
            message={
              error instanceof Error ? error.message : 'Skripsi tidak ditemukan atau gagal dimuat.'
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
                <Badge variant="neutral">Skripsi</Badge>
                {!thesis.is_downloadable ? (
                  <Badge variant="readonly">
                    <Lock aria-hidden="true" className="h-3 w-3" />
                    <span>Read-Only</span>
                  </Badge>
                ) : null}
              </div>

              <h1 className="mt-3 font-serif text-2xl font-semibold leading-snug text-ink-primary sm:text-[28px]">
                {thesis.title}
              </h1>
              <p className="mt-2 text-base text-ink-secondary">
                {thesis.author_name} (<span className="font-mono text-sm">{thesis.nim}</span>)
              </p>
            </header>

            <section>
              <h2 className="font-serif text-lg font-semibold text-ink-primary">Abstrak</h2>
              <p className="mt-2 max-w-reading whitespace-pre-line text-[15px] leading-[1.65] text-ink-primary">
                {thesis.abstract || 'Abstrak tidak tersedia.'}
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

            {thesis.has_file ? (
              <section>
                <h2 className="mb-3 font-serif text-lg font-semibold text-ink-primary">
                  Pratinjau Naskah Skripsi
                </h2>
                <PdfViewer
                  resourceType="thesis"
                  resourceId={thesis.id}
                  filename={thesis.original_filename}
                  allowDownload={canDownload}
                  isReadOnlyForUser={isReadOnlyForUser}
                />
              </section>
            ) : null}
          </div>

          {/* Right Column (~32%) */}
          <aside className="space-y-4 lg:col-span-4">
            <div className="rounded border border-hairline bg-surface p-5">
              <h2 className="border-b border-hairline pb-3 font-serif text-base font-semibold text-ink-primary">
                Metadata Skripsi
              </h2>

              <dl className="mt-4 space-y-3 text-sm">
                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">NIM</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">{thesis.nim}</dd>
                </div>

                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Program Studi</dt>
                  <dd className="text-right font-medium text-ink-primary">
                    {thesis.prodi_name || '-'}
                  </dd>
                </div>

                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Tahun Lulus</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">
                    {thesis.graduation_year}
                  </dd>
                </div>

                <div className="border-t border-hairline pt-3">
                  <dt className="text-ink-secondary">Pembimbing 1</dt>
                  <dd className="mt-0.5 font-medium text-ink-primary">{thesis.supervisor_1}</dd>
                </div>

                {thesis.supervisor_2 ? (
                  <div>
                    <dt className="text-ink-secondary">Pembimbing 2</dt>
                    <dd className="mt-0.5 font-medium text-ink-primary">{thesis.supervisor_2}</dd>
                  </div>
                ) : null}

                {thesis.has_file ? (
                  <div className="flex justify-between gap-4 border-t border-hairline pt-3">
                    <dt className="text-ink-secondary">Ukuran PDF</dt>
                    <dd className="font-mono text-xs tabular-nums text-ink-primary">
                      {formatFileSize(thesis.file_size)}
                    </dd>
                  </div>
                ) : null}

                <div className="flex justify-between gap-4 border-t border-hairline pt-3">
                  <dt className="text-ink-secondary">Dilihat / Diunduh</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">
                    {thesis.view_count} / {thesis.download_count}
                  </dd>
                </div>
              </dl>

              {isReadOnlyForUser ? (
                <div className="mt-4 rounded border border-[#F59E0B]/30 bg-status-readonlyBg px-3.5 py-2.5 text-xs leading-relaxed text-status-readonlyInk">
                  Dokumen ini bersifat <strong>Read-Only</strong> (hanya pratinjau). Mahasiswa tidak
                  diizinkan mengunduh berkas naskah penuh.
                </div>
              ) : null}

              {downloadErr ? (
                <p role="alert" className="mt-4 rounded bg-status-errorBg px-3 py-2 text-xs text-status-errorInk">
                  {downloadErr}
                </p>
              ) : null}

              <div className="mt-5 flex flex-col gap-2.5">
                {thesis.has_file ? (
                  !isAuthenticated ? (
                    <Link
                      to="/login"
                      state={{ from: location }}
                      className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
                    >
                      <Lock aria-hidden="true" className="h-4 w-4" />
                      <span>Masuk untuk Pratinjau</span>
                    </Link>
                  ) : !isReadOnlyForUser ? (
                    <button
                      type="button"
                      onClick={() => void handleDownload()}
                      disabled={downloading}
                      className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
                    >
                      <Download aria-hidden="true" className="h-4 w-4" />
                      <span>{downloading ? 'Mengunduh...' : 'Unduh PDF'}</span>
                    </button>
                  ) : null
                ) : null}

                <BookmarkButton itemType="thesis" itemId={thesis.id} className="w-full" />
              </div>
            </div>
          </aside>
        </div>
      )}
    </div>
  )
}
