import type { ReactNode } from 'react'
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp } from 'lucide-react'
import Select from './Select'
import { Skeleton } from './Skeleton'
import { t } from '../i18n'

export type Align = 'start' | 'center' | 'end'

export type Column<T> = {
  key: string
  header: ReactNode
  render: (row: T) => ReactNode
  /** Client-side sort key. Use sortable instead when the server sorts (ERP lists). */
  sortBy?: (row: T) => string | number
  sortable?: boolean
  /** Numbers and money: 'end' aligns the header and the cells to the right. */
  align?: Align
  /** A fixed width, for example 120 or '20%'. Left out: the table decides. */
  width?: string | number
  /** Keeps the cell on one line. Long text wraps by default. */
  nowrap?: boolean
  /** A hidden column is not drawn (for example, a column the user switched off). */
  hidden?: boolean
  /** Extra class on every cell of this column. */
  className?: string
  /** Extra class on the header cell of this column. */
  headerClassName?: string
}

export type DataTableProps<T> = {
  rows: T[]
  columns: Column<T>[]
  onRowClick?: (row: T) => void
  /** Shows the chevron at the end of each row. Default: on when rows are clickable. */
  openIndicator?: boolean
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
  onSort?: (key: string, additive: boolean) => void
  /** Text, or any node, shown when there are no rows. */
  empty?: ReactNode
  /** comfortable: the default spacing. compact: about half the cell padding, for dense lists. */
  density?: 'comfortable' | 'compact'
  /** Alternate row colour, to follow long lists across the row. */
  striped?: boolean
  /** Keeps the header in view while the card scrolls. */
  stickyHeader?: boolean
  /** Shows placeholder rows instead of the data while it loads. */
  loading?: boolean
  /** How many placeholder rows to show while loading. */
  loadingRows?: number
  /** Extra class for each row, for example to tint a row by its status. */
  rowClassName?: (row: T) => string | undefined
  /** Accessible name for the table, read by screen readers. */
  caption?: string
}

// Our ids are numbers in some lists and strings in others.
type Ref = { id: string | number }

// Controlled table. Sorting and paging state live in the URL (see data/listUrl).
// With onRowClick, each row shows an indicator at the end on hover or keyboard focus. The indicator opens the row.
export default function DataTable<T extends Ref>({
  rows,
  columns: allColumns,
  onRowClick,
  openIndicator,
  sortBy,
  sortOrder,
  onSort,
  empty = t('No results.'),
  density = 'comfortable',
  striped = false,
  stickyHeader = false,
  loading = false,
  loadingRows = 4,
  rowClassName,
  caption,
}: DataTableProps<T>) {
  const columns = allColumns.filter((c) => !c.hidden)
  const showOpen = openIndicator ?? !!onRowClick
  const span = columns.length + (showOpen ? 1 : 0)
  const tableCls = ['data-table', density === 'compact' ? 'density-compact' : '', striped ? 'striped' : ''].filter(Boolean).join(' ')
  return (
    <div className={stickyHeader ? 'table-wrap sticky' : 'table-wrap'}>
      <table className={tableCls}>
        {caption && <caption className="sr-only">{caption}</caption>}
        <thead>
          <tr>
            {columns.map((c) => {
              const sortable = !!onSort && (c.sortable ?? !!c.sortBy)
              const active = sortBy === c.key
              const label = typeof c.header === 'string' ? c.header : c.key
              const cls = [sortable ? 'sortable' : '', c.align === 'end' ? 'align-end' : '', c.align === 'center' ? 'align-center' : '', c.headerClassName ?? '']
                .filter(Boolean)
                .join(' ')
              return (
                <th
                  key={c.key}
                  className={cls || undefined}
                  style={c.width !== undefined ? { width: c.width } : undefined}
                  onClick={sortable ? (e) => onSort(c.key, e.shiftKey) : undefined}
                  aria-sort={active ? (sortOrder === 'asc' ? 'ascending' : 'descending') : undefined}
                >
                  <span className="th-inner">
                    {sortable ? (
                      <button type="button" className="th-sort" aria-label={t('Sort by {label}', { label })}>
                        {c.header}
                        {active && (sortOrder === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                      </button>
                    ) : (
                      c.header
                    )}
                  </span>
                </th>
              )
            })}
            {showOpen && <th className="row-open-head" aria-hidden="true" />}
          </tr>
        </thead>
        <tbody>
          {loading &&
            Array.from({ length: loadingRows }, (_, i) => (
              <tr key={`loading-${i}`} aria-hidden="true">
                <td colSpan={span}>
                  <Skeleton height={14} />
                </td>
              </tr>
            ))}
          {!loading && rows.length === 0 && (
            <tr>
              <td colSpan={span} className="muted">{empty}</td>
            </tr>
          )}
          {!loading &&
            rows.map((row) => (
              <tr
                key={row.id}
                className={[onRowClick ? 'clickable' : '', rowClassName?.(row) ?? ''].filter(Boolean).join(' ') || undefined}
                tabIndex={onRowClick ? 0 : undefined}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                onKeyDown={
                  onRowClick
                    ? (e) => {
                        // preventDefault stops the Enter keypress from clicking whatever gets focus next (the drawer close button).
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault()
                          onRowClick(row)
                        }
                      }
                    : undefined
                }
              >
                {columns.map((c) => {
                  const cls = [c.align === 'end' ? 'align-end' : '', c.align === 'center' ? 'align-center' : '', c.nowrap ? 'nowrap' : '', c.className ?? '']
                    .filter(Boolean)
                    .join(' ')
                  return (
                    <td key={c.key} className={cls || undefined}>
                      {c.render(row)}
                    </td>
                  )
                })}
                {showOpen && (
                  <td className="row-open" aria-hidden="true">
                    <ChevronRight size={18} />
                  </td>
                )}
              </tr>
            ))}
        </tbody>
      </table>
    </div>
  )
}

export type PagerProps = {
  start: number
  pageLength: number
  total: number
  onStart: (start: number) => void
  onPageLength: (n: number) => void
  /** Choices in the page-size menu. Default 6, 10, 20, 50. */
  pageSizes?: number[]
  /** Shows "1–10 of 42" before the controls. Default true. */
  showTotal?: boolean
}

const PAGE_SIZES = [6, 10, 20, 50]

// Frappe-style pager: start offset and page_length, both controlled by the caller.
export function Pager({ start, pageLength, total, onStart, onPageLength, pageSizes = PAGE_SIZES, showTotal = true }: PagerProps) {
  const pages = Math.max(1, Math.ceil(total / pageLength))
  const current = Math.floor(start / pageLength) + 1
  const from = total === 0 ? 0 : start + 1
  const to = Math.min(total, start + pageLength)
  return (
    <div className="pager">
      {showTotal ? <span className="muted small">{total === 0 ? t('0 items') : t('{from}–{to} of {total}', { from, to, total })}</span> : <span />}
      <div className="pager-btns">
        <div className="pager-size">
          <Select
            ariaLabel={t('Rows per page')}
            value={String(pageLength)}
            onChange={(v) => onPageLength(Number(v))}
            options={pageSizes.map((n) => ({ value: String(n), label: t('{n} / page', { n }) }))}
          />
        </div>
        <button type="button" className="icon-btn small" disabled={current <= 1} onClick={() => onStart(Math.max(0, start - pageLength))} aria-label={t('Previous page')}>
          <ChevronLeft size={16} />
        </button>
        <span className="small">{current} / {pages}</span>
        <button type="button" className="icon-btn small" disabled={current >= pages} onClick={() => onStart(start + pageLength)} aria-label={t('Next page')}>
          <ChevronRight size={16} />
        </button>
      </div>
    </div>
  )
}
