import { createContext, useContext, useState, useEffect, type ReactNode } from 'react'
import { authApi, type CurrentUser } from '../api/auth'

interface AuthContextType {
  isAuthenticated: boolean
  isLoading: boolean
	user: CurrentUser | null
	permissions: Record<string, 'read' | 'write'>
	login: (token: string) => Promise<void>
  logout: () => void
	can: (resource: string, action?: 'read' | 'write') => boolean
	canManageTeam: boolean
}

const AuthContext = createContext<AuthContextType | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  // Optimistic: if a token is in storage, treat user as authenticated immediately.
  // A background /me call silently revokes it if the token is expired/invalid.
  const hasToken = !!localStorage.getItem('token')
  const [isAuthenticated, setIsAuthenticated] = useState(hasToken)
  const [isLoading, setIsLoading] = useState(hasToken)
	const [user, setUser] = useState<CurrentUser | null>(null)
	const [permissions, setPermissions] = useState<Record<string, 'read' | 'write'>>({})

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      setIsLoading(false)
      return
    }

    // Verify token in background; keep optimistic auth state until check completes
    authApi.me()
		.then(({ data }) => {
			setUser(data.user)
			setPermissions(data.permissions)
        setIsAuthenticated(true)
      })
      .catch(() => {
        // only clear token on explicit failure
        localStorage.removeItem('token')
        setIsAuthenticated(false)
			setUser(null)
			setPermissions({})
      })
      .finally(() => setIsLoading(false))
  }, [])

	const login = async (token: string) => {
    localStorage.setItem('token', token)
		try {
			const { data } = await authApi.me()
			setUser(data.user)
			setPermissions(data.permissions)
			setIsAuthenticated(true)
		} catch (error) {
			localStorage.removeItem('token')
			throw error
		}
  }

  const logout = () => {
    localStorage.removeItem('token')
    setIsAuthenticated(false)
		setUser(null)
		setPermissions({})
  }

	const can = (resource: string, action: 'read' | 'write' = 'read') => {
		const level = permissions['*'] || permissions[resource]
		return level === 'write' || (level === 'read' && action === 'read')
	}
	const canManageTeam = user?.role === 'owner' || user?.role === 'admin'

  return (
		<AuthContext.Provider value={{ isAuthenticated, isLoading, user, permissions, login, logout, can, canManageTeam }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider')
  return ctx
}
