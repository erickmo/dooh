import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { t } from '../i18n'

// Table for lists. Under 720px the rows turn into stacked cards (uses the label on each cell).
export interface Column<T> {
  key: string;
  label: string;
  sortable?: boolean;
  primary?: boolean; // the main cell, shown in bold (and as the card title on small screens)
  kind?: 'number' | 'badge' | 'actions'; // number: right-aligned; badge: card header on small screens
  render: (row: T) => ReactNode;
}

export interface DataTableProps<T> {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T) => string;
  sort?: { field: string; dir: 'asc' | 'desc' };
  onSort?: (field: string) => void;
  onRowClick?: (row: T) => void;
  emptyText?: string;
  emptyHint?: string;
}

function SortMark({ dir }: { dir?: 'asc' | 'desc' }) {
  return (
    <svg className="ui3-sort__mark" width="8" height="12" viewBox="0 0 8 12" aria-hidden="true">
      <path d="M4 1 7 4.5H1z" opacity={dir === 'asc' ? 1 : dir ? 0.25 : 0.45} />
      <path d="M4 11 1 7.5h6z" opacity={dir === 'desc' ? 1 : dir ? 0.25 : 0.45} />
    </svg>
  );
}

export function DataTable<T>({ columns, rows, rowKey, sort, onSort, onRowClick, emptyText = t('Nothing here yet.'), emptyHint }: DataTableProps<T>) {
  if (rows.length === 0)
    return (
      <div className="ui3-empty">
        <span className="ui3-empty__icon"><Icon name="inbox" size={22} /></span>
        <strong>{emptyText}</strong>
        {emptyHint && <span>{emptyHint}</span>}
      </div>
    );
  return (
    <div className="ui3-table-wrap">
      <table className="ui3-table">
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} data-kind={c.kind} aria-sort={sort?.field === c.key ? (sort.dir === 'asc' ? 'ascending' : 'descending') : undefined}>
                {c.sortable && onSort ? (
                  <button type="button" className="ui3-sort" onClick={() => onSort(c.key)}>
                    {c.label}
                    <SortMark dir={sort?.field === c.key ? sort.dir : undefined} />
                  </button>
                ) : (
                  c.label
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr
              key={rowKey(row)}
              className={onRowClick ? 'ui3-table__row-link' : undefined}
              tabIndex={onRowClick ? 0 : undefined}
              onClick={onRowClick ? () => onRowClick(row) : undefined}
              onKeyDown={
                onRowClick
                  ? (e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        onRowClick(row);
                      }
                    }
                  : undefined
              }
            >
              {columns.map((c) => (
                <td key={c.key} data-label={c.label} data-primary={c.primary || undefined} data-kind={c.kind}>
                  {c.render(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
