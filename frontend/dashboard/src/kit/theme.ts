import type { AppConfig } from '../config/types';

// Copies the theme from the app config into CSS variables. Call once at start.
export function applyTheme(theme: AppConfig['theme']) {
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
}
