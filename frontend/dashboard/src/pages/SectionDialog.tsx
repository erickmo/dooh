import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { Section } from '../types'

// New or renamed section of a station group. Its promos stay in the group when it is renamed.
export default function SectionDialog({
  groupId,
  section,
  onSaved,
  onClose,
}: {
  groupId: number
  section?: Section
  onSaved: () => void
  onClose: () => void
}) {
  const [name, setName] = useState(section?.name ?? '')
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setFormError(undefined)
    const body = { name: name.trim() }
    try {
      if (section) {
        await api('PUT', `/admin/sections/${section.id}`, body)
      } else {
        await api('POST', `/admin/groups/${groupId}/sections`, body)
      }
      onSaved()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title={section ? 'Rename section' : 'New section'} onDismiss={onClose}>
      <p className="muted">
        A section groups promo slides. A screen shows every section of its group, or one section. Two grids shows the two sections the group picks.
      </p>
      <form id="section-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Name" required hint="For example Product promo or Membership invitation. 1 to 100 characters.">
            <input
              className="ctl"
              value={name}
              autoFocus
              onChange={(e) => {
                setName(e.target.value)
                setFormError(undefined) // typing clears the old error
              }}
            />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="section-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
