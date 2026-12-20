// Shared types for the UI3 kit (copied from UI3 and trimmed to what the kit and this app use).

export type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info';

export interface Option {
  label: string;
  value: string;
  tone?: Tone; // used to colour status badges in lists and details
}

// The colours of the app. kit/theme.ts copies them into CSS variables.
export interface AppConfig {
  theme: {
    primary: string;
    primaryText: string;
    accent: string;
    background: string;
    surface: string;
    text: string;
    muted: string;
    border: string;
    radius: string;
    sidebar: string;
    sidebarText: string;
    sidebarActive: string;
  };
}
