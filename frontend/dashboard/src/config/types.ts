// Shared types for the UI3 kit (copied from UI3 and trimmed to what the kit and this app use).

export type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info';

export interface Option {
  label: string;
  value: string;
  tone?: Tone; // used to colour status badges in lists and details
}

// The colours and sizes of the app. kit/theme.ts copies them into CSS variables.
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
  // The font family. The font file itself is imported in main.tsx.
  font: string;
  // In px, except weight. Every shared component reads these, so one change here shows on every page.
  sizes: {
    text: number; // normal text; all other text sizes are a share of it (kit/styles.css)
    weight: number; // thickness of normal text: 300 thin, 400 regular. Titles and labels are 500 or 600
    control: number; // buttons, inputs, selects (40 on phones)
    controlSmall: number; // small buttons, the top bar's buttons and search, the pager
    topbar: number; // top bar, and the logo row beside it
    logo: number; // logo in the sidebar
    tableHead: number;
    tableRow: number;
  };
}
