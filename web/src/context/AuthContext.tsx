import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { getMeApi, loginApi, logoutApi, type LoginInput } from '../api/auth'
import { ApiError, subscribeSessionExpired, tokenStorage } from '../api/client'
import type { User, UserRole } from '../types/api'

interface AuthContextValue {
  user: User | null
  isAuthenticated: boolean
  isLoading: boolean
  login: (input: LoginInput) => Promise<User>
  logout: () => Promise<void>
  refreshUser: () => Promise<User | null>
  hasRole: (roles: UserRole[]) => boolean
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(() => tokenStorage.getUser())
  const [isLoading, setIsLoading] = useState<boolean>(() => {
    return Boolean(tokenStorage.getAccessToken() || tokenStorage.getRefreshToken())
  })

  useEffect(() => {
    const unsubscribe = subscribeSessionExpired(() => {
      setUser(null)
    })
    return unsubscribe
  }, [])

  useEffect(() => {
    let active = true

    const hydrateSession = async () => {
      const hasTokens = Boolean(tokenStorage.getAccessToken() || tokenStorage.getRefreshToken())
      if (!hasTokens) {
        if (active) setIsLoading(false)
        return
      }

      try {
        const me = await getMeApi()
        if (active) {
          tokenStorage.setUser(me)
          setUser(me)
        }
      } catch (err) {
        if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
          tokenStorage.clear()
          if (active) {
            setUser(null)
          }
        }
      } finally {
        if (active) {
          setIsLoading(false)
        }
      }
    }

    void hydrateSession()

    return () => {
      active = false
    }
  }, [])

  const login = useCallback(async (input: LoginInput): Promise<User> => {
    const result = await loginApi(input)
    tokenStorage.setSession(result)
    setUser(result.user)
    return result.user
  }, [])

  const logout = useCallback(async (): Promise<void> => {
    const refreshToken = tokenStorage.getRefreshToken()
    try {
      if (refreshToken) {
        await logoutApi(refreshToken)
      }
    } catch {
      // Tetap bersihkan sesi lokal meskipun revoke token di server gagal.
    } finally {
      tokenStorage.clear()
      setUser(null)
    }
  }, [])

  const refreshUser = useCallback(async (): Promise<User | null> => {
    try {
      const me = await getMeApi()
      tokenStorage.setUser(me)
      setUser(me)
      return me
    } catch {
      return null
    }
  }, [])

  const hasRole = useCallback(
    (roles: UserRole[]) => {
      if (!user) return false
      return roles.includes(user.role)
    },
    [user],
  )

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      isAuthenticated: Boolean(user),
      isLoading,
      login,
      logout,
      refreshUser,
      hasRole,
    }),
    [user, isLoading, login, logout, refreshUser, hasRole],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth harus digunakan di dalam AuthProvider')
  }
  return ctx
}
