import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useLocation, useParams } from 'react-router-dom'
import { ArrowLeft, Download, Lock, MapPin } from 'lucide-react'
import { downloadProtectedFile, libraryApi } from '../api/catalog'
import { BookmarkButton } from '../components/BookmarkButton'
import { PdfViewer } from '../components/PdfViewer'
import { Badge } from '../components/ui/Badge'
import { ErrorState, LoadingState } from '../components/ui/States'
import { useAuth } from '../context/AuthContext'
import { formatFileSize, formatMimeLabel } from '../utils/format'

export function LibraryDetailPage() {
  const { id = '' } = useParams()
  const { isAuthenticated } = useAuth()
  const location = useLocation()
  const [downloading, setDownloading] = useState(false)
  const [downloadErr, setDownloadErr] = useState<string | null>(null)

  const { data: item, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['library-detail', id],
    queryFn: () => libraryApi.get(id),
    enabled: Boolean(id),
  })

  const handleDownload = async () => {
    if (!item) return
    setDownloadErr(null)
    setDownloading(true)
    try {
      await downloadProtectedFile(
        'library',
        item.id,
        item.original_filename || `${item.title}.pdf`,
      )
      void refetch()
    } catch (err) {
      setDownloadErr(err instanceof Error ? err.message : 'Gagal mengunduh berkas.')
    } finally {
      setDownloading(false)
    }
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <Link
        to="/perpustakaan"
        className="inline-flex min-h-[44px] items-center gap-1.5 text-sm font-medium text-ink-secondary hover:text-ink-primary"
      >
        <ArrowLeft aria-hidden="true" className="h-4 w-4" />
        <span>Kembali ke Perpustakaan &amp; Bahan Ajar</span>
      </Link>

      {isLoading ? (
        <div className="mt-4">
          <LoadingState label="Memuat detail koleksi..." />
        </div>
      ) : isError || !item ? (
        <div className="mt-4">
          <ErrorState
            message={
              error instanceof Error ? error.message : 'Koleksi tidak ditemukan atau gagal dimuat.'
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
                <Badge variant="neutral">
                  {item.item_type === 'book' ? 'Buku & E-Book' : 'Bahan Ajar'}
                </Badge>
                {item.has_file ? (
                  <Badge variant="ebook">{formatMimeLabel(item.file_mime, item.original_filename)}</Badge>
                ) : null}
                {item.shelf_location ? (
                  <Badge variant="physical">
                    <MapPin aria-hidden="true" className="h-3 w-3" />
                    <span>Tersedia di Rak</span>
                  </Badge>
                ) : null}
              </div>

              <h1 className="mt-3 font-serif text-2xl font-semibold leading-snug text-ink-primary sm:text-[28px]">
                {item.title}
              </h1>
              <p className="mt-2 text-base text-ink-secondary">{item.author_name}</p>
            </header>

            <section>
              <h2 className="font-serif text-lg font-semibold text-ink-primary">Deskripsi</h2>
              <p className="mt-2 max-w-reading whitespace-pre-line text-[15px] leading-[1.65] text-ink-primary">
                {item.description || 'Tidak ada deskripsi tambahan untuk koleksi ini.'}
              </p>
            </section>

            {item.has_file ? (
              item.file_mime === 'application/pdf' ? (
                <section>
                  <h2 className="mb-3 font-serif text-lg font-semibold text-ink-primary">
                    Pratinjau Dokumen
                  </h2>
                  <PdfViewer
                    resourceType="library"
                    resourceId={item.id}
                    filename={item.original_filename}
                    allowDownload={true}
                  />
                </section>
              ) : (
                <section className="rounded border border-hairline bg-surface p-5">
                  <h2 className="font-serif text-lg font-semibold text-ink-primary">
                    Berkas Materi ({formatMimeLabel(item.file_mime, item.original_filename)})
                  </h2>
                  <p className="mt-1 text-sm text-ink-secondary">
                    Format berkas ini tidak mendukung pratinjau langsung di browser. Silakan unduh
                    untuk membukanya di perangkat Anda.
                  </p>
                </section>
              )
            ) : null}
          </div>

          {/* Right Column (~32%) Metadata & Actions */}
          <aside className="space-y-4 lg:col-span-4">
            <div className="rounded border border-hairline bg-surface p-5">
              <h2 className="border-b border-hairline pb-3 font-serif text-base font-semibold text-ink-primary">
                Informasi Koleksi
              </h2>

              <dl className="mt-4 space-y-3 text-sm">
                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Program Studi</dt>
                  <dd className="text-right font-medium text-ink-primary">
                    {item.prodi_name || '-'}
                  </dd>
                </div>

                <div className="flex justify-between gap-4">
                  <dt className="text-ink-secondary">Tahun</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">{item.year}</dd>
                </div>

                {item.item_type === 'book' && item.publisher ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Penerbit</dt>
                    <dd className="text-right text-ink-primary">{item.publisher}</dd>
                  </div>
                ) : null}

                {item.item_type === 'book' && item.isbn ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">ISBN</dt>
                    <dd className="font-mono tabular-nums text-ink-primary">{item.isbn}</dd>
                  </div>
                ) : null}

                {item.shelf_location ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Lokasi Rak</dt>
                    <dd className="text-right font-mono font-medium text-ink-primary">
                      {item.shelf_location}
                    </dd>
                  </div>
                ) : null}

                {item.item_type === 'teaching_material' && item.course_name ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Mata Kuliah</dt>
                    <dd className="text-right text-ink-primary">
                      {item.course_code ? (
                        <span className="mr-1 font-mono text-xs text-ink-secondary">
                          {item.course_code}
                        </span>
                      ) : null}
                      {item.course_name}
                    </dd>
                  </div>
                ) : null}

                {item.item_type === 'teaching_material' && item.semester ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Semester</dt>
                    <dd className="font-mono tabular-nums text-ink-primary">{item.semester}</dd>
                  </div>
                ) : null}

                {item.has_file ? (
                  <div className="flex justify-between gap-4">
                    <dt className="text-ink-secondary">Berkas</dt>
                    <dd className="font-mono text-xs tabular-nums text-ink-primary">
                      {formatMimeLabel(item.file_mime, item.original_filename)} (
                      {formatFileSize(item.file_size)})
                    </dd>
                  </div>
                ) : null}

                <div className="border-t border-hairline pt-3 flex justify-between gap-4">
                  <dt className="text-ink-secondary">Dilihat / Diunduh</dt>
                  <dd className="font-mono tabular-nums text-ink-primary">
                    {item.view_count} / {item.download_count}
                  </dd>
                </div>
              </dl>

              {downloadErr ? (
                <p role="alert" className="mt-4 rounded bg-status-errorBg px-3 py-2 text-xs text-status-errorInk">
                  {downloadErr}
                </p>
              ) : null}

              <div className="mt-5 flex flex-col gap-2.5">
                {item.has_file ? (
                  isAuthenticated ? (
                    <button
                      type="button"
                      onClick={() => void handleDownload()}
                      disabled={downloading}
                      className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded bg-accent-primary px-4 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
                    >
                      <Download aria-hidden="true" className="h-4 w-4" />
                      <span>
                        {downloading
                          ? 'Mengunduh...'
                          : `Unduh ${formatMimeLabel(item.file_mime, item.original_filename)}`}
                      </span>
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

                <BookmarkButton itemType="library" itemId={item.id} className="w-full" />
              </div>
            </div>
          </aside>
        </div>
      )}
    </div>
  )
}
