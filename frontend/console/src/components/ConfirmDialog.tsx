import Dialog from './Dialog'

// Reusable confirm. Use for destructive actions. error shows a failed call inside the dialog (for example a 409).
export default function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = 'Confirm',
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
  return (
    <Dialog
      open={open}
      title={title}
      size="sm"
      onDismiss={onCancel}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onCancel}>Cancel</button>
          <button type="button" className={danger ? 'btn-danger' : 'btn-primary'} onClick={onConfirm} disabled={busy}>{confirmLabel}</button>
        </>
      }
    >
      <p className="muted">{message}</p>
      {error && <p className="error" role="alert">{error}</p>}
    </Dialog>
  )
}
