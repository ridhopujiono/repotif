import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import * as pdfjsLib from 'pdfjs-dist'
import workerSrc from 'pdfjs-dist/build/pdf.worker.min.mjs?url'
import {
  ChevronLeft,
  ChevronRight,
  Download,
  Lock,
  Maximize2,
  Minimize2,
  ZoomIn,
  ZoomOut,
} from 'lucide-react'
import { refreshAccessToken, tokenStorage } from '../api/client'
import { downloadProtectedFile, getPreviewUrl } from '../api/catalog'
import { useAuth } from '../context/AuthContext'
import type { CatalogResourceType } from '../types/api'
import { ErrorState, LoadingState } from './ui/States'

pdfjsLib.GlobalWorkerOptions.workerSrc = workerSrc

interface PdfViewerProps {
  resourceType: CatalogResourceType
  resourceId: string
  filename?: string | null
  allowDownload: boolean
  isReadOnlyForUser?: boolean
}

export function PdfViewer({
  resourceType,
  resourceId,
  filename,
  allowDownload,
  isReadOnlyForUser = false,
}: PdfViewerProps) {
  const { isAuthenticated } = useAuth()
  const location = useLocation()

  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const pdfDocRef = useRef<pdfjsLib.PDFDocumentProxy | null>(null)

  const [numPages, setNumPages] = useState(0)
  const [pageNumber, setPageNumber] = useState(1)
  const [scale, setScale] = useState(1.1)
  const [isFullscreen, setIsFullscreen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [downloading, setDownloading] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const handleFsChange = () => {
      setIsFullscreen(Boolean(document.fullscreenElement))
    }
    document.addEventListener('fullscreenchange', handleFsChange)
    return () => document.removeEventListener('fullscreenchange', handleFsChange)
  }, [])

  useEffect(() => {
    if (!isAuthenticated) return

    let cancelled = false
    let currentTask: pdfjsLib.PDFDocumentLoadingTask | null = null
    const url = getPreviewUrl(resourceType, resourceId)

    setLoading(true)
    setErrorMsg(null)
    setPageNumber(1)
    setNumPages(0)

    const loadDocument = async (token: string | null, canRetryRefresh: boolean): Promise<void> => {
      const task = pdfjsLib.getDocument({
        url,
        httpHeaders: token ? { Authorization: `Bearer ${token}` } : undefined,
        rangeChunkSize: 65536,
      })
      currentTask = task

      try {
        const doc = await task.promise
        if (cancelled) {
          void doc.destroy()
          return
        }
        pdfDocRef.current = doc
        setNumPages(doc.numPages)
        setLoading(false)
      } catch (err: unknown) {
        if (cancelled) return
        const status =
          typeof err === 'object' && err !== null && 'status' in err
            ? (err as { status?: number }).status
            : undefined
        if (status === 401 && canRetryRefresh) {
          const freshToken = await refreshAccessToken()
          if (cancelled) return
          if (freshToken) {
            await loadDocument(freshToken, false)
            return
          }
        }
        const msg =
          err instanceof Error && err.message
            ? err.message
            : 'Gagal memuat berkas PDF untuk pratinjau.'
        setErrorMsg(msg)
        setLoading(false)
      }
    }

    void loadDocument(tokenStorage.getAccessToken(), true)

    return () => {
      cancelled = true
      if (currentTask) {
        void currentTask.destroy()
      }
      if (pdfDocRef.current) {
        void pdfDocRef.current.destroy()
        pdfDocRef.current = null
      }
    }
  }, [isAuthenticated, resourceType, resourceId, reloadKey])

  useEffect(() => {
    const doc = pdfDocRef.current
    const canvas = canvasRef.current
    if (!doc || !canvas || numPages === 0) return

    let cancelled = false
    let renderTask: pdfjsLib.RenderTask | null = null

    doc
      .getPage(pageNumber)
      .then((page) => {
        if (cancelled) return
        const viewport = page.getViewport({ scale })
        const outputScale = window.devicePixelRatio || 1

        canvas.width = Math.floor(viewport.width * outputScale)
        canvas.height = Math.floor(viewport.height * outputScale)
        canvas.style.width = `${Math.floor(viewport.width)}px`
        canvas.style.height = `${Math.floor(viewport.height)}px`

        const context = canvas.getContext('2d')
        if (!context) return

        const transform = outputScale !== 1 ? [outputScale, 0, 0, outputScale, 0, 0] : undefined
        renderTask = page.render({
          canvasContext: context,
          transform,
          viewport,
        })
        renderTask.promise.catch(() => {
          // Ignore cancelled render errors when page/scale changes rapidly.
        })
      })
      .catch(() => {
        if (!cancelled) {
          setErrorMsg('Gagal merender halaman PDF.')
        }
      })

    return () => {
      cancelled = true
      if (renderTask) {
        renderTask.cancel()
      }
    }
  }, [numPages, pageNumber, scale])

  const toggleFullscreen = async () => {
    if (!containerRef.current) return
    if (!document.fullscreenElement) {
      await containerRef.current.requestFullscreen()
    } else {
      await document.exitFullscreen()
    }
  }

  const handleDownload = async () => {
    if (!allowDownload || isReadOnlyForUser) return
    setDownloading(true)
    try {
      await downloadProtectedFile(resourceType, resourceId, filename || 'dokumen.pdf')
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal mengunduh dokumen.')
    } finally {
      setDownloading(false)
    }
  }

  if (!isAuthenticated) {
    return (
      <div className="rounded border border-hairline bg-surface p-6 text-center">
        <Lock aria-hidden="true" className="mx-auto h-7 w-7 text-ink-secondary" strokeWidth={1.5} />
        <h2 className="mt-3 font-serif text-lg font-semibold text-ink-primary">
          Pratinjau PDF Memerlukan Login
        </h2>
        <p className="mx-auto mt-1.5 max-w-md text-sm leading-relaxed text-ink-secondary">
          Masuk menggunakan akun Mahasiswa, Dosen, atau Admin untuk membaca pratinjau dokumen PDF
          secara langsung di browser.
        </p>
        <div className="mt-5">
          <Link
            to="/login"
            state={{ from: location }}
            className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-5 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
          >
            Masuk untuk Pratinjau
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div
      ref={containerRef}
      className="flex flex-col overflow-hidden rounded border border-hairline bg-surface"
    >
      {/* Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-hairline bg-subtle px-3 py-2">
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            onClick={() => setPageNumber((p) => Math.max(1, p - 1))}
            disabled={pageNumber <= 1 || loading}
            aria-label="Halaman sebelumnya"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border border-hairline bg-surface text-ink-primary transition-colors hover:bg-paper disabled:opacity-50"
          >
            <ChevronLeft aria-hidden="true" className="h-4 w-4" />
          </button>

          <span className="px-2 font-mono text-xs font-medium tabular-nums text-ink-primary">
            Hal {numPages > 0 ? pageNumber : 0} / {numPages}
          </span>

          <button
            type="button"
            onClick={() => setPageNumber((p) => Math.min(numPages, p + 1))}
            disabled={pageNumber >= numPages || loading}
            aria-label="Halaman berikutnya"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border border-hairline bg-surface text-ink-primary transition-colors hover:bg-paper disabled:opacity-50"
          >
            <ChevronRight aria-hidden="true" className="h-4 w-4" />
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            onClick={() => setScale((s) => Math.max(0.6, Number((s - 0.15).toFixed(2))))}
            disabled={loading}
            aria-label="Perkecil zoom"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border border-hairline bg-surface text-ink-primary transition-colors hover:bg-paper disabled:opacity-50"
          >
            <ZoomOut aria-hidden="true" className="h-4 w-4" />
          </button>

          <button
            type="button"
            onClick={() => setScale(1.0)}
            disabled={loading}
            className="inline-flex min-h-[44px] items-center justify-center rounded border border-hairline bg-surface px-3 font-mono text-xs font-medium tabular-nums text-ink-primary transition-colors hover:bg-paper disabled:opacity-50"
          >
            {Math.round(scale * 100)}%
          </button>

          <button
            type="button"
            onClick={() => setScale((s) => Math.min(2.2, Number((s + 0.15).toFixed(2))))}
            disabled={loading}
            aria-label="Perbesar zoom"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border border-hairline bg-surface text-ink-primary transition-colors hover:bg-paper disabled:opacity-50"
          >
            <ZoomIn aria-hidden="true" className="h-4 w-4" />
          </button>

          <button
            type="button"
            onClick={() => void toggleFullscreen()}
            aria-label={isFullscreen ? 'Keluar layar penuh' : 'Layar penuh'}
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border border-hairline bg-surface text-ink-primary transition-colors hover:bg-paper"
          >
            {isFullscreen ? (
              <Minimize2 aria-hidden="true" className="h-4 w-4" />
            ) : (
              <Maximize2 aria-hidden="true" className="h-4 w-4" />
            )}
          </button>

          {isReadOnlyForUser ? (
            <span className="inline-flex min-h-[44px] items-center gap-1.5 rounded border border-[#F59E0B]/30 bg-status-readonlyBg px-3 text-xs font-medium text-status-readonlyInk">
              <Lock aria-hidden="true" className="h-3.5 w-3.5" />
              <span>Read-Only</span>
            </span>
          ) : allowDownload ? (
            <button
              type="button"
              onClick={() => void handleDownload()}
              disabled={downloading}
              className="inline-flex min-h-[44px] items-center gap-1.5 rounded bg-accent-primary px-3.5 text-xs font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-60"
            >
              <Download aria-hidden="true" className="h-3.5 w-3.5" />
              <span>{downloading ? 'Mengunduh...' : 'Unduh'}</span>
            </button>
          ) : null}
        </div>
      </div>

      {/* Canvas Area */}
      <div
        className={`overflow-auto bg-[#ECE9E1] p-4 ${
          isFullscreen ? 'flex-1' : 'max-h-[75vh]'
        }`}
      >
        {loading ? (
          <LoadingState label="Menyiapkan pratinjau PDF..." />
        ) : errorMsg ? (
          <ErrorState
            title="Pratinjau PDF gagal dimuat"
            message={errorMsg}
            onRetry={() => setReloadKey((k) => k + 1)}
          />
        ) : (
          <div className="flex justify-center">
            <canvas ref={canvasRef} className="border border-hairline bg-white shadow-sm" />
          </div>
        )}
      </div>
    </div>
  )
}
