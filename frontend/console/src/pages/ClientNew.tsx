import { useState, type FormEvent } from 'react';
import { api, errorText } from '../api';
import { LoadMessage } from '../components/LoadMessage';
import { Button, Dialog, FormField, TextInput, DetailList } from '../kit';
import { useLoad } from '../data/useLoad';
import type { Client, DashboardAddress } from '../types';

type Draft = { name: string; email: string; password: string };

// New client: a popup form. After it is created, the popup shows the sign-in details to give the client.
export default function NewClientDialog({ onCreated, onClose }: { onCreated: (c: Client) => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Draft>({ name: '', email: '', password: '' });
  const [errors, setErrors] = useState<Partial<Record<keyof Draft, string>>>({});
  const [formError, setFormError] = useState<string>();
  const [busy, setBusy] = useState(false);
  // Set once the client exists. The password is shown here once, because the client page does not show it.
  const [done, setDone] = useState<{ client: Client; password: string }>();
  // The client dashboard address, shown once the client exists so the developer can give it out.
  const address = useLoad<DashboardAddress>('/console/dashboard-address');
  const savedAddress = address.data?.address ?? '';

  function set(key: keyof Draft, value: string) {
    setDraft((d) => ({ ...d, [key]: value }));
    setErrors((e) => ({ ...e, [key]: undefined }));
    setFormError(undefined);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const next: Partial<Record<keyof Draft, string>> = {};
    if (!draft.name.trim()) next.name = 'Give the client a name.';
    if (!draft.email.trim()) next.email = 'Enter the sign-in email.';
    if (draft.password.length < 8) next.password = 'Use at least 8 characters.';
    if (Object.keys(next).length) {
      setErrors(next);
      return;
    }
    setBusy(true);
    setFormError(undefined);
    try {
      const c = await api<Client>('POST', '/console/clients', { name: draft.name.trim(), email: draft.email.trim(), password: draft.password });
      setDone({ client: c, password: draft.password });
      setBusy(false);
    } catch (err) {
      setFormError(errorText(err));
      setBusy(false);
    }
  }

  if (done) {
    return (
      <Dialog
        key="done"
        open
        title="Client created"
        onClose={() => onCreated(done.client)}
        footer={<Button onClick={() => onCreated(done.client)}>Open client</Button>}
      >
        <p>Send these sign-in details to {done.client.name}.</p>
        <DetailList
          look="rows"
          items={[
            { label: 'Sign-in email', value: done.client.email },
            { label: 'Starting password', value: done.password },
          ]}
        />
        {address.error && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data !== undefined &&
          (savedAddress ? (
            <p className="mt-4">
              Also give them the client dashboard web address:{' '}
              <a className="ui3-link" href={savedAddress} target="_blank" rel="noopener noreferrer">
                {savedAddress}
              </a>
            </p>
          ) : (
            <p className="ui3-muted mt-4">
              The client dashboard web address is not set yet.{' '}
              <a className="ui3-link" href="/dashboard?dialog=dashboard-address" target="_blank" rel="noopener noreferrer">
                Set it on the Dashboard page
              </a>{' '}
              (opens in a new tab). This popup stays open. After you save it there,{' '}
              <Button variant="secondary" size="small" onClick={() => address.reload()}>
                Check again
              </Button>
            </p>
          ))}
        <p className="ui3-muted mt-4">You will not see this password again. If it is lost, use Change sign-in on the client page.</p>
      </Dialog>
    );
  }

  return (
    <Dialog
      key="form"
      open
      title="New client"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="new-client-form" busy={busy}>
            Create client
          </Button>
        </>
      }
    >
      <p className="ui3-muted">Name, sign-in email and a starting password. The client uses them to sign in to its own dashboard.</p>
      <form id="new-client-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="new-client-name" label="Name" required error={errors.name}>
          <TextInput id="new-client-name" value={draft.name} onChange={(e) => set('name', e.target.value)} />
        </FormField>
        <FormField id="new-client-email" label="Sign-in email" required error={errors.email} help="The client signs in with this email.">
          <TextInput id="new-client-email" type="email" autoComplete="off" value={draft.email} onChange={(e) => set('email', e.target.value)} />
        </FormField>
        <FormField id="new-client-password" label="Starting password" required error={errors.password ?? formError} help="At least 8 characters. Give it to the client.">
          <TextInput id="new-client-password" type="text" autoComplete="off" value={draft.password} onChange={(e) => set('password', e.target.value)} />
        </FormField>
      </form>
    </Dialog>
  );
}
