import { Button, PageHeader } from '../kit'
import { useDialogUrl } from '../data/dialogUrl'
import { t } from '../i18n'

// Change this client's own password. The dialog opens over this page (?dialog=change-password), and from the account menu too.
export default function Password() {
  const { open } = useDialogUrl()

  return (
    <div className="ui3-page">
      <PageHeader title={t('Change password')} subtitle={t('Type your current password first, then the new one.')} actions={<Button onClick={() => open('change-password')}>{t('Change password')}</Button>} />
    </div>
  )
}
