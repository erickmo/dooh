// One list screen: sort and paging live in the URL. The promo lists are small and fully loaded,
// so the sort and the page slice run here in the browser (column sortBy).
import type { Column } from '../components/DataTable'
import { sortRows, useListUrl } from './listUrl'

export function useListPage<T>(rows: T[] | undefined, columns: Column<T>[]) {
  const list = useListUrl({ sort: [['name', 'asc']], page_length: 10 })
  const [sortKey, sortOrder] = list.sort[0]
  const sorted = sortRows(rows ?? [], columns.find((c) => c.key === sortKey)?.sortBy, sortOrder)
  return {
    list,
    sortKey,
    sortOrder,
    page: sorted.slice(list.start, list.start + list.pageLength),
    total: sorted.length,
  }
}
