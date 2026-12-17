import type {
  ApiErrorPayload,
  ApiErrorResponse,
  ApiSuccessResponse,
  AuthResult,
  FieldError,
  User,
} from '../types/api'

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? '/api/v1'

const ACCESS_TOKEN_KEY = 'repotif_access_token'
const REFRESH_TOKEN_KEY = 'repotif_refresh_token'
const USER_KEY = 'repotif_user'

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details?: FieldError[]

  constructor(status: number, payload: ApiErrorPayload) {
    super(payload.message)
    this.name = 'ApiError'
    this.status = status
    this.code = payload.code
    this.details = payload.details
  }
}

export const tokenStorage = {
  getAccessToken(): string | null {
    return localStorage.getItem(ACCESS_TOKEN_KEY)
  },
  getRefreshToken(): string | null {
    return localStorage.getItem(REFRESH_TOKEN_KEY)
  },
  getUser(): User | null {
    const raw = localStorage.getItem(USER_KEY)
    if (!raw) return null
    try {
      return JSON.parse(raw) as User
    } catch {
      localStorage.removeItem(USER_KEY)
      return null
    }
  },
  setSession(result: AuthResult): void {
    localStorage.setItem(ACCESS_TOKEN_KEY, result.access_token)
    localStorage.setItem(REFRESH_TOKEN_KEY, result.refresh_token)
    localStorage.setItem(USER_KEY, JSON.stringify(result.user))
  },
  setUser(user: User): void {
    localStorage.setItem(USER_KEY, JSON.stringify(user))
  },
  clear(): void {
    localStorage.removeItem(ACCESS_TOKEN_KEY)
    localStorage.removeItem(REFRESH_TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  },
}

type SessionExpiredListener = () => void
const sessionExpiredListeners = new Set<SessionExpiredListener>()

export function subscribeSessionExpired(listener: SessionExpiredListener): () => void {
  sessionExpiredListeners.add(listener)
  return () => {
    sessionExpiredListeners.delete(listener)
  }
}

function notifySessionExpired(): void {
  for (const listener of sessionExpiredListeners) {
    listener()
  }
}

export function buildQuery(
  params: Record<string, string | number | boolean | undefined | null>,
): string {
  const sp = new URLSearchParams()
  for (const [key, val] of Object.entries(params)) {
    if (val !== undefined && val !== null && val !== '') {
      sp.set(key, String(val))
    }
  }
  const qs = sp.toString()
  return qs ? `?${qs}` : ''
}

export async function parseApiError(
  response: Response,
  fallbackCode = 'HTTP_ERROR',
  fallbackMessage = 'Terjadi kesalahan saat menghubungi server. Silakan coba lagi.',
): Promise<ApiError> {
  let payload: ApiErrorResponse | null = null
  try {
    payload = (await response.json()) as ApiErrorResponse
  } catch {
    payload = null
  }
  if (payload && !payload.success && payload.error) {
    return new ApiError(response.status, payload.error)
  }
  return new ApiError(response.status, {
    code: fallbackCode,
    message: fallbackMessage,
  })
}

let refreshPromise: Promise<string | null> | null = null

/**
 * Deduplicates concurrent token refresh calls so rotating refresh tokens
 * are never invalidated by parallel 401 responses.
 */
export async function refreshAccessToken(): Promise<string | null> {
  if (refreshPromise) {
    return refreshPromise
  }

  refreshPromise = (async () => {
    const refreshToken = tokenStorage.getRefreshToken()
    if (!refreshToken) {
      return null
    }

    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })

      if (!response.ok) {
        tokenStorage.clear()
        notifySessionExpired()
        return null
      }

      const json = (await response.json()) as ApiSuccessResponse<AuthResult>
      tokenStorage.setSession(json.data)
      return json.data.access_token
    } catch {
      return null
    } finally {
      refreshPromise = null
    }
  })()

  return refreshPromise
}

export interface ApiFetchOptions extends RequestInit {
  skipAuth?: boolean
  skipRefresh?: boolean
}

export async function apiFetchRaw(path: string, options: ApiFetchOptions = {}): Promise<Response> {
  const { skipAuth = false, skipRefresh = false, headers: customHeaders, body, ...rest } = options
  const url = path.startsWith('http') ? path : `${API_BASE_URL}${path}`

  const buildHeaders = (token: string | null): Headers => {
    const headers = new Headers(customHeaders)
    if (!(body instanceof FormData) && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }
    if (!skipAuth && token) {
      headers.set('Authorization', `Bearer ${token}`)
    }
    return headers
  }

  const initialToken = tokenStorage.getAccessToken()
  let response = await fetch(url, {
    ...rest,
    body,
    headers: buildHeaders(initialToken),
  })

  if (response.status === 401 && !skipAuth && !skipRefresh) {
    const newToken = await refreshAccessToken()
    if (newToken) {
      response = await fetch(url, {
        ...rest,
        body,
        headers: buildHeaders(newToken),
      })
      if (response.status === 401) {
        tokenStorage.clear()
        notifySessionExpired()
      }
    }
  }

  return response
}

export async function apiFetch<T>(path: string, options: ApiFetchOptions = {}): Promise<T> {
  const response = await apiFetchRaw(path, options)

  if (!response.ok) {
    throw await parseApiError(response)
  }

  let payload: ApiSuccessResponse<T> | null = null
  try {
    payload = (await response.json()) as ApiSuccessResponse<T>
  } catch {
    payload = null
  }

  if (!payload || !payload.success) {
    throw new ApiError(response.status, {
      code: 'INVALID_RESPONSE',
      message: 'Respons server tidak sesuai format yang diharapkan.',
    })
  }

  return payload.data
}

export async function apiFetchPaginated<T>(
  path: string,
  options: ApiFetchOptions = {},
): Promise<{ data: T[]; meta: import('../types/api').PaginationMeta }> {
  const response = await apiFetchRaw(path, options)

  if (!response.ok) {
    throw await parseApiError(response)
  }

  let payload: import('../types/api').ApiPaginatedResponse<T> | null = null
  try {
    payload = (await response.json()) as import('../types/api').ApiPaginatedResponse<T>
  } catch {
    payload = null
  }

  if (!payload || !payload.success) {
    throw new ApiError(response.status, {
      code: 'INVALID_RESPONSE',
      message: 'Respons server tidak sesuai format yang diharapkan.',
    })
  }

  return {
    data: payload.data ?? [],
    meta: payload.meta,
  }
}

export function getApiBaseUrl(): string {
  return API_BASE_URL
}
