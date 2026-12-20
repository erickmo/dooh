// One list screen: sort and paging live in the URL. The promo lists are small and fully loaded,
// so the sort and the page slice run here in the browser. sortBy gives the value each sortable column sorts by.
import { sortRows, useListUrl, type SortRule } from './listUrl'

export function useListPage<T>(rows: T[] | undefined, sortBy: Record<string, (row: T) => string | number>, defaultSort: SortRule[]) {
  const list = useListUrl({ sort: defaultSort, page_length: 10 })
  const [sortKey, sortOrder] = list.sort[0]
  const sorted = sortRows(rows ?? [], sortBy[sortKey], sortOrder)
  const total = sorted.length
  const pages = Math.max(1, Math.ceil(total / list.pageLength))
  const page = Math.min(Math.floor(list.start / list.pageLength) + 1, pages)
  return {
    sort: { field: sortKey, dir: sortOrder },
    onSort: (field: string) => list.toggleSort(field),
    rows: sorted.slice((page - 1) * list.pageLength, page * list.pageLength),
    total,
    paging: {
      page,
      pages,
      total,
      pageSize: list.pageLength,
      onPage: (n: number) => list.setStart((n - 1) * list.pageLength),
      onPageSize: list.setPageLength,
    },
  }
}
