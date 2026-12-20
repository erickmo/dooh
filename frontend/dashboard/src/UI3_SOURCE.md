UI3 source copied into this app.
Source: https://github.com/erickmo/Vernon-ui-dashboard-1, path ui3/src
Commit: f4b979ad (synced 2026-12-20 from ace38f57; only kit/styles.css changed upstream: reports table rules. ReportsScreen.tsx not copied, this app has no reports page.)

Copied and kept: kit/ (Button, Card, Dialog, Drawer, FormField, TextInput, SearchableSelect, DataTable, Pager, PageHeader, SplitPanes, StatusBadge, Icon, Overlay, theme, hooks, styles.css), config/types.ts (trimmed to Tone, Option and AppConfig), config/app.config.ts (this app's colours).

Local changes (do not overwrite them on sync):
- kit/index.ts exports only the parts this app uses.
- kit/Pager.tsx, kit/DataTable.tsx, kit/SearchableSelect.tsx use t() for their words (Indonesian default). Pager uses t('item'/'items').
- kit/styles.css no longer imports react-datepicker.
- Not copied: AppShell, ConfirmDialog, Toast, SortableGrid, Charts, FieldInput, DateTimeField, RangeSlider, RobotMark, lib/, test/, the demo data and the mock auth. The demo credentials were removed.
- Router: react-router (BrowserRouter basename from BASE_URL).

To sync later: diff the same paths against a newer ui3 commit, copy the changed kit files, then re-apply the local changes above.
