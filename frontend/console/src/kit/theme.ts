import type { AppConfig } from '../config/types';

// Copies the colours and sizes from the app config into CSS variables. Call once, before the first draw.
export function applyTheme({ theme, font, sizes }: AppConfig) {
  const root = document.documentElement.style;
  root.setProperty('--ui3-primary', theme.primary);
  root.setProperty('--ui3-primary-text', theme.primaryText);
  root.setProperty('--ui3-accent', theme.accent);
  root.setProperty('--ui3-bg', theme.background);
  root.setProperty('--ui3-surface', theme.surface);
  root.setProperty('--ui3-text', theme.text);
  root.setProperty('--ui3-muted', theme.muted);
  root.setProperty('--ui3-border', theme.border);
  root.setProperty('--ui3-radius', theme.radius);
  root.setProperty('--ui3-sidebar-bg', theme.sidebar);
  root.setProperty('--ui3-sidebar-text', theme.sidebarText);
  root.setProperty('--ui3-sidebar-active', theme.sidebarActive);
  root.setProperty('--ui3-font', font);
  root.setProperty('--ui3-fs', `${sizes.text}px`);
  root.setProperty('--ui3-weight', String(sizes.weight));
  // The dashboard's drawings (styles/*.css) were drawn for 14px text; this keeps their text in step.
  root.setProperty('--text-scale', String(sizes.text / 14));
  root.setProperty('--ui3-control-h', `${sizes.control}px`);
  root.setProperty('--ui3-control-h-sm', `${sizes.controlSmall}px`);
  root.setProperty('--ui3-topbar-h', `${sizes.topbar}px`);
  root.setProperty('--ui3-logo-h', `${sizes.logo}px`);
  root.setProperty('--ui3-head-h', `${sizes.tableHead}px`);
  root.setProperty('--ui3-row-h', `${sizes.tableRow}px`);
}
