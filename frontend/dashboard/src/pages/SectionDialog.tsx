import { useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { Button, Dialog, FormField, TextInput } from '../kit'
import type { Section } from '../types'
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
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="section-form" busy={busy}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{section ? t('Sections group promo slides. A screen shows every section, or just one.') : t('After you save, drag promo slides onto this section.')}</p>
      <form id="section-form" className="grid gap-4" onSubmit={onSubmit} noValidate>
        <FormField id="section-name" label={t('Name')} required help={t('For example Product promo or Membership invitation. 1 to 100 characters.')} error={formError}>
          <TextInput
            id="section-name"
            value={name}
            autoFocus
            invalid={!!formError}
            onChange={(e) => {
              setName(e.target.value)
              setFormError(undefined) // typing clears the old error
            }}
          />
        </FormField>
      </form>
    </Dialog>
  )
}
