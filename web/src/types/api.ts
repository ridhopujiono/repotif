export type UserRole = 'admin' | 'dosen' | 'mahasiswa'

export interface User {
  id: string
  name: string
  email: string
  identifier: string
  role: UserRole
  prodi_id?: string | null
  prodi_name?: string | null
  is_active: boolean
  created_at?: string
  updated_at?: string
}

export interface AuthResult {
  access_token: string
  refresh_token: string
  expires_in: number
  user: User
}

export interface PaginationMeta {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export interface FieldError {
  field: string
  message: string
}

export interface ApiErrorPayload {
  code: string
  message: string
  details?: FieldError[]
}

export interface ApiSuccessResponse<T> {
  success: true
  data: T
}

export interface ApiPaginatedResponse<T> {
  success: true
  data: T[]
  meta: PaginationMeta
}

export interface ApiErrorResponse {
  success: false
  error: ApiErrorPayload
}

export interface Prodi {
  id: string
  code: string
  name: string
  created_at: string
  updated_at: string
}

export interface Course {
  id: string
  prodi_id: string
  prodi_code?: string
  prodi_name?: string
  code: string
  name: string
  semester: number
  created_at: string
  updated_at: string
}

export interface Announcement {
  id: string
  title: string
  content: string
  is_published: boolean
  created_by: string
  author_name?: string
  created_at: string
  updated_at: string
}

export type LibraryItemType = 'book' | 'teaching_material'

export interface LibraryItem {
  id: string
  item_type: LibraryItemType
  title: string
  author_name: string
  publisher?: string | null
  isbn?: string | null
  prodi_id: string
  prodi_code?: string
  prodi_name?: string
  course_id?: string | null
  course_code?: string | null
  course_name?: string | null
  year: number
  semester?: number | null
  description: string
  shelf_location?: string | null
  has_file: boolean
  original_filename?: string | null
  file_mime?: string | null
  file_size?: number | null
  view_count: number
  download_count: number
  created_by: string
  created_at: string
  updated_at: string
}

export type JournalType = 'internal_student' | 'external'

export interface Journal {
  id: string
  journal_type: JournalType
  title: string
  authors: string
  publisher_journal?: string | null
  prodi_id: string
  prodi_code?: string
  prodi_name?: string
  year: number
  volume_issue?: string | null
  doi?: string | null
  external_url?: string | null
  abstract: string
  keywords: string
  has_file: boolean
  original_filename?: string | null
  file_mime?: string | null
  file_size?: number | null
  view_count: number
  download_count: number
  created_by: string
  created_at: string
  updated_at: string
}

export interface Thesis {
  id: string
  title: string
  author_name: string
  nim: string
  prodi_id: string
  prodi_code?: string
  prodi_name?: string
  graduation_year: number
  supervisor_1: string
  supervisor_2?: string | null
  abstract: string
  keywords: string
  is_downloadable: boolean
  has_file: boolean
  original_filename: string
  file_mime: string
  file_size: number
  view_count: number
  download_count: number
  created_by: string
  created_at: string
  updated_at: string
}

export type DownloadCategory = 'template' | 'guideline' | 'form' | 'calendar'

export interface DownloadItem {
  id: string
  category: DownloadCategory
  title: string
  description: string
  version_label?: string | null
  has_file: boolean
  original_filename: string
  file_mime: string
  file_size: number
  download_count: number
  created_by: string
  created_at: string
  updated_at: string
}

export type CatalogResourceType = 'library' | 'journal' | 'thesis' | 'download'

export interface Bookmark {
  id: string
  user_id?: string
  item_type: CatalogResourceType
  item_id: string
  title?: string
  author?: string
  year?: number | null
  prodi_name?: string | null
  created_at: string
}

export type SearchResourceType =
  | 'book'
  | 'teaching_material'
  | 'journal'
  | 'thesis'
  | 'download'

export interface SearchResult {
  id: string
  resource_type: SearchResourceType | string
  title: string
  author: string
  year: number
  prodi_name?: string | null
  snippet: string
  is_downloadable: boolean
  view_count: number
  download_count: number
  created_at: string
}

export interface HomeStats {
  total_books: number
  total_teaching_materials: number
  total_journals: number
  total_theses: number
  total_downloads: number
}

export interface HomeCollectionItem {
  id: string
  resource_type: SearchResourceType | string
  title: string
  author: string
  year: number
  prodi_name?: string | null
  is_downloadable: boolean
  created_at: string
}

export interface HomeData {
  stats: HomeStats
  recent_collections: HomeCollectionItem[]
  announcements: Announcement[]
}
