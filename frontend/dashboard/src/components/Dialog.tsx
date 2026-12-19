import { useEffect, useRef, useState, type ReactNode } from 'react'
import { X } from 'lucide-react'
import { t } from '../i18n'

export type DialogSize = 'sm' | 'md' | 'lg' | 'xl'

export type DialogProps = {
  open: boolean
  title: ReactNode
  /** One line under the title. */
  description?: ReactNode
  onDismiss: () => void
  /** sm: 380px. md: 520px (the default). lg: 720px. xl: 1120px wide and a fixed height (800px at most), so the body scrolls and the size never changes. */
  size?: DialogSize
  /** Buttons at the bottom: the primary action last. */
  footer?: ReactNode
  /** Accessible name of the close button. Default "Close dialog". */
  closeLabel?: string
  children: ReactNode
}

export default function Dialog({ open, title, description, onDismiss, size = 'md', footer, closeLabel = t('Close dialog'), children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null)
  // True once the user has typed or changed a field. Closing then asks before the text is thrown away.
  const typed = useRef(false)
  const [asking, setAsking] = useState(false)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    if (open) typed.current = false
    if (open && !el.open) el.showModal()
    if (!open && el.open) el.close()
  }, [open])

  // Escape, the X button, a click outside and the Cancel buttons all end up here.
  function requestClose() {
    if (typed.current) setAsking(true)
    else onDismiss()
  }

  function discard() {
    typed.current = false
    setAsking(false)
    onDismiss()
  }

  return (
    <dialog
      ref={ref}
      className={size === 'md' ? 'dialog' : `dialog dialog-${size}`}
      onClose={() => {
        // Runs whenever the dialog closes, so a stale warning never shows on the next open.
        setAsking(false)
        onDismiss()
      }}
      onCancel={(e) => {
        e.preventDefault() // Escape: the app decides, so the browser does not close the dialog itself
        requestClose()
      }}
      onInput={() => {
        typed.current = true
      }}
      onChange={() => {
        typed.current = true
      }}
      onClickCapture={(e) => {
        // A Cancel button (data-cancel) while text is typed: ask first and stop the click here.
        if (typed.current && (e.target as HTMLElement).closest('[data-cancel]')) {
          e.preventDefault()
          e.stopPropagation()
          setAsking(true)
        }
      }}
      onClick={(e) => {
        if (e.target === ref.current) requestClose()
      }}
    >
      <div className="dialog-inner">
        <header className="card-head">
          <div className="card-titles">
            <h2>{title}</h2>
            {description && <p className="muted small">{description}</p>}
          </div>
          <button type="button" className="icon-btn small" onClick={requestClose} aria-label={closeLabel}>
            <X size={16} />
          </button>
        </header>
        {asking && (
          <div className="discard-ask" role="alertdialog" aria-label={t('Discard what you typed?')}>
            <p>{t('Discard what you typed?')}</p>
            <div className="dialog-actions">
              <button type="button" className="btn-outline" onClick={() => setAsking(false)}>
                {t('Keep editing')}
              </button>
              <button type="button" className="btn-danger" onClick={discard}>
                {t('Discard')}
              </button>
            </div>
          </div>
        )}
        <div className="dialog-body">{children}</div>
        {footer && <footer className="dialog-foot">{footer}</footer>}
      </div>
    </dialog>
  )
}
