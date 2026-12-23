import { useState } from 'react';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader, DetailList } from '../kit';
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
      <PageHeader title="Email connection" subtitle="The mail server that sends sign-up confirm links" />
      {!s && (
        <Panel>
          <LoadMessage state={settings} failText="Could not load the mail settings." />
        </Panel>
      )}
      {s && !s.configured && <p className="warn-box">Sign-up stays closed until the mail server is set up. Use Change mail server, then Send test email.</p>}
      {s && (
        <Panel title="Mail server">
          <DetailList
            look="rows"
            items={[
              { label: 'Server', value: dash(s.host) },
              { label: 'Port', value: s.configured ? String(s.port) : dash('') },
              { label: 'User name', value: dash(s.username) },
              { label: 'Sender address', value: dash(s.from) },
              { label: 'Password', value: s.password_saved ? 'Saved' : 'Not saved' },
            ]}
          />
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
