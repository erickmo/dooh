import type { ReactNode } from 'react';
import { useSearchParams } from 'react-router';
import Breadcrumbs from './Breadcrumbs';
import { DockedMenu, type MenuEntry, SplitPanes } from '../kit';

// A page in two panes: its sections on the left, the open section on the right. Driven by config: Settings and Reports
// only list their sections. The open section lives in the address (?s=<key>), so a link opens it. Sections with the same
// `group` fold together under that name.
export type Section = { key: string; label: string; group?: string; page: ReactNode };

export function SectionPage({ title, sections }: { title: string; sections: Section[] }) {
  const [params, setParams] = useSearchParams();
  const current = sections.find((s) => s.key === params.get('s')) ?? sections[0];

  // A new section starts clean: the old one's dialog, sort and page do not carry over.
  const pick = (key: string) => setParams({ s: key }, { replace: true });
  const row = (s: Section) => ({ key: s.key, label: s.label, active: s.key === current.key, onSelect: () => pick(s.key) });

  const entries: MenuEntry[] = [];
  for (const s of sections) {
    if (!s.group) {
      entries.push(row(s));
      continue;
    }
    const open = entries.find((e) => e.key === `group-${s.group}`);
    if (open && 'rows' in open) open.rows.push(row(s));
    else entries.push({ key: `group-${s.group}`, label: s.group, rows: [row(s)] });
  }

  return (
    <SplitPanes
      listLabel="Sections"
      detailLabel={current.label}
      list={<DockedMenu head={<h2 className="text-base">{title}</h2>} entries={entries} label={`${title} sections`} />}
      detail={
        <>
          <Breadcrumbs items={[{ label: title }, { label: current.label }]} />
          {current.page}
        </>
      }
    />
  );
}
