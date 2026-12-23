import type { AppConfig } from './types'

// Colours and sizes for the Promo Display client area (UI3 standard). The purple matches the dashboard gradient (dooh.css).
export const appConfig: AppConfig = {
  theme: {
    primary: '#6b4580',
    primaryText: '#ffffff',
    accent: '#6b4580',
    background: '#f4f6f9',
    surface: '#ffffff',
    text: '#0f172a',
    muted: '#526077',
    border: '#e3e8ef',
    radius: '8px',
    sidebar: '#ffffff',
    sidebarText: '#475569',
    sidebarActive: '#6b4580',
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
}
