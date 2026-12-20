import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { Overlay } from './Overlay';
import { t } from '../i18n'

// Centre pop-up with a title, body and optional footer buttons.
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
  return (
    <Overlay open={open} onClose={onClose} labelId={`${id}-title`} wide={wide}>
      <div className="ui3-overlay__head">
        <h2 id={`${id}-title`}>{title}</h2>
        <button type="button" className="ui3-btn ui3-btn--ghost ui3-btn--icon" data-ui3-close aria-label={t('Close')} onClick={onClose}><Icon name="x" size={16} /></button>
      </div>
      <div className="ui3-overlay__body">{children}</div>
      {footer && <div className="ui3-overlay__foot">{footer}</div>}
    </Overlay>
  );
}
