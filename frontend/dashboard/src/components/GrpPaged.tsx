import { useState, type ReactNode } from 'react'
import { Pager } from '../kit'

// Paging (10 per page, kit pager) around any list, so cards keep their own look.
export default function GrpPaged<T>({ rows, children }: { rows: T[]; children: (page: T[]) => ReactNode }) {
  const [start, setStart] = useState(0)
  const [pageLength, setPageLength] = useState(10)
  const total = rows.length
  const pages = Math.max(1, Math.ceil(total / pageLength))
  // Keep the page inside the rows when some are removed.
  const first = Math.min(start, Math.max(0, Math.floor((total - 1) / pageLength) * pageLength))
  const page = Math.floor(first / pageLength) + 1
  return (
    <>
      {children(rows.slice(first, first + pageLength))}
      <Pager
        page={page}
        pages={pages}
        total={total}
        pageSize={pageLength}
        onPage={(n) => setStart((n - 1) * pageLength)}
        onPageSize={(n) => {
          setPageLength(n)
          setStart(0)
        }}
      />
    </>
  )
}
