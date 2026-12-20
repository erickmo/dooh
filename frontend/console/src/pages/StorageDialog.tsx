import { useState, type FormEvent } from 'react';
import { api, errorText } from '../api';
import { Button, Dialog, FormField, TextInput } from '../kit';
import type { StorageSettings } from '../types';

type Draft = { endpoint: string; region: string; bucket: string; access_key: string; secret_key: string };
type Problems = Partial<Record<keyof Draft, string>>;

// Client-side checks that copy the server rules. The server checks again and sends its first problem, which shows at the top of the form.
function problems(d: Draft, secretSaved: boolean): Problems {
  const next: Problems = {};
  if (!/^https:\/\/[^/\s]+$/.test(d.endpoint)) next.endpoint = 'Use https:// and the host name only, with no path.';
  if (!/^[A-Za-z0-9-]{2,20}$/.test(d.region)) next.region = 'Use 2 to 20 letters, digits or hyphens.';
  if (!/^[a-z0-9-]{3,63}$/.test(d.bucket)) next.bucket = 'Use 3 to 63 lowercase letters, digits or hyphens.';
  if (!/^\S{1,128}$/.test(d.access_key)) next.access_key = 'Use 1 to 128 characters, with no spaces.';
  if (d.secret_key === '') {
    if (!secretSaved) next.secret_key = 'Enter the secret key.';
  } else if (!/^\S{1,256}$/.test(d.secret_key)) {
    next.secret_key = 'Use 1 to 256 characters, with no spaces.';
  }
  return next;
}

// Change storage: a popup form. An empty secret key keeps the saved one.
export default function StorageDialog({ settings, onSaved, onClose }: { settings: StorageSettings; onSaved: () => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Draft>({
    endpoint: settings.endpoint,
    region: settings.region,
    bucket: settings.bucket,
    access_key: settings.access_key,
    secret_key: '',
  });
  const [errors, setErrors] = useState<Problems>({});
  const [formError, setFormError] = useState<string>();
  const [busy, setBusy] = useState(false);

  function set(key: keyof Draft, value: string) {
    setDraft((d) => ({ ...d, [key]: value }));
    setErrors((e) => ({ ...e, [key]: undefined }));
    setFormError(undefined);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const body: Draft = {
      endpoint: draft.endpoint.trim(),
      region: draft.region.trim(),
      bucket: draft.bucket.trim(),
      access_key: draft.access_key.trim(),
      secret_key: draft.secret_key.trim(),
    };
    const next = problems(body, settings.secret_saved);
    if (Object.keys(next).length) {
      setErrors(next);
      return;
    }
    setBusy(true);
    setFormError(undefined);
    try {
      await api<StorageSettings>('PUT', '/console/storage', body);
      onSaved();
    } catch (err) {
      setFormError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title="Change storage"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="storage-form" busy={busy}>
            Save
          </Button>
        </>
      }
    >
      <p className="ui3-muted">Where promo pictures are kept. The secret key is never shown again.</p>
      <form id="storage-form" onSubmit={onSubmit} noValidate className="grid gap-4 sm:grid-cols-2">
        <FormField id="storage-endpoint" label="Endpoint" required span={2} error={errors.endpoint} help="For example https://sgp1.digitaloceanspaces.com">
          <TextInput id="storage-endpoint" type="url" autoComplete="off" value={draft.endpoint} onChange={(e) => set('endpoint', e.target.value)} />
        </FormField>
        <FormField id="storage-region" label="Region" required error={errors.region} help="The short code in the endpoint address, for example sgp1.">
          <TextInput id="storage-region" autoComplete="off" value={draft.region} onChange={(e) => set('region', e.target.value)} />
        </FormField>
        <FormField id="storage-bucket" label="Bucket" required error={errors.bucket} help="The name of your Space. A Space is also called a bucket.">
          <TextInput id="storage-bucket" autoComplete="off" value={draft.bucket} onChange={(e) => set('bucket', e.target.value)} />
        </FormField>
        <FormField id="storage-access-key" label="Access key" required span={2} error={errors.access_key} help="Create the key in your DigitalOcean account, under the Spaces access keys.">
          <TextInput id="storage-access-key" autoComplete="off" value={draft.access_key} onChange={(e) => set('access_key', e.target.value)} />
        </FormField>
        <FormField
          id="storage-secret-key"
          label="Secret key"
          required={!settings.secret_saved}
          span={2}
          error={errors.secret_key}
          help="DigitalOcean shows it once, when the key is created. Keep it safe."
        >
          <TextInput
            id="storage-secret-key"
            type="password"
            autoComplete="new-password"
            placeholder={settings.secret_saved ? 'Leave empty to keep the saved secret' : undefined}
            value={draft.secret_key}
            onChange={(e) => set('secret_key', e.target.value)}
          />
        </FormField>
        {formError && (
          <p role="alert" className="ui3-error-box sm:col-span-2">
            {formError}
          </p>
        )}
      </form>
    </Dialog>
  );
}
