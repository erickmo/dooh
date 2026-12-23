import { ConnectionTest } from '../components/ConnectionTest';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader, DetailList } from '../kit';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { dash } from '../format';
import type { MailSettings } from '../types';
import MailSettingsDialog from './MailSettingsDialog';

// The mail server that sends sign-up confirm emails. The password is never shown, only whether one is saved.
// Sign-up stays closed until this is set and the client dashboard address is saved on the Dashboard page.
// The change dialog has its own address: ?dialog=change-mail.
export default function MailSettingsPage() {
  const settings = useLoad<MailSettings>('/console/mail');
  const s = settings.data;
  const { dialog, open, close } = useDialogUrl();

  // After a save the settings are loaded again.
  function saved() {
    close();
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
          <ConnectionTest of={s} path="/console/mail/test" label="Send test email" disabled={!s.configured}>
            <Button onClick={() => open('change-mail')}>Change mail server</Button>
          </ConnectionTest>
        </Panel>
      )}
      {s && dialog === 'change-mail' && <MailSettingsDialog settings={s} onSaved={saved} onClose={close} />}
    </div>
  );
}
