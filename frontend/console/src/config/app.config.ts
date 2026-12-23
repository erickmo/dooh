import type { AppConfig } from './types';

// Colours and sizes for the Promo Display developer console (UI3 standard). The violet is the TAMPILNO brand color (docs/logo); every tint is made from `primary`.
export const appConfig: AppConfig = {
  theme: {
    primary: '#5f1fd1',
    primaryText: '#ffffff',
    accent: '#5f1fd1',
    background: '#f4f6f9',
    surface: '#ffffff',
    text: '#0f172a',
    muted: '#526077',
    border: '#e3e8ef',
    radius: '8px',
    sidebar: '#ffffff',
    sidebarText: '#475569',
    sidebarActive: '#5f1fd1',
  },
  font: "'Plus Jakarta Sans Variable', ui-sans-serif, system-ui, -apple-system, 'Segoe UI', sans-serif",
  sizes: {
    text: 12,
    weight: 400,
    control: 32,
    controlSmall: 28,
    topbar: 48,
    logo: 18,
    tableHead: 36,
    tableRow: 48,
  },
};
