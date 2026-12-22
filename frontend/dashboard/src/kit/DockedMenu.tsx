import { useId, useState, type ReactNode } from 'react';
import { Link, NavLink } from 'react-router';
import { Icon } from './Icon';

// The left pane of a split view (light, the same in both apps): a head, then a list of rows. Every left pane uses this, so they look the same.
// It is driven by config: the entries say what the rows are.
// A row with `to` is a link (it opens an address). A row with `onSelect` is a button (it changes the view in place).
// `meta` is a small value shown at the right of a row (for example a count).
// A group folds like an accordion: one group open at a time. The group that holds the active row opens on load.
// `empty` is shown when there are no entries (for example "No group matches.").

export type MenuRow = { key: string; label: string; active?: boolean; to?: string; end?: boolean; onSelect?: () => void; meta?: ReactNode };
export type MenuGroup = { key: string; label: string; rows: MenuRow[] };
export type MenuEntry = MenuRow | MenuGroup;

const isGroup = (e: MenuEntry): e is MenuGroup => 'rows' in e;

function Row({ row, indent }: { row: MenuRow; indent?: boolean }) {
  const cls = `ui3-divlist__item focus-visible:-outline-offset-2${indent ? ' pl-9' : ''}`;
  const body = (
    <>
      <span className="ui3-divlist__main">
        <strong>{row.label}</strong>
      </span>
      {row.meta !== undefined && <span className="ui3-divlist__meta">{row.meta}</span>}
    </>
  );
  if (row.to) {
    // With `active` given, the row is lit only when `active` says so (its exact address). Without it, the router decides.
    if (row.active !== undefined)
      return (
        <Link to={row.to} className={cls} aria-current={row.active ? 'true' : undefined}>
          {body}
        </Link>
      );
    return (
      <NavLink end={row.end} to={row.to} className={cls} aria-current="true">
        {body}
      </NavLink>
    );
  }
  return (
    <button type="button" className={cls} aria-current={row.active ? 'true' : undefined} onClick={row.onSelect}>
      {body}
    </button>
  );
}

export interface DockedMenuProps {
  head: ReactNode;
  entries: MenuEntry[];
  label: string;
  empty?: ReactNode;
}

export function DockedMenu({ head, entries, label, empty }: DockedMenuProps) {
  const holding = entries.find((e) => isGroup(e) && e.rows.some((r) => r.active))?.key ?? null;
  const menuId = useId();
  const [openKey, setOpenKey] = useState<string | null>(holding);
  const [seenHolding, setSeenHolding] = useState(holding);
  if (holding !== seenHolding) {
    setSeenHolding(holding);
    if (holding) setOpenKey(holding);
  }
  return (
    <div className="ui3-docs__nav">
      <div className="ui3-docked__head">{head}</div>
      {entries.length === 0 && empty !== undefined ? (
        <div className="ui3-docked__empty">{empty}</div>
      ) : (
        <nav aria-label={label}>
          <ul className="ui3-divlist" role="list">
            {entries.map((e) => {
              if (!isGroup(e)) {
                return (
                  <li key={e.key}>
                    <Row row={e} />
                  </li>
                );
              }
              const isOpen = openKey === e.key;
              const panelId = `${menuId}-${e.key}`;
              return (
                <li key={e.key}>
                  <button
                    type="button"
                    className="ui3-divlist__item focus-visible:-outline-offset-2"
                    aria-expanded={isOpen}
                    aria-controls={panelId}
                    onClick={() => setOpenKey(isOpen ? null : e.key)}
                  >
                    <span className="ui3-divlist__main">
                      <strong>{e.label}</strong>
                    </span>
                    <span className={isOpen ? 'shrink-0' : 'shrink-0 -rotate-90'} aria-hidden="true">
                      <Icon name="chevron" size={16} />
                    </span>
                  </button>
                  {isOpen && (
                    <ul id={panelId} className="ui3-divlist" role="list">
                      {e.rows.map((r) => (
                        <li key={r.key}>
                          <Row row={r} indent />
                        </li>
                      ))}
                    </ul>
                  )}
                </li>
              );
            })}
          </ul>
        </nav>
      )}
    </div>
  );
}
