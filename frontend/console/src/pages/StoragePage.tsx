import { useState } from 'react';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader, DetailList } from '../kit';
import { api, errorText } from '../api';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { dash } from '../format';
import type { StorageSettings } from '../types';
import StorageDialog from './StorageDialog';

type TestResult = { ok: boolean; message: string };

// Where promo pictures are kept: the DigitalOcean Space. The secret key is never shown, only whether one is saved.
// The change dialog has its own address: ?dialog=change-storage.
export default function StoragePage() {
  const storage = useLoad<StorageSettings>('/console/storage');
  const s = storage.data;
  const { dialog, open, close } = useDialogUrl();
  const [testing, setTesting] = useState(false);
  const [test, setTest] = useState<TestResult>();

  // The server tries the bucket with the saved settings. A failed call (for example nothing saved yet) shows as a failure line.
  async function runTest() {
    setTesting(true);
    setTest(undefined);
    try {
      setTest(await api<TestResult>('POST', '/console/storage/test'));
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
    storage.reload();
  }

  return (
    <div className="ui3-page narrow-page">
      <PageHeader title="Storage" subtitle="Where promo pictures are kept (DigitalOcean Space)" />
      {!s && (
        <Panel>
          <LoadMessage state={storage} failText="Could not load the storage settings." />
        </Panel>
      )}
      {s && !s.configured && <p className="warn-box">Pictures cannot be uploaded until storage is set up. Use Change storage, then Test connection.</p>}
      {s && (
        <Panel title="Space">
          <DetailList
            look="rows"
            items={[
              { label: 'Endpoint', value: dash(s.endpoint) },
              { label: 'Region', value: dash(s.region) },
              { label: 'Bucket', value: dash(s.bucket) },
              { label: 'Access key', value: dash(s.access_key) },
              { label: 'Secret key', value: s.secret_saved ? 'Saved' : 'Not saved' },
            ]}
          />
          <div className="mt-4 flex flex-wrap gap-2">
            <Button variant="secondary" busy={testing} disabled={!s.configured} onClick={runTest}>
              Test connection
            </Button>
            <Button onClick={() => open('change-storage')}>Change storage</Button>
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
      {s && dialog === 'change-storage' && <StorageDialog settings={s} onSaved={saved} onClose={close} />}
    </div>
  );
}
