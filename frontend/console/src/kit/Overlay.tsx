import { useEffect, useRef, type ReactNode } from 'react';
import { useOverlayBehaviour } from './hooks';

// Base for dialogs and drawers. Handles Escape, scroll lock, focus and clicks on the dark background.
export interface OverlayProps {
  open: boolean;
  onClose: () => void;
  labelId: string;
  side?: 'center' | 'left' | 'right';
  wide?: boolean;
  role?: 'dialog' | 'alertdialog';
  children: ReactNode;
}

export function Overlay({ open, onClose, labelId, side = 'center', wide, role = 'dialog', children }: OverlayProps) {
  const panel = useRef<HTMLDivElement>(null);
  useOverlayBehaviour(open, onClose);

  useEffect(() => {
    if (!open) return;
    const before = document.activeElement as HTMLElement | null;
    panel.current?.querySelector<HTMLElement>('input, select, textarea, button:not([data-ui3-close]), [tabindex]')?.focus();
    return () => before?.focus();
  }, [open]);

  if (!open) return null;
  const isDrawer = side !== 'center';
  return (
    <div className={`ui3-overlay ui3-overlay--${side}`} onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div
        ref={panel}
        role={role}
        aria-modal="true"
        aria-labelledby={labelId}
        className={isDrawer ? 'ui3-drawer' : `ui3-dialog${wide ? ' ui3-dialog--wide' : ''}`}
      >
        {children}
      </div>
    </div>
  );
}
