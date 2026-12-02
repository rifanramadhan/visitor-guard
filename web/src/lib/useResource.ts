import { useEffect, useState } from 'react'
import { toApiError } from './api'

export type Resource<T> = { data?: T; error?: string; reload: () => void }

export function useResource<T>(key: string, load: (signal: AbortSignal) => Promise<T>): Resource<T> {
  const [state, setState] = useState<{ data?: T; error?: string }>({})
  const [version, setVersion] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    load(controller.signal)
      .then((data) => setState({ data }))
      .catch((reason) => {
        if (!controller.signal.aborted) setState({ error: toApiError(reason).message })
      })
    return () => controller.abort()
  }, [key, version])

  return { ...state, reload: () => setVersion((current) => current + 1) }
}
