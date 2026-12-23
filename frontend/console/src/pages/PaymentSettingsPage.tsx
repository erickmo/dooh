import { useState, type FormEvent } from 'react';
import { Link } from 'react-router';
import { api, errorText } from '../api';
import { ConnectionTest } from '../components/ConnectionTest';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { Button, DetailList, Dialog, FormField, PageHeader, SelectInput, StatusBadge, TextInput } from '../kit';
import type { DashboardAddress, PaymentSettings } from '../types';

type Mode = PaymentSettings['mode'];
const MODES: Record<Mode, { label: string; choice: string; tone: 'neutral' | 'warning' | 'success' }> = {
  off: { label: 'Off', choice: 'Off: clients cannot pay online', tone: 'neutral' },
  sandbox: { label: 'Test', choice: 'Test: no real money (Midtrans sandbox)', tone: 'warning' },
  production: { label: 'Live', choice: 'Live: real money (Midtrans production)', tone: 'success' },
};

// Online payment through Midtrans: clients pay for screen months and storage packs by QR code (QRIS) in their dashboard.
// Keys are never shown, only whether one is saved. The change dialog has its own address: ?dialog=change-payment.
export default function PaymentSettingsPage() {
  const settings = useLoad<PaymentSettings>('/console/payment-settings');
  const address = useLoad<DashboardAddress>('/console/dashboard-address');
  const { dialog, open, close } = useDialogUrl();
  const s = settings.data;
  const site = address.data?.address.replace(/\/+$/, '');

  return (
    <div className="ui3-page narrow-page">
      <PageHeader title="Online payment" subtitle="Clients pay for screen months and storage packs by QR code (QRIS), through Midtrans" />
      {!s && (
        <Panel>
          <LoadMessage state={settings} failText="Could not load the payment settings." />
        </Panel>
      )}
      {s?.mode === 'sandbox' && (
        <p className="warn-box">
          Test mode: no real money moves, but a test payment still turns on screens and storage. Anyone can make one. Do not leave it on for real clients.
        </p>
      )}
      {s && (
        <Panel title="Midtrans">
          <DetailList
            look="rows"
            items={[
              { label: 'Online payment', value: <StatusBadge label={MODES[s.mode].label} tone={MODES[s.mode].tone} /> },
              { label: 'Test server key', value: s.sandbox_key_saved ? 'Saved' : 'Not saved' },
              { label: 'Live server key', value: s.production_key_saved ? 'Saved' : 'Not saved' },
              s.from_server_file && { label: 'Where from', value: "The server's own settings file" },
            ]}
          />
          <ConnectionTest of={s} path="/console/payment-settings/test" label="Test connection" disabled={s.mode === 'off'}>
            <Button onClick={() => open('change-payment')}>Change online payment</Button>
          </ConnectionTest>
        </Panel>
      )}
      <Panel title="Set up in Midtrans" subtitle="Do this once for test and once for live. Midtrans has a switch for the two at the top of its menu.">
        <ol className="grid list-decimal gap-2 pl-5">
          <li>In Midtrans, open Settings, then Access Keys. Copy the server key, not the client key.</li>
          <li>Save it here with Change online payment, then use Test connection.</li>
          <li>
            In Midtrans, open Settings, then Payment, and put this address in Payment Notification URL:{' '}
            {site ? (
              <strong className="[overflow-wrap:anywhere]">{site}/api/payments/midtrans</strong>
            ) : (
              <Link className="ui3-link" to="/dashboard?dialog=dashboard-address">
                set the client dashboard address first
              </Link>
            )}
          </li>
          <li>For live payments, QRIS must be active on your Midtrans account.</li>
          <li>
            Clients can only buy what has a price. Check <Link className="ui3-link" to="/settings?s=pricing">Pricing</Link> and{' '}
            <Link className="ui3-link" to="/settings?s=quotas">Quotas</Link>.
          </li>
        </ol>
      </Panel>
      {s && dialog === 'change-payment' && (
        <PaymentDialog
          settings={s}
          onClose={close}
          onSaved={() => {
            close();
            settings.reload();
          }}
        />
      )}
    </div>
  );
}

// A blank key keeps the saved one. The server checks the keys and answers with its first problem.
function PaymentDialog({ settings, onSaved, onClose }: { settings: PaymentSettings; onSaved: () => void; onClose: () => void }) {
  const [mode, setMode] = useState<Mode>(settings.mode);
  const [keys, setKeys] = useState({ sandbox_key: '', production_key: '' });
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(undefined);
    try {
      await api('PUT', '/console/payment-settings', { mode, ...keys });
      onSaved();
    } catch (err) {
      setError(errorText(err));
      setBusy(false);
    }
  }

  const keyField = (name: keyof typeof keys, label: string, saved: boolean) => (
    <FormField id={`pay-${name}`} label={label} help={saved ? 'One is saved. Leave empty to keep it.' : 'From Midtrans: Settings, Access Keys, Server Key.'}>
      <TextInput id={`pay-${name}`} type="password" autoComplete="new-password" value={keys[name]} onChange={(e) => setKeys((k) => ({ ...k, [name]: e.target.value }))} />
    </FormField>
  );

  return (
    <Dialog
      open
      title="Change online payment"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="payment-form" busy={busy}>
            Save
          </Button>
        </>
      }
    >
      <form id="payment-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="pay-mode" label="Online payment" help="Orders already waiting can still be paid after a change.">
          <SelectInput id="pay-mode" value={mode} onChange={(e) => setMode(e.target.value as Mode)}>
            {(Object.keys(MODES) as Mode[]).map((m) => (
              <option key={m} value={m}>
                {MODES[m].choice}
              </option>
            ))}
          </SelectInput>
        </FormField>
        {keyField('sandbox_key', 'Test server key', settings.sandbox_key_saved)}
        {keyField('production_key', 'Live server key', settings.production_key_saved)}
        {error && (
          <p role="alert" className="ui3-error-box">
            {error}
          </p>
        )}
      </form>
    </Dialog>
  );
}
