import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { DashboardAddress } from '../types'

// Client dashboard address: the web address clients sign in at. Empty clears it.
// The server checks the address and sends its first problem, which shows at the top of the form.
export default function DashboardAddressDialog({ current, onSaved, onClose }: { current: string; onSaved: () => void; onClose: () => void }) {
  const [address, setAddress] = useState(current)
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setFormError(undefined)
    try {
      await api<DashboardAddress>('PUT', '/console/dashboard-address', { address: address.trim() })
      onSaved()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title="Client dashboard address" onDismiss={onClose}>
      <p className="muted">The web address clients sign in at. Give it to each client with its sign-in details.</p>
      <form id="dashboard-address-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Address" full hint="For example https://dooh-dashboard.example.com. Leave empty to clear it.">
            <input
              className="ctl"
              type="url"
              autoComplete="off"
              value={address}
              onChange={(e) => {
                setAddress(e.target.value)
                setFormError(undefined)
              }}
            />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="dashboard-address-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
