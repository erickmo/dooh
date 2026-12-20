import { useState } from 'react';
import Breadcrumbs from '../components/Breadcrumbs';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, FormField, PageHeader, TextInput } from '../kit';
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
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: 'Pricing' }]} />
      <PageHeader title="Pricing" subtitle="What one screen costs each month, by how many screens the client has" />
      {!saved.data && (
        <Panel>
          <LoadMessage state={saved} failText="Could not load the prices." />
        </Panel>
      )}
      {saved.data && (
        <Panel title="Price tiers">
          {rows.length === 0 && <p className="ui3-muted">No prices yet. Clients cannot buy months until you add a tier.</p>}
          {rows.map((t, i) => (
            <div key={i} className="mb-3 flex flex-wrap items-end gap-3">
              <FormField id={`tier-from-${i}`} label="From screens" required>
                <TextInput id={`tier-from-${i}`} type="number" min={1} value={t.from_screens} onChange={(e) => change(i, 'from_screens', Number(e.target.value))} />
              </FormField>
              <FormField id={`tier-price-${i}`} label="Rupiah per screen a month" required>
                <TextInput id={`tier-price-${i}`} type="number" min={1} value={t.price_per_month} onChange={(e) => change(i, 'price_per_month', Number(e.target.value))} />
              </FormField>
              <Button variant="secondary" onClick={() => remove(i)}>
                Remove
              </Button>
            </div>
          ))}
          {error && (
            <p role="alert" className="ui3-error-box">
              {error}
            </p>
          )}
          {done && (
            <p role="status" className="test-ok">
              Prices saved.
            </p>
          )}
          <div className="mt-4 flex flex-wrap gap-2">
            <Button variant="secondary" onClick={add}>
              Add tier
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
