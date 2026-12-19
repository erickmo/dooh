import { useState } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { MailSettings } from '../types'
import FreeScreensCard from './FreeScreensCard'
import StorageCard from './StorageCard'
import MailSettingsDialog from './MailSettingsDialog'

type TestResult = { ok: boolean; message: string }

// The mail server that sends sign-up confirm emails. The password is never shown, only whether one is saved.
// Sign-up stays closed until this is set and the client dashboard address is saved on the Dashboard page.
// The change dialog has its own address: ?dialog=change-mail.
export default function MailSettingsPage() {
  const settings = useLoad<MailSettings>('/console/mail')
  const s = settings.data
  const { dialog, open, close } = useDialogUrl()
  const [testing, setTesting] = useState(false)
  const [test, setTest] = useState<TestResult>()

  // The server sends one test email to the developer who is signed in. A failed call shows as a failure line.
  async function runTest() {
    setTesting(true)
    setTest(undefined)
    try {
      setTest(await api<TestResult>('POST', '/console/mail/test'))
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
    settings.reload()
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Sign-up' }]} />
      <PageHeader title="Sign-up" subtitle="The mail server for confirm links, and the free screens for new clients" />
      <div className="row">
        {!s && <LoadMessage state={settings} failText="Could not load the mail settings." />}
        {s && !s.configured && (
          <p className="alert alert-warning">
            Sign-up stays closed until the mail server is set up. Use Change mail server, then Send test email.
          </p>
        )}
        {s && (
          <Card
            title="Mail server"
            footer={
              <>
                <button type="button" className="btn-outline" onClick={runTest} disabled={testing || !s.configured}>
                  Send test email
                </button>
                <button type="button" className="btn-primary" onClick={() => open('change-mail')}>
                  Change mail server
                </button>
              </>
            }
          >
            <dl className="detail-grid">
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
          </Card>
        )}
        <FreeScreensCard />
        <StorageCard />
        {test && (
          <p className={test.ok ? 'test-ok' : 'error'} role={test.ok ? 'status' : 'alert'}>
            {test.message}
          </p>
        )}
      </div>
      {s && dialog === 'change-mail' && <MailSettingsDialog settings={s} onSaved={saved} onClose={close} />}
    </>
  )
}
