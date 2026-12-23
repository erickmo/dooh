import { ConnectionTest } from '../components/ConnectionTest';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader, DetailList } from '../kit';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { dash } from '../format';
import type { StorageSettings } from '../types';
import StorageDialog from './StorageDialog';

// Where promo pictures are kept: the DigitalOcean Space. The secret key is never shown, only whether one is saved.
// The change dialog has its own address: ?dialog=change-storage.
export default function StoragePage() {
  const storage = useLoad<StorageSettings>('/console/storage');
  const s = storage.data;
  const { dialog, open, close } = useDialogUrl();

  // After a save the settings are loaded again.
  function saved() {
    close();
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
          <ConnectionTest of={s} path="/console/storage/test" label="Test connection" disabled={!s.configured}>
            <Button onClick={() => open('change-storage')}>Change storage</Button>
          </ConnectionTest>
        </Panel>
      )}
      {s && dialog === 'change-storage' && <StorageDialog settings={s} onSaved={saved} onClose={close} />}
    </div>
  );
}
