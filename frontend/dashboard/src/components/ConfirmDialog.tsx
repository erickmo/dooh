import { Button, Icon, Overlay } from '../kit'
import { t } from '../i18n'

// Reusable confirm (UI3 confirm look). Use for destructive actions. error shows a failed call inside the dialog (for example a 409).
export default function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = t('Confirm'),
  danger = false,
  busy = false,
  error,
  onConfirm,
  onCancel,
}: {
  open: boolean
  title: string
  message: string
  confirmLabel?: string
  danger?: boolean
  busy?: boolean
  error?: string
  onConfirm: () => void
  onCancel: () => void
}) {
  const tone = danger ? 'danger' : 'primary'
  return (
    <Overlay open={open} onClose={onCancel} labelId="confirm-title">
      <div className={`ui3-confirm ui3-confirm--${tone}`}>
        <span className="ui3-confirm__icon">
          <Icon name={danger ? 'alert' : 'info'} size={20} />
        </span>
        <div className="ui3-confirm__text">
          <h2 id="confirm-title">{title}</h2>
          <p>{message}</p>
          {error && (
            <p className="ui3-error-box mt-3" role="alert">
              {error}
            </p>
          )}
        </div>
      </div>
      <div className="ui3-overlay__foot">
        <Button data-cancel variant="secondary" onClick={onCancel} disabled={busy}>
          {t('Cancel')}
        </Button>
        <Button variant={danger ? 'danger' : 'primary'} onClick={onConfirm} busy={busy}>
          {confirmLabel}
        </Button>
      </div>
    </Overlay>
  )
}
