import type { ReactNode } from 'react'

export type BadgeVariant = 'readonly' | 'external' | 'ebook' | 'physical' | 'error' | 'neutral'

interface BadgeProps {
  variant?: BadgeVariant
  children: ReactNode
  className?: string
}

const variantClasses: Record<BadgeVariant, string> = {
  readonly: 'bg-status-readonlyBg text-status-readonlyInk border border-[#F59E0B]/30',
  external: 'bg-subtle text-ink-primary border border-hairline',
  ebook: 'bg-[#EFF6FF] text-accent-primary border border-accent-primary/25',
  physical: 'bg-subtle text-ink-secondary border border-hairline',
  error: 'bg-status-errorBg text-status-errorInk border border-[#DC2626]/25',
  neutral: 'bg-subtle text-ink-secondary border border-hairline',
}

export function Badge({ variant = 'neutral', children, className = '' }: BadgeProps) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded px-2 py-0.5 font-sans text-xs font-medium leading-5 ${variantClasses[variant]} ${className}`}
    >
      {children}
    </span>
  )
}
