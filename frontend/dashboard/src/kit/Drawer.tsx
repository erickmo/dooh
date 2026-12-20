import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { Overlay } from './Overlay';
import { t } from '../i18n'

// Side panel. Slides in from the left or right. Good for filters, menus and quick edits.
export interface DrawerProps {
  open: boolean;
  onClose: () => void;
  title: string;
  side?: 'left' | 'right';
  footer?: ReactNode;
  children: ReactNode;
}

export function Drawer({ open, onClose, title, side = 'right', footer, children }: DrawerProps) {
  const id = `drw-${title.replace(/\W+/g, '-').toLowerCase()}`;
  return (
    <Overlay open={open} onClose={onClose} labelId={`${id}-title`} side={side}>
      <div className="ui3-overlay__head">
        <h2 id={`${id}-title`}>{title}</h2>
        <button type="button" className="ui3-btn ui3-btn--ghost ui3-btn--icon" data-ui3-close aria-label={t('Close')} onClick={onClose}><Icon name="x" size={16} /></button>
      </div>
      <div className="ui3-overlay__body ui3-drawer__body">{children}</div>
      {footer && <div className="ui3-overlay__foot">{footer}</div>}
    </Overlay>
  );
}
