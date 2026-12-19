import Breadcrumbs from '../components/Breadcrumbs'
import { PageHeader } from '../components/ui'
import { useDialogUrl } from '../data/dialogUrl'
import { t } from '../i18n'

// Change this client's own password. The dialog opens over this page (?dialog=change-password), and from the account menu too.
export default function Password() {
  const { open } = useDialogUrl()

  return (
    <>
      <Breadcrumbs items={[{ label: t('Password') }]} />
      <PageHeader
        title={t('Change password')}
        subtitle={t('Type your current password first, then the new one.')}
        actions={
          <button type="button" className="btn-primary" onClick={() => open('change-password')}>
            {t('Change password')}
          </button>
        }
      />
    </>
  )
}
