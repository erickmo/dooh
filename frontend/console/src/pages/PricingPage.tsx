import { useState, type CSSProperties } from 'react';
import Breadcrumbs from '../components/Breadcrumbs';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import MoneyInput from '../components/MoneyInput';
import { Button, FormField, Icon, PageHeader, TextInput } from '../kit';
import { api, errorText } from '../api';
import { useLoad } from '../data/useLoad';

type Tier = { from_screens: number; price_per_month: number };

// Prices for screens, in rupiah for each screen each month. A client pays the tier with the highest "From screens"
// that is not above its own screen count. Saving replaces every tier at once. With no tiers, clients cannot buy months.
export default function PricingPage() {
  const saved = useLoad<Tier[]>('/console/pricing');
  const [edit, setEdit] = useState<Tier[]>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const [done, setDone] = useState(false);
  const rows = edit ?? saved.data ?? [];

  function change(i: number, field: keyof Tier, value: number) {
    setEdit(rows.map((t, j) => (j === i ? { ...t, [field]: value } : t)));
    setDone(false);
  }

  function add() {
    const next = rows.length ? rows[rows.length - 1].from_screens + 1 : 1;
    setEdit([...rows, { from_screens: next, price_per_month: 0 }]);
    setDone(false);
  }

  function remove(i: number) {
    setEdit(rows.filter((_, j) => j !== i));
    setDone(false);
  }

  async function save() {
    setBusy(true);
    setError(undefined);
    setDone(false);
    try {
      await api('PUT', '/console/pricing', rows);
      setEdit(undefined);
      saved.reload();
      setDone(true);
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="ui3-page pricing-page">
      <Breadcrumbs items={[{ label: 'Pricing' }]} />
      <PageHeader title="Pricing" subtitle="What one screen costs each month, by how many screens the client has" />
      {!saved.data && (
        <Panel>
          <LoadMessage state={saved} failText="Could not load the prices." />
        </Panel>
      )}
      {saved.data && (
        <Panel title="Price tiers">
          {rows.length === 0 && <p className="ui3-trows__empty">No prices yet. Clients cannot buy months until you add a tier.</p>}
          {rows.length > 0 && (
            <div className="ui3-trows" style={{ '--cols': 'minmax(0, 1fr) minmax(0, 1.5fr) auto' } as CSSProperties}>
              <div className="ui3-trow ui3-trow--head" aria-hidden="true">
                <span><b>From screens<span className="ui3-field__req">*</span></b></span>
                <span><b>Rupiah per screen a month<span className="ui3-field__req">*</span></b></span>
                <span />
              </div>
              {rows.map((t, i) => (
                <div key={i} className="ui3-trow">
                  <span className="ui3-trow__num">Tier {i + 1}</span>
                  <FormField id={`tier-from-${i}`} label="From screens" required>
                    <TextInput id={`tier-from-${i}`} type="number" min={1} value={t.from_screens} onChange={(e) => change(i, 'from_screens', Number(e.target.value))} />
                  </FormField>
                  <FormField id={`tier-price-${i}`} label="Rupiah per screen a month" required>
                    <span className="ui3-money" data-cur="IDR">
                      <MoneyInput id={`tier-price-${i}`} value={t.price_per_month} onChange={(n) => change(i, 'price_per_month', n)} />
                    </span>
                  </FormField>
                  <Button variant="secondary" size="small" className="ui3-trow__remove" onClick={() => remove(i)}>
                    Remove
                  </Button>
                </div>
              ))}
            </div>
          )}
          {error && (
            <p role="alert" className="ui3-error-box mt-4">
              {error}
            </p>
          )}
          {done && (
            <p role="status" className="test-ok mt-4">
              Prices saved.
            </p>
          )}
          <div className="pricing-actions mt-4 flex flex-wrap gap-2 border-t border-line pt-4">
            <Button variant="secondary" onClick={add}>
              <Icon name="plus" size={14} /> Add tier
            </Button>
            <Button busy={busy} onClick={save}>
              Save prices
            </Button>
          </div>
        </Panel>
      )}
    </div>
  );
}
