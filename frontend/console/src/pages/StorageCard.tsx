import { useState, type FormEvent } from 'react';
import { LoadMessage } from '../components/LoadMessage';
import MoneyInput from '../components/MoneyInput';
import { Panel } from '../components/Panel';
import { Button, type Column, DataTable, FormField, TextInput } from '../kit';
import { api, errorText } from '../api';
import { useLoad } from '../data/useLoad';

type Pack = { size_mb: number; price_per_month: number };
type StorageSettings = { free_storage_mb: number; video_cap_mb: number; packs: Pack[] };

// Storage for clients: the free storage each client gets, the largest video allowed, and the packs clients may buy.
// A pack is storage in MB for one month, at a price a month in rupiah. Saving replaces the whole list of packs.
export default function StorageCard() {
  const load = useLoad<StorageSettings>('/console/storage-settings');
  const [draft, setDraft] = useState<StorageSettings>();
  const [error, setError] = useState<string>();
  const [saved, setSaved] = useState(false);
  const [busy, setBusy] = useState(false);
  const shown = draft ?? load.data;

  function edit(next: StorageSettings) {
    setDraft(next);
    setError(undefined);
    setSaved(false);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!shown) return;
    const problem = check(shown);
    if (problem) {
      setError(problem);
      return;
    }
    setBusy(true);
    setError(undefined);
    setSaved(false);
    try {
      await api<StorageSettings>('PUT', '/console/storage-settings', shown);
      setDraft(undefined);
      setSaved(true);
      load.reload();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  // The pack table is the shared DataTable: one config row per pack, with the inputs in the cells.
  const setPack = (i: number, patch: Partial<Pack>) => shown && edit({ ...shown, packs: shown.packs.map((x, j) => (j === i ? { ...x, ...patch } : x)) });
  const packColumns: Column<Pack & { i: number }>[] = [
    {
      key: 'size',
      label: 'Size in MB',
      render: (r) => <TextInput aria-label={`Pack ${r.i + 1} size in MB`} type="number" min={1} value={r.size_mb} onChange={(e) => setPack(r.i, { size_mb: Number(e.target.value) })} />,
    },
    {
      key: 'price',
      label: 'Price a month',
      render: (r) => (
        <MoneyInput aria-label={`Pack ${r.i + 1} price a month in rupiah`} value={r.price_per_month} onChange={(n) => setPack(r.i, { price_per_month: n })} />
      ),
    },
    {
      key: 'remove',
      label: '',
      render: (r) => (
        <Button variant="danger" onClick={() => shown && edit({ ...shown, packs: shown.packs.filter((_, j) => j !== r.i) })}>
          Remove
        </Button>
      ),
    },
  ];
  return (
    <Panel title="Storage quota">
      {!shown && <LoadMessage state={load} failText="Could not load the storage settings." />}
      {shown && (
        <form id="storage-quota-form" onSubmit={onSubmit} noValidate className="grid gap-4">
          <p className="ui3-muted">
            Pictures count by their size. Each client gets the free storage below, and can buy packs from its wallet for more. A video may not be larger than
            the video size cap (video upload comes later).
          </p>
          <FormField id="quota-free-storage" label="Free storage for each client, in MB" help="0 means no free storage. One MB is 1,048,576 bytes.">
            <TextInput
              id="quota-free-storage"
              type="number"
              min={0}
              max={10000}
              inputMode="numeric"
              value={shown.free_storage_mb}
              onChange={(e) => edit({ ...shown, free_storage_mb: Number(e.target.value) })}
            />
          </FormField>
          <FormField id="quota-video-cap" label="Largest video allowed, in MB">
            <TextInput
              id="quota-video-cap"
              type="number"
              min={1}
              max={10000}
              inputMode="numeric"
              value={shown.video_cap_mb}
              onChange={(e) => edit({ ...shown, video_cap_mb: Number(e.target.value) })}
            />
          </FormField>
          <h3 className="font-semibold">Packs clients can buy</h3>
          <DataTable
            columns={packColumns}
            rows={shown.packs.map((p, i) => ({ ...p, i }))}
            rowKey={(r) => String(r.i)}
            emptyText="No packs yet. Clients can use only the free storage."
          />
          <div>
            <Button variant="secondary" onClick={() => edit({ ...shown, packs: [...shown.packs, { size_mb: 100, price_per_month: 10000 }] })}>
              Add pack
            </Button>
          </div>
          {error && (
            <p role="alert" className="ui3-error-box">
              {error}
            </p>
          )}
          {saved && !error && (
            <p role="status" className="test-ok">
              Saved.
            </p>
          )}
          <div>
            <Button type="submit" busy={busy}>
              Save
            </Button>
          </div>
        </form>
      )}
    </Panel>
  );
}

// check returns the first problem with the settings, in words the developer can act on, or '' when all is well.
function check(s: StorageSettings): string {
  if (!Number.isInteger(s.free_storage_mb) || s.free_storage_mb < 0 || s.free_storage_mb > 10000) return 'Enter free storage from 0 to 10000 MB.';
  if (!Number.isInteger(s.video_cap_mb) || s.video_cap_mb < 1 || s.video_cap_mb > 10000) return 'Enter a video size cap from 1 to 10000 MB.';
  if (s.packs.length > 20) return 'Keep at most 20 packs.';
  for (const p of s.packs) {
    if (!Number.isInteger(p.size_mb) || p.size_mb < 1 || p.size_mb > 100000) return 'Each pack needs a size from 1 to 100000 MB.';
    if (!Number.isInteger(p.price_per_month) || p.price_per_month < 1 || p.price_per_month > 100000000)
      return 'Each pack needs a price from 1 to 100000000 rupiah a month.';
  }
  return '';
}
