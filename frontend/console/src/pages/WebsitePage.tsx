import { useState } from 'react';
import { api, errorText } from '../api';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import Switch from '../components/Switch';
import { useLoad } from '../data/useLoad';
import { PageHeader } from '../kit';

// The public website: whether it shows the window that offers the free screens. A click on the switch saves at once.
export default function WebsitePage() {
  const popup = useLoad<{ on: boolean }>('/console/site-popup');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const [saved, setSaved] = useState(false);

  async function save(on: boolean) {
    setBusy(true);
    setError(undefined);
    setSaved(false);
    try {
      await api('PUT', '/console/site-popup', { on });
      setSaved(true);
      popup.reload();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="ui3-page">
      <PageHeader title="Website" subtitle="What the public website shows to visitors" />
      <Panel title="Free screen popup" subtitle="A window that offers the free screens to a visitor who signs up. It opens 6 seconds after the page, once a week at most for each visitor.">
        {!popup.data && <LoadMessage state={popup} failText="Could not load the popup setting." />}
        {popup.data && (
          <div className="grid gap-3">
            <Switch label={popup.data.on ? 'On: visitors see the popup' : 'Off: nobody sees the popup'} checked={popup.data.on} disabled={busy} onChange={save} />
            <p className="ui3-muted">The number of free screens in it comes from Quotas. It never shows while sign-up is closed. Sign-ups from it have the source “popup” in the reports.</p>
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
          </div>
        )}
      </Panel>
    </div>
  );
}
