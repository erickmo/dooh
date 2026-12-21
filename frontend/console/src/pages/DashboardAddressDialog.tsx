import { useState, type FormEvent } from 'react';
import { api, errorText } from '../api';
import { Button, Dialog, FormField, TextInput } from '../kit';
import type { DashboardAddress } from '../types';

// Client dashboard address: the web address clients sign in at. Empty clears it.
// The server checks the address and sends its first problem, which shows on the field.
export default function DashboardAddressDialog({ current, onSaved, onClose }: { current: string; onSaved: () => void; onClose: () => void }) {
  const [address, setAddress] = useState(current);
  const [formError, setFormError] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setFormError(undefined);
    try {
      await api<DashboardAddress>('PUT', '/console/dashboard-address', { address: address.trim() });
      onSaved();
    } catch (err) {
      setFormError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title="Client dashboard address"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="dashboard-address-form" busy={busy}>
            Save
          </Button>
        </>
      }
    >
      <p className="ui3-muted">The web address clients sign in at. Give it to each client with its sign-in details.</p>
      <form id="dashboard-address-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="dashboard-address" label="Address" help="For example https://tampilno-dashboard.example.com. Leave empty to clear it." error={formError}>
          <TextInput
            id="dashboard-address"
            type="url"
            autoComplete="off"
            value={address}
            onChange={(e) => {
              setAddress(e.target.value);
              setFormError(undefined);
            }}
          />
        </FormField>
      </form>
    </Dialog>
  );
}
