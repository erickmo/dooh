import { useSearchParams } from 'react-router';
import Breadcrumbs from '../components/Breadcrumbs';
import { DockedMenu, type MenuEntry } from '../components/DockedMenu';
import { SplitPanes } from '../kit/SplitPanes';
import PricingPage from './PricingPage';
import QuotasPage from './QuotasPage';
import StoragePage from './StoragePage';

// Settings in two panes: the sections on the left (dark), the chosen section on the right.
// The chosen section lives in the address (?s=pricing, ?s=quotas or ?s=storage). Old addresses /pricing, /quotas and /storage redirect here.
const sections = [
  { key: 'pricing', label: 'Pricing', page: <PricingPage /> },
  { key: 'quotas', label: 'Quotas', page: <QuotasPage /> },
  { key: 'storage', label: 'Storage', page: <StoragePage /> },
];

export default function SettingsPage() {
  const [params, setParams] = useSearchParams();
  const current = sections.find((s) => s.key === params.get('s')) ?? sections[0];

  // Switching section closes any open dialog of the old section.
  const pick = (key: string) =>
    setParams(
      (p) => {
        const next = new URLSearchParams(p);
        next.set('s', key);
        next.delete('dialog');
        next.delete('item');
        return next;
      },
      { replace: true },
    );

  // The left pane is the shared DockedMenu, the same as the client page, so both panes look alike.
  const head = (
    <div className="grid min-w-0 gap-1">
      <h2 className="text-[20px] leading-7">Settings</h2>
    </div>
  );
  const entries: MenuEntry[] = sections.map((s) => ({ key: s.key, label: s.label, active: s.key === current.key, onSelect: () => pick(s.key) }));
  const list = <DockedMenu head={head} entries={entries} label="Settings sections" />;

  const detail = (
    <>
      <Breadcrumbs items={[{ label: 'Settings' }, { label: current.label }]} />
      {current.page}
    </>
  );

  return <SplitPanes dark listLabel="Sections" detailLabel={current.label} list={list} detail={detail} />;
}
