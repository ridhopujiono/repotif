import { ChevronLeft, ChevronRight } from 'lucide-react'
import type { PaginationMeta } from '../../types/api'

interface PaginationProps {
  meta: PaginationMeta
  onPageChange: (page: number) => void
  className?: string
}

function buildPageRange(current: number, total: number): Array<number | 'ellipsis'> {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }

  const pages: Array<number | 'ellipsis'> = [1]
  const start = Math.max(2, current - 1)
  const end = Math.min(total - 1, current + 1)

  if (start > 2) pages.push('ellipsis')
  for (let i = start; i <= end; i += 1) {
    pages.push(i)
  }
  if (end < total - 1) pages.push('ellipsis')
  pages.push(total)

  return pages
}

export function Pagination({ meta, onPageChange, className = '' }: PaginationProps) {
  if (meta.total_pages <= 1) {
    return null
  }

  const pages = buildPageRange(meta.page, meta.total_pages)

  return (
    <nav
      aria-label="Navigasi halaman"
      className={`flex flex-wrap items-center justify-between gap-3 border-t border-hairline pt-4 ${className}`}
    >
      <p className="text-sm text-ink-secondary tabular-nums">
        Halaman <span className="font-mono font-medium text-ink-primary">{meta.page}</span> dari{' '}
        <span className="font-mono font-medium text-ink-primary">{meta.total_pages}</span> ({meta.total} item)
      </p>

      <div className="flex items-center gap-1.5">
        <button
          type="button"
          onClick={() => onPageChange(meta.page - 1)}
          disabled={meta.page <= 1}
          aria-label="Halaman sebelumnya"
          className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-sm font-medium text-ink-primary transition-colors hover:bg-subtle disabled:opacity-50"
        >
          <ChevronLeft aria-hidden="true" className="h-4 w-4" />
          <span className="hidden sm:inline">Sebelumnya</span>
        </button>

        {pages.map((entry, idx) =>
          entry === 'ellipsis' ? (
            <span
              key={`ellipsis-${idx}`}
              aria-hidden="true"
              className="px-2 font-mono text-sm text-ink-secondary"
            >
              ...
            </span>
          ) : (
            <button
              key={entry}
              type="button"
              onClick={() => onPageChange(entry)}
              aria-current={entry === meta.page ? 'page' : undefined}
              className={`inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded border px-3 font-mono text-sm tabular-nums transition-colors ${
                entry === meta.page
                  ? 'border-accent-primary bg-accent-primary font-semibold text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {entry}
            </button>
          ),
        )}

        <button
          type="button"
          onClick={() => onPageChange(meta.page + 1)}
          disabled={meta.page >= meta.total_pages}
          aria-label="Halaman berikutnya"
          className="inline-flex min-h-[44px] items-center gap-1 rounded border border-hairline bg-surface px-3 text-sm font-medium text-ink-primary transition-colors hover:bg-subtle disabled:opacity-50"
        >
          <span className="hidden sm:inline">Berikutnya</span>
          <ChevronRight aria-hidden="true" className="h-4 w-4" />
        </button>
      </div>
    </nav>
  )
}
