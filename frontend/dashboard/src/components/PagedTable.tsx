import { useState, type ReactNode } from 'react'
import DataTable, { Pager, type Column } from './DataTable'

type Ref = { id: string | number }

// A DataTable with its own pager, for a table inside a detail page card (its paging is not in the URL).
// The rows are already in the browser, so paging is a slice of them.
export default function PagedTable<T extends Ref>({
  rows,
  columns,
  onRowClick,
  loading,
  empty,
}: {
  rows: T[]
  columns: Column<T>[]
  onRowClick?: (row: T) => void
  loading?: boolean
  empty?: ReactNode
}) {
  const [start, setStart] = useState(0)
  const [pageLength, setPageLength] = useState(10)
  const total = rows.length
  // Keep the page inside the rows when some are removed.
  const first = Math.min(start, Math.max(0, Math.floor((total - 1) / pageLength) * pageLength))
  return (
    <>
      <DataTable rows={rows.slice(first, first + pageLength)} columns={columns} onRowClick={onRowClick} loading={loading} empty={empty} />
      <Pager
        start={first}
        pageLength={pageLength}
        total={total}
        onStart={setStart}
        onPageLength={(n) => {
          setPageLength(n)
          setStart(0)
        }}
      />
    </>
  )
}
