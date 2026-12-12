// List state in the URL. Copied from ui2 (data/listUrl.ts) and trimmed: the promo lists have no filters,
// and the ERP query helpers (shared/erp) are removed. Kept: sort, start and page_length.
//   &sort=[["field","asc"|"desc"], ...]   the first rule is the main sort
//   &start=<offset>&page_length=<rows>
// Defaults are left out of the URL so plain list links stay short.
import { useCallback } from 'react'
import { useSearchParams } from 'react-router'

export type SortOrder = 'asc' | 'desc'
export type SortRule = [field: string, order: SortOrder]

function readSort(raw: string | null): SortRule[] | undefined {
  if (!raw) return undefined
  try {
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return undefined
    const rules = parsed.filter(
      (r): r is SortRule => Array.isArray(r) && r.length === 2 && typeof r[0] === 'string' && (r[1] === 'asc' || r[1] === 'desc'),
    )
    return rules.length > 0 ? rules : undefined
  } catch {
    return undefined
  }
}

export function useListUrl(defaults: { sort: SortRule[]; page_length?: number }) {
  const [search, setSearch] = useSearchParams()

  const sort = readSort(search.get('sort')) ?? defaults.sort
  const pageLength = Number(search.get('page_length')) || defaults.page_length || 6
  const start = Math.max(0, Number(search.get('start')) || 0)

  // Null or '' removes the key. A sort change resets start to 0; a page move keeps it.
  const write = useCallback(
    (patch: Record<string, string | null>, keepStart = false) => {
      setSearch((prev) => {
        const next = new URLSearchParams(prev)
        for (const [key, value] of Object.entries(patch)) {
          if (value === null || value === '') next.delete(key)
          else next.set(key, value)
        }
        if (!keepStart) next.delete('start')
        return next
      })
    },
    [setSearch],
  )

  const setStart = useCallback((n: number) => write({ start: n > 0 ? String(n) : null }, true), [write])
  const setPageLength = useCallback((n: number) => write({ page_length: n === defaults.page_length ? null : String(n) }), [write, defaults.page_length])

  // Click: sort by field, flip if it is the only rule. Shift+click: add or flip it as a secondary rule.
  const toggleSort = useCallback(
    (field: string, additive = false) => {
      const current = sort.find(([f]) => f === field)
      const order: SortOrder = current?.[1] === 'asc' ? 'desc' : 'asc'
      const next: SortRule[] = additive
        ? current
          ? sort.map((r): SortRule => (r[0] === field ? [field, order] : r))
          : [...sort, [field, 'asc']]
        : [[field, order]]
      write({ sort: JSON.stringify(next) })
    },
    [sort, write],
  )

  return { sort, start, pageLength, setStart, setPageLength, toggleSort }
}

// Stable sort by one accessor. No accessor (the column has no sortBy) keeps the order as it is.
export function sortRows<T>(rows: T[], accessor: ((row: T) => string | number) | undefined, order: SortOrder): T[] {
  if (!accessor) return rows
  const sign = order === 'asc' ? 1 : -1
  return [...rows].sort((a, b) => {
    const x = accessor(a)
    const y = accessor(b)
    return (x < y ? -1 : x > y ? 1 : 0) * sign
  })
}
