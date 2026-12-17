import {
  apiFetch,
  apiFetchPaginated,
  apiFetchRaw,
  buildQuery,
  getApiBaseUrl,
  parseApiError,
} from './client'
import type {
  Bookmark,
  CatalogResourceType,
  Course,
  DownloadCategory,
  DownloadItem,
  HomeData,
  Journal,
  JournalType,
  LibraryItem,
  LibraryItemType,
  PaginationMeta,
  Prodi,
  SearchResult,
  Thesis,
} from '../types/api'

export const homeApi = {
  getHome(): Promise<HomeData> {
    return apiFetch<HomeData>('/home')
  },
  search(params: {
    q?: string
    type?: string
    prodi_id?: string
    year?: number | string
    sort?: string
    page?: number
    per_page?: number
  }): Promise<{ data: SearchResult[]; meta: PaginationMeta }> {
    return apiFetchPaginated<SearchResult>(`/search${buildQuery(params)}`)
  },
}

export const masterApi = {
  listProdi(): Promise<Prodi[]> {
    return apiFetch<Prodi[]>('/prodi')
  },
  listCourses(params?: { prodi_id?: string; semester?: number | string }): Promise<Course[]> {
    return apiFetch<Course[]>(`/courses${buildQuery(params ?? {})}`)
  },
}

export const libraryApi = {
  list(params: {
    item_type?: LibraryItemType | ''
    prodi_id?: string
    course_id?: string
    year?: number | string
    has_ebook?: boolean
    q?: string
    sort?: string
    page?: number
    per_page?: number
  }): Promise<{ data: LibraryItem[]; meta: PaginationMeta }> {
    return apiFetchPaginated<LibraryItem>(`/library${buildQuery(params)}`)
  },
  get(id: string): Promise<LibraryItem> {
    return apiFetch<LibraryItem>(`/library/${id}`)
  },
  create(body: FormData | Record<string, unknown>): Promise<LibraryItem> {
    return apiFetch<LibraryItem>('/library', {
      method: 'POST',
      body: body instanceof FormData ? body : JSON.stringify(body),
    })
  },
  update(id: string, body: FormData | Record<string, unknown>): Promise<LibraryItem> {
    return apiFetch<LibraryItem>(`/library/${id}`, {
      method: 'PUT',
      body: body instanceof FormData ? body : JSON.stringify(body),
    })
  },
  remove(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/library/${id}`, { method: 'DELETE' })
  },
}

export const journalApi = {
  list(params: {
    journal_type?: JournalType | ''
    prodi_id?: string
    year?: number | string
    q?: string
    sort?: string
    page?: number
    per_page?: number
  }): Promise<{ data: Journal[]; meta: PaginationMeta }> {
    return apiFetchPaginated<Journal>(`/journals${buildQuery(params)}`)
  },
  get(id: string): Promise<Journal> {
    return apiFetch<Journal>(`/journals/${id}`)
  },
  create(body: FormData | Record<string, unknown>): Promise<Journal> {
    return apiFetch<Journal>('/journals', {
      method: 'POST',
      body: body instanceof FormData ? body : JSON.stringify(body),
    })
  },
  update(id: string, body: FormData | Record<string, unknown>): Promise<Journal> {
    return apiFetch<Journal>(`/journals/${id}`, {
      method: 'PUT',
      body: body instanceof FormData ? body : JSON.stringify(body),
    })
  },
  remove(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/journals/${id}`, { method: 'DELETE' })
  },
  recordExternalClick(id: string): Promise<{ external_url: string }> {
    return apiFetch<{ external_url: string }>(`/journals/${id}/external-click`, {
      method: 'POST',
    })
  },
}

export const thesisApi = {
  list(params: {
    prodi_id?: string
    graduation_year?: number | string
    q?: string
    sort?: string
    page?: number
    per_page?: number
  }): Promise<{ data: Thesis[]; meta: PaginationMeta }> {
    return apiFetchPaginated<Thesis>(`/theses${buildQuery(params)}`)
  },
  get(id: string): Promise<Thesis> {
    return apiFetch<Thesis>(`/theses/${id}`)
  },
  create(formData: FormData): Promise<Thesis> {
    return apiFetch<Thesis>('/theses', {
      method: 'POST',
      body: formData,
    })
  },
  update(id: string, formData: FormData): Promise<Thesis> {
    return apiFetch<Thesis>(`/theses/${id}`, {
      method: 'PUT',
      body: formData,
    })
  },
  remove(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/theses/${id}`, { method: 'DELETE' })
  },
}

export const downloadApi = {
  list(params: {
    category?: DownloadCategory | ''
    q?: string
    sort?: string
    page?: number
    per_page?: number
  }): Promise<{ data: DownloadItem[]; meta: PaginationMeta }> {
    return apiFetchPaginated<DownloadItem>(`/downloads${buildQuery(params)}`)
  },
  get(id: string): Promise<DownloadItem> {
    return apiFetch<DownloadItem>(`/downloads/${id}`)
  },
  create(formData: FormData): Promise<DownloadItem> {
    return apiFetch<DownloadItem>('/downloads', {
      method: 'POST',
      body: formData,
    })
  },
  update(id: string, formData: FormData): Promise<DownloadItem> {
    return apiFetch<DownloadItem>(`/downloads/${id}`, {
      method: 'PUT',
      body: formData,
    })
  },
  remove(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/downloads/${id}`, { method: 'DELETE' })
  },
}

export const bookmarkApi = {
  list(itemType?: CatalogResourceType | ''): Promise<Bookmark[]> {
    return apiFetch<Bookmark[]>(`/bookmarks${buildQuery({ item_type: itemType })}`)
  },
  create(itemType: CatalogResourceType, itemId: string): Promise<Bookmark> {
    return apiFetch<Bookmark>('/bookmarks', {
      method: 'POST',
      body: JSON.stringify({ item_type: itemType, item_id: itemId }),
    })
  },
  remove(itemType: CatalogResourceType, itemId: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/bookmarks/${itemType}/${itemId}`, {
      method: 'DELETE',
    })
  },
}

export function getPreviewUrl(resourceType: CatalogResourceType, id: string): string {
  return `${getApiBaseUrl()}/files/${resourceType}/${id}/preview`
}

export async function downloadProtectedFile(
  resourceType: CatalogResourceType,
  id: string,
  fallbackFilename: string,
): Promise<void> {
  const response = await apiFetchRaw(`/files/${resourceType}/${id}/download`, {
    method: 'GET',
  })

  if (!response.ok) {
    throw await parseApiError(
      response,
      'DOWNLOAD_FAILED',
      'Gagal mengunduh dokumen. Silakan coba lagi.',
    )
  }

  const disposition = response.headers.get('Content-Disposition')
  let filename = fallbackFilename
  if (disposition) {
    const match = disposition.match(/filename="?([^";]+)"?/i)
    if (match?.[1]) {
      filename = match[1]
    }
  }

  const blob = await response.blob()
  const objectUrl = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = objectUrl
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
}
