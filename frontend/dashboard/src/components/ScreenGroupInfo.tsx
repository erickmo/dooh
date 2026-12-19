import { useState } from 'react'
import { ArrowDown, Info, Layers, Monitor } from 'lucide-react'
import Dialog from './Dialog'
import '../styles/screen-group-info.css'
import { t } from '../i18n'

// The (i) on a screen group's page: a picture of how the group and its screens connect.
export default function ScreenGroupInfo() {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button
        type="button"
        className="sgi-button"
        aria-label={t('How a screen group and its screens connect')}
        title={t('How a screen group and its screens connect')}
        onClick={() => setOpen(true)}
      >
        <Info size={18} aria-hidden="true" />
      </button>
      <Dialog
        open={open}
        size="lg"
        title={t('How a screen group and its screens connect')}
        onDismiss={() => setOpen(false)}
        footer={
          <button type="button" className="btn-primary" onClick={() => setOpen(false)}>
            {t('Got it')}
          </button>
        }
      >
        <div className="sgi">
          <div className="sgi-group">
            <span className="sgi-icon" aria-hidden="true">
              <Layers size={22} />
            </span>
            <strong>{t('Screen group')}</strong>
            <span className="sgi-sub">{t('Holds the promo slides, logo and news, and the look and timing.')}</span>
          </div>
          <div className="sgi-link">
            <ArrowDown size={18} aria-hidden="true" />
            <span>{t('Feeds every screen in the group')}</span>
          </div>
          <div className="sgi-screens">
            <Screen name={t('Screen 1')} />
            <Screen name={t('Screen 2')} />
            <Screen name={t('Screen 3')} own />
          </div>
          <p className="sgi-example">{t('Example: one screen group with three screens.')}</p>
          <ol className="sgi-points">
            <li>
              <strong>{t('Many screens, one group.')}</strong> {t('Each screen belongs to one screen group only.')}
            </li>
            <li>
              <strong>{t('Add slides once.')}</strong> {t('Promo slides, the logo and the news are added on the group. Every screen in the group shows them.')}
            </li>
            <li>
              <strong>{t('Look and timing.')}</strong> {t(`A screen that uses group settings takes the group's look and timing. Turn "Use group settings" on or off for each screen.`)}
            </li>
          </ol>
        </div>
      </Dialog>
    </>
  )
}

function Screen({ name, own }: { name: string; own?: boolean }) {
  return (
    <div className="sgi-screen">
      <Monitor size={20} aria-hidden="true" />
      <strong>{name}</strong>
      <span className={own ? 'sgi-tag is-own' : 'sgi-tag'}>{own ? t('Own settings') : t('Uses group settings')}</span>
    </div>
  )
}
