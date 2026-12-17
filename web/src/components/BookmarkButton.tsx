import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Bookmark } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { bookmarkApi } from '../api/catalog'
import { useAuth } from '../context/AuthContext'
import type { CatalogResourceType } from '../types/api'

interface BookmarkButtonProps {
  itemType: CatalogResourceType
  itemId: string
  className?: string
}

export function BookmarkButton({ itemType, itemId, className = '' }: BookmarkButtonProps) {
  const { isAuthenticated } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const { data: bookmarks = [] } = useQuery({
    queryKey: ['bookmarks'],
    queryFn: () => bookmarkApi.list(),
    enabled: isAuthenticated,
  })

  const isSaved = bookmarks.some((b) => b.item_type === itemType && b.item_id === itemId)

  const toggleMutation = useMutation({
    mutationFn: async () => {
      if (isSaved) {
        return bookmarkApi.remove(itemType, itemId)
      }
      return bookmarkApi.create(itemType, itemId)
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['bookmarks'] })
    },
  })

  const handleClick = () => {
    if (!isAuthenticated) {
      navigate('/login')
      return
    }
    toggleMutation.mutate()
  }

  return (
    <div className="inline-flex flex-col items-stretch">
      <button
        type="button"
        onClick={handleClick}
        disabled={toggleMutation.isPending}
        aria-pressed={isSaved}
        className={`inline-flex min-h-[44px] items-center justify-center gap-2 rounded border px-4 text-sm font-medium transition-colors ${
          isSaved
            ? 'border-accent-primary bg-subtle text-accent-primary'
            : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
        } ${className}`}
      >
        <Bookmark aria-hidden="true" className={`h-4 w-4 ${isSaved ? 'fill-current' : ''}`} />
        <span>
          {toggleMutation.isPending
            ? 'Menyimpan...'
            : isSaved
              ? 'Tersimpan di Bookmark'
              : 'Simpan Bookmark'}
        </span>
      </button>
      {toggleMutation.isError ? (
        <p role="alert" className="mt-1 text-xs text-status-errorInk">
          {toggleMutation.error instanceof Error
            ? toggleMutation.error.message
            : 'Gagal memperbarui bookmark.'}
        </p>
      ) : null}
    </div>
  )
}
