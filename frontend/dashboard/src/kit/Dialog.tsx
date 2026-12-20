import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Button } from './Button';
import { Icon } from './Icon';
import { Overlay } from './Overlay';
import { t } from '../i18n';

// Centre pop-up with a title, body and optional footer buttons.
// Once a field has been typed or changed, Escape, the X, a click outside and a Cancel button ask first: "Discard what you typed?"
export interface DialogProps {
  open: boolean;
  onClose: () => void;
  title: string;
  wide?: boolean;
  footer?: ReactNode;
  children: ReactNode;
}

export function Dialog({ open, onClose, title, wide, footer, children }: DialogProps) {
  const id = `dlg-${title.replace(/\W+/g, '-').toLowerCase()}`;
  // True once the user has typed or changed a field.
  const typed = useRef(false);
  const [asking, setAsking] = useState(false);

  useEffect(() => {
    if (open) {
      typed.current = false;
      setAsking(false);
    }
  }, [open]);

  function requestClose() {
    if (typed.current) setAsking(true);
    else onClose();
  }

  function discard() {
    typed.current = false;
    setAsking(false);
    onClose();
  }

  return (
    <Overlay open={open} onClose={requestClose} labelId={`${id}-title`} wide={wide}>
      <div
        className="contents"
        onInput={() => {
          typed.current = true;
        }}
        onChange={() => {
          typed.current = true;
        }}
        onClickCapture={(e) => {
          // A Cancel button (data-cancel) while text is typed: ask first and stop the click here.
          if (typed.current && (e.target as HTMLElement).closest('[data-cancel]')) {
            e.preventDefault();
            e.stopPropagation();
            setAsking(true);
          }
        }}
      >
        <div className="ui3-overlay__head">
          <h2 id={`${id}-title`}>{title}</h2>
          <button type="button" className="ui3-btn ui3-btn--ghost ui3-btn--icon" data-ui3-close aria-label={t('Close')} onClick={requestClose}><Icon name="x" size={16} /></button>
        </div>
        {asking && (
          <div role="alertdialog" aria-label={t('Discard what you typed?')} className="mx-5 mt-4 rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
            <p className="mb-3">{t('Discard what you typed?')}</p>
            <div className="flex justify-end gap-2">
              <Button variant="secondary" size="small" onClick={() => setAsking(false)}>{t('Keep editing')}</Button>
              <Button variant="danger" size="small" onClick={discard}>{t('Discard')}</Button>
            </div>
          </div>
        )}
        <div className="ui3-overlay__body">{children}</div>
        {footer && <div className="ui3-overlay__foot">{footer}</div>}
      </div>
    </Overlay>
  );
}
