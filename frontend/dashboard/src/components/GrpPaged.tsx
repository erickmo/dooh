import { useState, type ReactNode } from 'react'
import { Pager } from './DataTable'

// The paging of PagedTable (10 per page, same pager) around any list, so the cards keep their own look.
export default function GrpPaged<T>({ rows, children }: { rows: T[]; children: (page: T[]) => ReactNode }) {
  const [start, setStart] = useState(0)
  const [pageLength, setPageLength] = useState(10)
  const total = rows.length
  // Keep the page inside the rows when some are removed.
  const first = Math.min(start, Math.max(0, Math.floor((total - 1) / pageLength) * pageLength))
  return (
    <>
      {children(rows.slice(first, first + pageLength))}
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
