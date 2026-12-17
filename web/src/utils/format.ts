import type { CatalogResourceType, DownloadCategory, SearchResourceType } from '../types/api'

export function formatFileSize(bytes?: number | null): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let size = bytes
  let idx = 0
  while (size >= 1024 && idx < units.length - 1) {
    size /= 1024
    idx += 1
  }
  return `${size >= 10 || idx === 0 ? size.toFixed(0) : size.toFixed(1)} ${units[idx]}`
}

export function formatDateId(iso?: string | null): string {
  if (!iso) return '-'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(date)
}

export function formatMimeLabel(mime?: string | null, filename?: string | null): string {
  if (mime === 'application/pdf') return 'PDF'
  if (mime?.includes('wordprocessingml')) return 'DOCX'
  if (mime?.includes('presentationml')) return 'PPTX'
  if (mime?.includes('spreadsheetml')) return 'XLSX'
  if (filename) {
    const ext = filename.split('.').pop()?.toUpperCase()
    if (ext) return ext
  }
  return 'BERKAS'
}

export const DOWNLOAD_CATEGORY_LABELS: Record<DownloadCategory, string> = {
  template: 'Template',
  guideline: 'Pedoman',
  form: 'Formulir',
  calendar: 'Kalender',
}

export const RESOURCE_TYPE_LABELS: Record<string, string> = {
  book: 'Buku & E-Book',
  teaching_material: 'Bahan Ajar',
  journal: 'Jurnal',
  thesis: 'Skripsi',
  download: 'Pusat Unduhan',
  library: 'Perpustakaan',
}

export function getDetailRoute(resourceType: SearchResourceType | CatalogResourceType | string, id: string): string {
  switch (resourceType) {
    case 'book':
    case 'teaching_material':
    case 'library':
      return `/perpustakaan/${id}`
    case 'journal':
      return `/jurnal/${id}`
    case 'thesis':
      return `/skripsi/${id}`
    case 'download':
      return `/unduhan`
    default:
      return '/'
  }
}

export function splitKeywords(keywords?: string | null): string[] {
  if (!keywords) return []
  return keywords
    .split(',')
    .map((k) => k.trim())
    .filter(Boolean)
}
