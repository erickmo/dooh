import { Icon } from './Icon';
import { SearchableSelect } from './SearchableSelect';
import { t } from '../i18n'

const SIZES = [8, 10, 20, 50];

export interface PagerProps {
  page: number;
  pages: number;
  total: number;
  pageSize?: number; // when given, shows "Showing 1–8 of 24"
  onPage: (page: number) => void;
  onPageSize?: (size: number) => void; // when given, shows a "Rows per page" choice
}

// Page numbers to show: all when few, else first, last and the ones around the current page (0 = gap).
export function pageList(page: number, pages: number): number[] {
  if (pages <= 7) return Array.from({ length: pages }, (_, i) => i + 1);
  const out: number[] = [];
  for (let p = 1; p <= pages; p++) {
    if (p === 1 || p === pages || Math.abs(p - page) <= 1) out.push(p);
    else if (out[out.length - 1] !== 0) out.push(0);
  }
  return out;
}

export function Pager({ pages, total, pageSize, onPage, onPageSize, ...rest }: PagerProps) {
  const page = Math.min(Math.max(1, rest.page), pages); // a page number from the URL may be too big
  const from = pageSize ? Math.min(total, (page - 1) * pageSize + 1) : 0;
  const to = pageSize ? Math.min(total, page * pageSize) : 0;
  return (
    <nav className="ui3-pager" aria-label={t('Pages')}>
      <div className="ui3-pager__left">
        {onPageSize && pageSize && (
          <label className="ui3-pager__size">
            <span>{t('Rows')}</span>
            <span className="ui3-pager__size-select">
              <SearchableSelect
                id="page-size"
                options={SIZES.map((n) => ({ value: String(n), label: String(n) }))}
                value={String(pageSize)}
                clearable={false}
                onChange={(v) => onPageSize(Number(v))}
              />
            </span>
          </label>
        )}
      <span className="ui3-pager__info">
        {pageSize && total ? (
          <><strong>{from}–{to}</strong> {t('of')} <strong>{total}</strong></>
        ) : (
          <>{total} {t(total === 1 ? 'item' : 'items')}</>
        )}
      </span>
      </div>
      <div className="ui3-pager__pages">
        <button type="button" className="ui3-pager__btn" aria-label={t('Previous page')} disabled={page <= 1} onClick={() => onPage(page - 1)}>
          <Icon name="left" size={14} />
        </button>
        {pageList(page, pages).map((p, i) =>
          p === 0 ? (
            <span key={`gap-${i}`} className="ui3-pager__gap">…</span>
          ) : (
            <button key={p} type="button" className="ui3-pager__btn" aria-current={p === page ? 'page' : undefined} aria-label={t('Page {n}', { n: p })} onClick={() => onPage(p)}>
              {p}
            </button>
          ),
        )}
        <button type="button" className="ui3-pager__btn" aria-label={t('Next page')} disabled={page >= pages} onClick={() => onPage(page + 1)}>
          <Icon name="right" size={14} />
        </button>
      </div>
    </nav>
  );
}
