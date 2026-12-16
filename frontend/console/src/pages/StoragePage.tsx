import { useState } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { StorageSettings } from '../types'
import StorageDialog from './StorageDialog'

type TestResult = { ok: boolean; message: string }

// Where promo pictures are kept: the DigitalOcean Space. The secret key is never shown, only whether one is saved.
// The change dialog has its own address: ?dialog=change-storage.
export default function StoragePage() {
  const storage = useLoad<StorageSettings>('/console/storage')
  const s = storage.data
  const { dialog, open, close } = useDialogUrl()
  const [testing, setTesting] = useState(false)
  const [test, setTest] = useState<TestResult>()

  // The server tries the bucket with the saved settings. A failed call (for example nothing saved yet) shows as a failure line.
  async function runTest() {
    setTesting(true)
    setTest(undefined)
    try {
      setTest(await api<TestResult>('POST', '/console/storage/test'))
    } catch (err) {
      setTest({ ok: false, message: errorText(err) })
    } finally {
      setTesting(false)
    }
  }

  // After a save the settings are loaded again, and an old test result is dropped.
  function saved() {
    close()
    setTest(undefined)
    storage.reload()
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Storage' }]} />
      <PageHeader title="Storage" subtitle="Where promo pictures are kept (DigitalOcean Space)" />
      <div className="row">
        {!s && <LoadMessage state={storage} failText="Could not load the storage settings." />}
        {s && !s.configured && (
          <p className="alert alert-warning">
            Pictures cannot be uploaded until storage is set up. Use Change storage, then Test connection.
          </p>
        )}
        {s && (
          <Card
            title="Space"
            footer={
              <>
                <button type="button" className="btn-outline" onClick={runTest} disabled={testing || !s.configured}>
                  Test connection
                </button>
                <button type="button" className="btn-primary" onClick={() => open('change-storage')}>
                  Change storage
                </button>
              </>
            }
          >
            <dl className="detail-grid">
              <dt>Endpoint</dt>
              <dd>{dash(s.endpoint)}</dd>
              <dt>Region</dt>
              <dd>{dash(s.region)}</dd>
              <dt>Bucket</dt>
              <dd>{dash(s.bucket)}</dd>
              <dt>Access key</dt>
              <dd>{dash(s.access_key)}</dd>
              <dt>Secret key</dt>
              <dd>{s.secret_saved ? 'Saved' : 'Not saved'}</dd>
            </dl>
          </Card>
        )}
        {test && (
          <p className={test.ok ? 'test-ok' : 'error'} role={test.ok ? 'status' : 'alert'}>
            {test.message}
          </p>
        )}
      </div>
      {s && dialog === 'change-storage' && <StorageDialog settings={s} onSaved={saved} onClose={close} />}
    </>
  )
}
