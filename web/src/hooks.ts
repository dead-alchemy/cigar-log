import { useCallback, useEffect, useState, useSyncExternalStore } from 'react'

function subscribeToHash(onChange: () => void) {
  window.addEventListener('hashchange', onChange)
  return () => window.removeEventListener('hashchange', onChange)
}

/** The current route, such as "/cigars/3" for the URL "#/cigars/3". */
export function useRoute(): string {
  return useSyncExternalStore(subscribeToHash, () => window.location.hash.slice(1) || '/')
}

/** Loads data on mount, when `load` changes, and when `reload` is called. */
export function useLoad<T>(load: () => Promise<T>) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [version, setVersion] = useState(0)

  useEffect(() => {
    let current = true // ignore the answer if a newer request replaced this one
    load().then(
      (result) => {
        if (!current) return
        setData(result)
        setError(null)
      },
      (err: Error) => {
        if (current) setError(err.message)
      },
    )
    return () => {
      current = false
    }
  }, [load, version])

  const reload = useCallback(() => setVersion((v) => v + 1), [])
  return { data, error, reload }
}
