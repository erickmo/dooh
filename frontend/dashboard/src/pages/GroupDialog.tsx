import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import type { Group } from '../types'

// New or edit station group, in a form dialog. Name only: timing and template stay on each screen.
export default function GroupDialog({ group, onSaved, onClose }: { group?: Group; onSaved: (g: Group) => void; onClose: () => void }) {
  const [name, setName] = useState(group?.name ?? '')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  // Typing clears the old error, so the message does not stay after the fix.
  function onChange(value: string) {
    setName(value)
    setErrors({})
    setFormError(undefined)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    const body = { name: name.trim() }
    try {
      const saved = group
        ? await api<Group>('PUT', `/admin/groups/${group.id}`, body)
        : await api<Group>('POST', '/admin/groups', body)
      onSaved(saved)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title={group ? 'Edit station group' : 'New station group'} onDismiss={onClose}>
      <p className="muted">Timing and template are set on each screen, not on the group.</p>
      <form id="group-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Name" required error={errors.name}>
            <input className="ctl" value={name} onChange={(e) => onChange(e.target.value)} />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="group-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
