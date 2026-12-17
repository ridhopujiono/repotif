import type { ReactNode } from 'react'
import { AlertCircle, BookOpen } from 'lucide-react'

interface LoadingStateProps {
  label?: string
  className?: string
}

export function LoadingState({
  label = 'Memuat data...',
  className = '',
}: LoadingStateProps) {
  return (
    <div
      role="status"
      aria-live="polite"
      className={`flex flex-col items-center justify-center rounded border border-hairline bg-surface px-6 py-12 text-center ${className}`}
    >
      <span
        aria-hidden="true"
        className="h-6 w-6 animate-spin rounded-full border-2 border-hairline border-t-accent-primary"
      />
      <p className="mt-3 text-sm font-medium text-ink-secondary">{label}</p>
    </div>
  )
}

interface EmptyStateProps {
  title: string
  description: string
  action?: ReactNode
  className?: string
}

export function EmptyState({
  title,
  description,
  action,
  className = '',
}: EmptyStateProps) {
  return (
    <div
      className={`flex flex-col items-center justify-center rounded border border-hairline bg-surface px-6 py-12 text-center ${className}`}
    >
      <BookOpen aria-hidden="true" className="h-7 w-7 text-ink-secondary" strokeWidth={1.5} />
      <h2 className="mt-3 font-serif text-lg font-semibold text-ink-primary">{title}</h2>
      <p className="mt-1.5 max-w-md text-sm leading-relaxed text-ink-secondary">{description}</p>
      {action ? <div className="mt-5">{action}</div> : null}
    </div>
  )
}

interface ErrorStateProps {
  title?: string
  message: string
  onRetry?: () => void
  className?: string
}

export function ErrorState({
  title = 'Gagal memuat data',
  message,
  onRetry,
  className = '',
}: ErrorStateProps) {
  return (
    <div
      role="alert"
      className={`flex flex-col items-center justify-center rounded border border-status-errorInk/25 bg-status-errorBg px-6 py-10 text-center ${className}`}
    >
      <AlertCircle aria-hidden="true" className="h-7 w-7 text-status-errorInk" strokeWidth={1.75} />
      <h2 className="mt-3 font-serif text-lg font-semibold text-status-errorInk">{title}</h2>
      <p className="mt-1.5 max-w-md text-sm leading-relaxed text-status-errorInk">{message}</p>
      {onRetry ? (
        <button
          type="button"
          onClick={onRetry}
          className="mt-5 inline-flex min-h-[44px] items-center justify-center rounded border border-status-errorInk bg-surface px-4 py-2 text-sm font-medium text-status-errorInk transition-colors hover:bg-subtle"
        >
          Coba Lagi
        </button>
      ) : null}
    </div>
  )
}
