import { useCallback, useEffect, useState } from 'react'
import { api, errorText } from '../api'
import type { LoadState } from '../components/LoadMessage'

// Loads one GET path. reload() fetches it again. Old data stays on screen until the new data arrives.
// Each answer is tagged with the request it came from, so loading and error are derived, not set in the effect.
export function useLoad<T>(path: string | null): LoadState<T> {
  const [tick, setTick] = useState(0)
  const [result, setResult] = useState<{ key: string; data?: T; error?: string }>()
  const key = `${path}#${tick}`

  useEffect(() => {
    if (path === null) return
    let current = true
    api<T>('GET', path)
      .then((data) => {
        if (current) setResult({ key, data })
      })
      .catch((e: unknown) => {
        if (current) setResult({ key, error: errorText(e) })
      })
    return () => {
      current = false
    }
  }, [path, key])

  // The same function on every render, so a timer or an effect can depend on it.
  const reload = useCallback(() => setTick((t) => t + 1), [])
  const done = result?.key === key
  return {
    data: result?.data,
    error: done ? result.error : undefined,
    loading: path !== null && !done,
    reload,
  }
}
