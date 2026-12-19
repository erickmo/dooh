import { useState, type FormEvent } from 'react'
import { Layers } from 'lucide-react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { Section } from '../types'
import '../styles/cd-content.css'
import { t } from '../i18n'

// New or renamed section of a screen group. Its promos stay in the group when it is renamed.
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
    <Dialog
      open
      title={section ? t('Rename section') : t('New section')}
      description={section ? t('Sections group promo slides. A screen shows every section, or just one.') : t('After you save, drag promo slides onto this section.')}
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" data-cancel onClick={onClose}>{t('Cancel')}</button>
          <button type="submit" form="section-form" className="btn-primary" disabled={busy}>{t('Save')}</button>
        </>
      }
    >
      <form id="section-form" className="cd-form" onSubmit={onSubmit} noValidate>
        <fieldset className="cd-section">
          <legend className="cd-legend">
            <span className="cd-legend-icon" aria-hidden="true"><Layers size={16} /></span>
            {t('Section')}
          </legend>
          <Field label={t('Name')} required full hint={t('For example Product promo or Membership invitation. 1 to 100 characters.')}>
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
        </fieldset>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
    </Dialog>
  )
}
