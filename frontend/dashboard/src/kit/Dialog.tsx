import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from 'react';
import { NavigationType, useBlocker } from 'react-router';
import { Button, type ButtonProps } from './Button';
import { Icon } from './Icon';
import { Overlay } from './Overlay';
import { t } from '../i18n';

// Centre pop-up with a title, body and optional footer buttons.
// Once a value has changed, Escape, the X, a click outside, a Cancel button (data-cancel) and a guarded action ask first:
// "Discard what you typed?". A text field counts as a change by itself. A custom control marks it with data-dirty on the button,
// or with useDialogGuard().markChanged() when it is not inside the dialog's own markup.
// Browser Back and Forward ask the same way (the router holds the step). Needs a data router (see main.tsx).
export interface DialogProps {
  open: boolean;
  onClose: () => void;
  title: string;
  wide?: boolean;
  /** Accessible name of the X button. Default "Close". */
  closeLabel?: string;
  footer?: ReactNode;
  children: ReactNode;
}

type DialogGuard = { markChanged: () => void; guard: (action: () => void) => void };
const DialogContext = createContext<DialogGuard>({ markChanged: () => {}, guard: (action) => action() });

// For controls inside a Dialog. guard(action) runs action now, or after the discard question when something has changed.
export function useDialogGuard(): DialogGuard {
  return useContext(DialogContext);
}

// A footer button whose action leaves the form (for example Delete): it goes through the discard question first.
export function GuardedButton({ onAction, ...props }: Omit<ButtonProps, 'onClick'> & { onAction: () => void }) {
  const { guard } = useDialogGuard();
  return <Button {...props} onClick={() => guard(onAction)} />;
}

// Nothing is mounted while closed, so only an open dialog holds a Back guard with the router.
export function Dialog({ open, ...props }: DialogProps) {
  if (!open) return null;
  return <OpenDialog {...props} />;
}

function OpenDialog({ onClose, title, wide, closeLabel, footer, children }: Omit<DialogProps, 'open'>) {
  const id = `dlg-${title.replace(/\W+/g, '-').toLowerCase()}`;
  // True once a value has changed.
  const typed = useRef(false);
  // The action to run when the user chooses Discard (a guarded action). null means a plain close.
  const pending = useRef<(() => void) | null>(null);
  const askRef = useRef<HTMLDivElement>(null);
  // The element that had focus before the question opened. Keep editing gives focus back to it.
  const returnFocus = useRef<HTMLElement | null>(null);
  const [asking, setAsking] = useState(false);

  // Browser Back or Forward while something has changed: the router holds the step until the user answers.
  const back = useBlocker(({ historyAction }) => historyAction === NavigationType.Pop && typed.current);
  const showQuestion = asking || back.state === 'blocked';

  // The question takes the keyboard: focus goes to "Keep editing".
  useEffect(() => {
    if (!showQuestion) return;
    returnFocus.current = document.activeElement as HTMLElement | null;
    askRef.current?.querySelector('button')?.focus();
  }, [showQuestion]);

  // While the question is up, Escape, X, a click outside and Cancel do nothing: the question stays until Keep editing or Discard.
  function requestClose() {
    if (typed.current) setAsking(true);
    else onClose();
  }

  function guard(action: () => void) {
    if (typed.current) {
      pending.current = action;
      setAsking(true);
    } else {
      action();
    }
  }

  function discard() {
    const action = pending.current;
    pending.current = null;
    typed.current = false;
    setAsking(false);
    // A held Back or Forward step goes on. The new address closes the dialog.
    if (back.state === 'blocked') back.proceed();
    else if (action) action();
    else onClose();
  }

  return (
    <DialogContext.Provider value={{ markChanged: () => { typed.current = true; }, guard }}>
      <Overlay open onClose={requestClose} labelId={`${id}-title`} wide={wide}>
        <div
          className="contents"
          onInput={() => {
            typed.current = true;
          }}
          onChange={() => {
            typed.current = true;
          }}
          onClickCapture={(e) => {
            const el = e.target as HTMLElement;
            if (el.closest('[data-cancel]')) {
              // A Cancel button while something has changed: ask first, and stop this click here.
              if (typed.current) {
                e.preventDefault();
                e.stopPropagation();
                setAsking(true);
              }
            } else if (el.closest('[data-dirty]')) {
              typed.current = true;
            }
          }}
        >
          <div className="ui3-overlay__head">
            <h2 id={`${id}-title`}>{title}</h2>
            <button type="button" className="ui3-btn ui3-btn--ghost ui3-btn--icon" data-ui3-close aria-label={closeLabel ?? t('Close')} onClick={requestClose}>
              <Icon name="x" size={16} />
            </button>
          </div>
          {showQuestion && (
            <div ref={askRef} role="alertdialog" aria-label={t('Discard what you typed?')} className="mx-5 mt-4 rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
              <p className="mb-3">{t('Discard what you typed?')}</p>
              <div className="flex justify-end gap-2">
                <Button
                  variant="secondary"
                  size="small"
                  onClick={() => {
                    pending.current = null;
                    setAsking(false);
                    if (back.state === 'blocked') back.reset();
                    returnFocus.current?.focus();
                  }}
                >
                  {t('Keep editing')}
                </Button>
                <Button variant="danger" size="small" onClick={discard}>
                  {t('Discard')}
                </Button>
              </div>
            </div>
          )}
          <div className="ui3-overlay__body">{children}</div>
          {footer && <div className="ui3-overlay__foot">{footer}</div>}
        </div>
      </Overlay>
    </DialogContext.Provider>
  );
}
