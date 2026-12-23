import type { ReactNode } from 'react'
import { Card, Icon, DataTable, Pager, type Column } from '../kit'

// Every list in the client area: a table in a card, with the pager under it. When a row can be opened,
// an arrow at the end of the row shows it (the row indicator). A title and an action can sit above the table.
export type ListPaging = { page: number; pages: number; total: number; pageSize: number; onPage: (page: number) => void; onPageSize?: (size: number) => void }

export function ListCard<T>({
  title,
  subtitle,
  extra,
  columns,
  rows,
  rowKey,
  sort,
  onSort,
  onRowClick,
  emptyText,
  emptyHint,
  paging,
}: {
  title?: string
  subtitle?: string
  extra?: ReactNode
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  sort?: { field: string; dir: 'asc' | 'desc' }
  onSort?: (field: string) => void
  onRowClick?: (row: T) => void
  emptyText?: string
  emptyHint?: string
  paging?: ListPaging
}) {
  const shown: Column<T>[] = onRowClick
    ? [...columns, { key: '_open', label: '', kind: 'actions', render: () => <Icon name="right" size={14} /> }]
    : columns
  return (
    <Card className="ui3-card--flush">
      {title && (
        <div className="flex flex-wrap items-start justify-between gap-3 px-5 pt-4 pb-3">
          <div className="ui3-card__titles">
            <h2>{title}</h2>
            {subtitle && <p>{subtitle}</p>}
          </div>
          {extra && <div className="ui3-card__extra">{extra}</div>}
        </div>
      )}
      <DataTable columns={shown} rows={rows} rowKey={rowKey} sort={sort} onSort={onSort} onRowClick={onRowClick} emptyText={emptyText} emptyHint={emptyHint} />
      {paging && <Pager page={paging.page} pages={paging.pages} total={paging.total} pageSize={paging.pageSize} onPage={paging.onPage} onPageSize={paging.onPageSize} />}
    </Card>
  )
}
