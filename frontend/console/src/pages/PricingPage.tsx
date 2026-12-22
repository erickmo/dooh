import { useState } from 'react';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import MoneyInput from '../components/MoneyInput';
import { Button, type Column, DataTable, Icon, PageHeader, TextInput } from '../kit';
import { api, errorText } from '../api';
import { useLoad } from '../data/useLoad';

type Tier = { from_screens: number; price_per_month: number };
type TierRow = Tier & { i: number };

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

  // The tier table is the shared DataTable. Each column says what its cell shows; the inputs sit in the cells.
  const columns: Column<TierRow>[] = [
    { key: 'tier', label: 'Tier', primary: true, render: (r) => <span className="whitespace-nowrap">Tier {r.i + 1}</span> },
    {
      key: 'from',
      label: 'From screens *',
      render: (r) => <TextInput aria-label={`Tier ${r.i + 1} from screens`} type="number" min={1} required value={r.from_screens} onChange={(e) => change(r.i, 'from_screens', Number(e.target.value))} />,
    },
    {
      key: 'price',
      label: 'Rupiah per screen a month *',
      render: (r) => (
        <span className="ui3-money" data-cur="IDR">
          <MoneyInput aria-label={`Tier ${r.i + 1} rupiah per screen a month`} value={r.price_per_month} onChange={(n) => change(r.i, 'price_per_month', n)} />
        </span>
      ),
    },
    { key: 'remove', label: '', render: (r) => <Button variant="danger" size="small" onClick={() => remove(r.i)}>Remove</Button> },
  ];

  return (
    <div className="ui3-page pricing-page">
      <PageHeader title="Pricing" subtitle="What one screen costs each month, by how many screens the client has" />
      {!saved.data && (
        <Panel>
          <LoadMessage state={saved} failText="Could not load the prices." />
        </Panel>
      )}
      {saved.data && (
        <Panel title="Price tiers">
          <DataTable
            columns={columns}
            rows={rows.map((t, i) => ({ ...t, i }))}
            rowKey={(r) => String(r.i)}
            emptyText="No prices yet. Clients cannot buy months until you add a tier."
          />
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
