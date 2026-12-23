import { useState, type FormEvent } from 'react';
import { api, errorText } from '../api';
import { Button, Dialog, FormField, TextInput } from '../kit';
import type { MailSettings } from '../types';

type Draft = { host: string; port: string; username: string; from: string; password: string };
type Problems = Partial<Record<keyof Draft, string>>;

// Client-side checks that copy the server rules. The server checks again and sends its first problem, which shows at the top of the form.
function problems(d: Draft): Problems {
  const next: Problems = {};
  if (!/^[A-Za-z0-9.-]{1,255}$/.test(d.host)) next.host = 'Use the host name only, for example smtp.example.com.';
  const port = Number(d.port);
  if (!Number.isInteger(port) || port < 1 || port > 65535) next.port = 'Use a number from 1 to 65535. Usually 587 or 465.';
  if (d.username.length > 255) next.username = 'Use 255 characters or fewer.';
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(d.from) || d.from.length > 255) next.from = 'Enter a valid address, for example noreply@example.com.';
  if (d.password.length > 256 || /[\r\n]/.test(d.password)) next.password = 'Use 256 characters or fewer, on one line.';
  return next;
}

// Change mail server: a popup form. An empty password keeps the saved one.
export default function MailSettingsDialog({ settings, onSaved, onClose }: { settings: MailSettings; onSaved: () => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Draft>({
    host: settings.host,
    port: settings.configured ? String(settings.port) : '587',
    username: settings.username,
    from: settings.from,
    password: '',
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
      host: draft.host.trim(),
      port: draft.port.trim(),
      username: draft.username.trim(),
      from: draft.from.trim(),
      password: draft.password,
    };
    const next = problems(body);
    if (Object.keys(next).length) {
      setErrors(next);
      return;
    }
    setBusy(true);
    setFormError(undefined);
    try {
      await api<MailSettings>('PUT', '/console/mail', { ...body, port: Number(body.port) });
      onSaved();
    } catch (err) {
      setFormError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title="Change mail server"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="mail-form" busy={busy}>
            Save
          </Button>
        </>
      }
    >
      <p className="ui3-muted">The mail server that sends sign-up confirm links. The password is never shown again.</p>
      <form id="mail-form" onSubmit={onSubmit} noValidate className="grid gap-4 sm:grid-cols-2">
        <FormField id="mail-host" label="Server" required span={2} error={errors.host} help="The host name of the mail server, for example smtp.example.com.">
          <TextInput id="mail-host" autoComplete="off" value={draft.host} onChange={(e) => set('host', e.target.value)} />
        </FormField>
        <FormField id="mail-port" label="Port" required error={errors.port} help="Usually 587 or 465.">
          <TextInput id="mail-port" inputMode="numeric" autoComplete="off" value={draft.port} onChange={(e) => set('port', e.target.value)} />
        </FormField>
        <FormField id="mail-username" label="User name" error={errors.username} help="Leave empty if the server needs no sign-in.">
          <TextInput id="mail-username" autoComplete="off" value={draft.username} onChange={(e) => set('username', e.target.value)} />
        </FormField>
        <FormField id="mail-from" label="Sender address" required span={2} error={errors.from} help="The address confirm emails come from.">
          <TextInput id="mail-from" type="email" autoComplete="off" value={draft.from} onChange={(e) => set('from', e.target.value)} />
        </FormField>
        <FormField id="mail-password" label="Password" span={2} error={errors.password} help="Leave empty if the server needs no sign-in, or to keep the saved password.">
          <TextInput
            id="mail-password"
            type="password"
            autoComplete="new-password"
            placeholder={settings.password_saved ? 'Leave empty to keep the saved password' : undefined}
            value={draft.password}
            onChange={(e) => set('password', e.target.value)}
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
