import { useEffect, useRef, type ReactNode } from 'react'
import { X } from 'lucide-react'

export type DialogSize = 'sm' | 'md' | 'lg' | 'wizard'

export type DialogProps = {
  open: boolean
  title: ReactNode
  /** One line under the title. */
  description?: ReactNode
  onDismiss: () => void
  /** sm: 380px. md: 520px (the default). lg: 720px. wizard: fixed 840 x 560, two panes (use WizardDialog). */
  size?: DialogSize
  /** Buttons at the bottom: the primary action last. */
  footer?: ReactNode
  /** Accessible name of the close button. Default "Close dialog". */
  closeLabel?: string
  children: ReactNode
}

export default function Dialog({ open, title, description, onDismiss, size = 'md', footer, closeLabel = 'Close dialog', children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    if (open && !el.open) el.showModal()
    if (!open && el.open) el.close()
  }, [open])

  return (
    <dialog
      ref={ref}
      className={size === 'md' ? 'dialog' : `dialog dialog-${size}`}
      onClose={onDismiss}
      onClick={(e) => {
        if (e.target === ref.current) onDismiss()
      }}
    >
      <div className="dialog-inner">
        <header className="card-head">
          <div className="card-titles">
            <h2>{title}</h2>
            {description && <p className="muted small">{description}</p>}
          </div>
          <button type="button" className="icon-btn small" onClick={onDismiss} aria-label={closeLabel}>
            <X size={16} />
          </button>
        </header>
        {children}
        {footer && <footer className="dialog-foot">{footer}</footer>}
      </div>
    </dialog>
  )
}
