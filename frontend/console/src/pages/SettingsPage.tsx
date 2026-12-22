import { useSearchParams } from 'react-router';
import Breadcrumbs from '../components/Breadcrumbs';
import { SplitPanes } from '../kit/SplitPanes';
import PricingPage from './PricingPage';
import QuotasPage from './QuotasPage';
import StoragePage from './StoragePage';

// Settings in two panes: the sections on the left (dark), the chosen section on the right.
// The chosen section lives in the address (?s=pricing, ?s=quotas or ?s=storage). Old addresses /pricing, /quotas and /storage redirect here.
const sections = [
  { key: 'pricing', label: 'Pricing', hint: 'What one screen costs each month.', page: <PricingPage /> },
  { key: 'quotas', label: 'Quotas', hint: 'Free screens and storage for new clients.', page: <QuotasPage /> },
  { key: 'storage', label: 'Storage', hint: 'Where promo pictures are kept.', page: <StoragePage /> },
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

  const list = (
    <nav className="ui3-dark-menu" aria-label="Settings sections">
      <div className="ui3-dark-menu__head">Settings</div>
      <ul>
        {sections.map((s) => (
          <li key={s.key}>
            <button type="button" className="ui3-dark-menu__item" aria-current={s.key === current.key ? 'true' : undefined} onClick={() => pick(s.key)}>
              <strong>{s.label}</strong>
              <small>{s.hint}</small>
            </button>
          </li>
        ))}
      </ul>
    </nav>
  );

  const detail = (
    <>
      <Breadcrumbs items={[{ label: 'Settings' }, { label: current.label }]} />
      {current.page}
    </>
  );

  return <SplitPanes dark listLabel="Sections" detailLabel={current.label} list={list} detail={detail} />;
}
