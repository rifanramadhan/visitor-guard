import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { Alert } from '../components/Alert'
import { Button } from '../components/Button'
import { api, ApiError, toApiError, UNAUTHORIZED } from '../lib/api'
import type { User } from '../lib/types'

type Auth = { user: User | null; setUser: (user: User | null) => void }

const AuthContext = createContext<Auth | null>(null)

export function useAuth() {
  const auth = useContext(AuthContext)
  if (!auth) throw new Error('AuthProvider is missing')
  return auth
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>()
  const [error, setError] = useState('')
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const clear = () => setUser(null)
    window.addEventListener(UNAUTHORIZED, clear)
    return () => window.removeEventListener(UNAUTHORIZED, clear)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    api<User>('GET', '/me', undefined, controller.signal)
      .then(setUser)
      .catch((reason) => {
        if (controller.signal.aborted) return
        if (reason instanceof ApiError && reason.status === 401) return
        setError(toApiError(reason).message)
      })
    return () => controller.abort()
  }, [attempt])

  function retry() {
    setError('')
    setAttempt(attempt + 1)
  }

  if (error)
    return (
      <main className="mx-auto mt-24 max-w-md space-y-4 p-4">
        <Alert title="Aplikasi gagal dimuat" message={error} />
        <Button onClick={retry}>Coba Lagi</Button>
      </main>
    )
  if (user === undefined)
    return (
      <p role="status" className="mt-24 text-center text-muted">
        Memuat...
      </p>
    )
  return <AuthContext value={{ user, setUser }}>{children}</AuthContext>
}
