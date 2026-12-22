import { useSearchParams } from 'react-router';
import Breadcrumbs from '../components/Breadcrumbs';
import { DockedMenu, type MenuEntry, SplitPanes } from '../kit';
import PricingPage from './PricingPage';
import QuotasPage from './QuotasPage';
import StoragePage from './StoragePage';
import MailSettingsPage from './MailSettingsPage';

// Settings in two panes: the sections on the left, the chosen section on the right.
// The chosen section lives in the address (?s=pricing, ?s=quotas, ?s=storage or ?s=email). Old addresses /pricing, /quotas, /storage and /sign-up redirect here.
const sections = [
  { key: 'pricing', label: 'Pricing', page: <PricingPage /> },
  { key: 'quotas', label: 'Quotas', page: <QuotasPage /> },
  { key: 'storage', label: 'Storage', page: <StoragePage /> },
];
// The mail server that sends sign-up emails. It sits under the Connection group, not at the top of the menu.
const emailSection = { key: 'email', label: 'Email connection', page: <MailSettingsPage /> };

export default function SettingsPage() {
  const [params, setParams] = useSearchParams();
  const current = [...sections, emailSection].find((s) => s.key === params.get('s')) ?? sections[0];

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
  const row = (s: { key: string; label: string }) => ({ key: s.key, label: s.label, active: s.key === current.key, onSelect: () => pick(s.key) });
  const entries: MenuEntry[] = [...sections.map(row), { key: 'connection', label: 'Connection', rows: [row(emailSection)] }];
  const list = <DockedMenu head={head} entries={entries} label="Settings sections" />;

  const detail = (
    <>
      <Breadcrumbs items={[{ label: 'Settings' }, { label: current.label }]} />
      {current.page}
    </>
  );

  return <SplitPanes listLabel="Sections" detailLabel={current.label} list={list} detail={detail} />;
}
