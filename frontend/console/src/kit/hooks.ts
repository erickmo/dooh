import { useEffect, useState } from 'react';

// True when the screen matches a media query, like "(max-width: 899px)". Updates on resize.
export function useMediaQuery(query: string): boolean {
  const get = () => window.matchMedia(query).matches;
  const [matches, setMatches] = useState(get);
  useEffect(() => {
    const mql = window.matchMedia(query);
    const onChange = () => setMatches(mql.matches);
    mql.addEventListener('change', onChange);
    return () => mql.removeEventListener('change', onChange);
  }, [query]);
  return matches;
}

// How many overlays are open. The page behind may scroll again only when the last one closes, in whatever order they close.
let openOverlays = 0;

// Keeps Escape and body scroll rules for an open overlay.
export function useOverlayBehaviour(open: boolean, onClose: () => void) {
  useEffect(() => {
    if (!open) return;
    openOverlays += 1;
    document.body.style.overflow = 'hidden';
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
    window.addEventListener('keydown', onKey);
    return () => {
      openOverlays -= 1;
      if (openOverlays === 0) document.body.style.overflow = '';
      window.removeEventListener('keydown', onKey);
    };
  }, [open, onClose]);
}
