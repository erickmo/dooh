import { useState } from 'react';
import Breadcrumbs from '../components/Breadcrumbs';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader } from '../kit';
import { api, errorText } from '../api';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { dash } from '../format';
import type { MailSettings } from '../types';
import MailSettingsDialog from './MailSettingsDialog';

type TestResult = { ok: boolean; message: string };

// The mail server that sends sign-up confirm emails. The password is never shown, only whether one is saved.
// Sign-up stays closed until this is set and the client dashboard address is saved on the Dashboard page.
// The change dialog has its own address: ?dialog=change-mail.
export default function MailSettingsPage() {
  const settings = useLoad<MailSettings>('/console/mail');
  const s = settings.data;
  const { dialog, open, close } = useDialogUrl();
  const [testing, setTesting] = useState(false);
  const [test, setTest] = useState<TestResult>();

  // The server sends one test email to the developer who is signed in. A failed call shows as a failure line.
  async function runTest() {
    setTesting(true);
    setTest(undefined);
    try {
      setTest(await api<TestResult>('POST', '/console/mail/test'));
    } catch (err) {
      setTest({ ok: false, message: errorText(err) });
    } finally {
      setTesting(false);
    }
  }

  // After a save the settings are loaded again, and an old test result is dropped.
  function saved() {
    close();
    setTest(undefined);
    settings.reload();
  }

  return (
    <div className="ui3-page narrow-page">
      <Breadcrumbs items={[{ label: 'Sign-up' }]} />
      <PageHeader title="Sign-up" subtitle="The mail server that sends sign-up confirm links" />
      {!s && (
        <Panel>
          <LoadMessage state={settings} failText="Could not load the mail settings." />
        </Panel>
      )}
      {s && !s.configured && <p className="warn-box">Sign-up stays closed until the mail server is set up. Use Change mail server, then Send test email.</p>}
      {s && (
        <Panel title="Mail server">
          <dl className="kv">
            <dt>Server</dt>
            <dd>{dash(s.host)}</dd>
            <dt>Port</dt>
            <dd>{s.configured ? s.port : dash('')}</dd>
            <dt>User name</dt>
            <dd>{dash(s.username)}</dd>
            <dt>Sender address</dt>
            <dd>{dash(s.from)}</dd>
            <dt>Password</dt>
            <dd>{s.password_saved ? 'Saved' : 'Not saved'}</dd>
          </dl>
          <div className="mt-4 flex flex-wrap gap-2">
            <Button variant="secondary" busy={testing} disabled={!s.configured} onClick={runTest}>
              Send test email
            </Button>
            <Button onClick={() => open('change-mail')}>Change mail server</Button>
          </div>
        </Panel>
      )}
      {test &&
        (test.ok ? (
          <p role="status" className="test-ok">
            {test.message}
          </p>
        ) : (
          <p role="alert" className="ui3-error-box">
            {test.message}
          </p>
        ))}
      {s && dialog === 'change-mail' && <MailSettingsDialog settings={s} onSaved={saved} onClose={close} />}
    </div>
  );
}
