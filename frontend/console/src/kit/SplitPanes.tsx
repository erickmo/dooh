import { useRef, useState, type ReactNode } from 'react';

// Two panes: the list and the result. On a computer they sit side by side.
// On a phone they are two full-width pages: swipe between them, or tap a tab.
// dark: the list pane is deep purple with light text (for a menu such as Settings).
export function SplitPanes({ list, detail, listLabel, detailLabel, fill, dark }: { list: ReactNode; detail: ReactNode; listLabel: string; detailLabel: string; fill?: boolean; dark?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  const [page, setPage] = useState<0 | 1>(0);
  const go = (i: 0 | 1) => ref.current?.scrollTo({ left: i * (ref.current?.clientWidth ?? 0), behavior: 'smooth' });
  const onScroll = () => {
    const el = ref.current;
    if (el) setPage(el.scrollLeft > el.clientWidth / 2 ? 1 : 0);
  };
  return (
    <>
      <div className="ui3-split__tabs" role="tablist">
        <button type="button" role="tab" aria-selected={page === 0} onClick={() => go(0)}>{listLabel}</button>
        <button type="button" role="tab" aria-selected={page === 1} onClick={() => go(1)}>{detailLabel}</button>
      </div>
      <div className={['ui3-split', fill && 'ui3-split--fill', dark && 'ui3-split--dark'].filter(Boolean).join(' ')} ref={ref} onScroll={onScroll}>
        <div className="ui3-split__list">{list}</div>
        <div className="ui3-split__detail">{detail}</div>
      </div>
    </>
  );
}
