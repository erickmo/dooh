UI3 source copied into this app.
Source: https://github.com/erickmo/Vernon-ui-dashboard-1, path ui3/src
Commit: cba5f9b8 (synced 2026-12-20 from ace38f57 in steps; upstream changed kit/styles.css for reports table rules and login card rules. ReportsScreen.tsx and LoginScreen.tsx are not copied; components/AuthLayout.tsx follows the new login card layout with this app's own text.)

Copied and kept: kit/ (Button, Card, Dialog, Drawer, FormField, TextInput, SearchableSelect, DataTable, Pager, PageHeader, SplitPanes, StatusBadge, Icon, Overlay, theme, hooks, styles.css), config/types.ts (trimmed to Tone, Option and AppConfig), config/app.config.ts (this app's colours).

Local changes (do not overwrite them on sync):
- kit/index.ts exports only the parts this app uses.
- kit/Pager.tsx, kit/DataTable.tsx, kit/SearchableSelect.tsx use t() for their words (Indonesian default). Pager uses t('item'/'items').
- kit/styles.css no longer imports react-datepicker.
- kit/Button.tsx: type="button" by default (a button in a form does not submit unless type="submit"). Busy text uses t().
- kit/Dialog.tsx: closeLabel prop; discard question (typed flag, data-dirty and data-cancel buttons, useDialogGuard and GuardedButton context). While the question is up, close attempts do nothing; focus goes to Keep editing and Keep editing returns it. Only an open dialog mounts (Dialog wraps OpenDialog), and it holds a react-router blocker for Back and Forward while something is typed. Imports react-router.
- main.tsx: createBrowserRouter + RouterProvider instead of BrowserRouter (useBlocker needs a data router). Same basename.
- kit/DataTable.tsx: clickable rows take Tab focus; Enter and Space open the row.
- kit/SearchableSelect.tsx: no-match text uses t(). kit/Pager.tsx: page button labels use t().
- kit/Dialog.tsx: asks "Discard what you typed?" before closing once a field changed (Escape, X, outside click, data-cancel buttons). Port of the old dooh Dialog.
- Not copied: AppShell, ConfirmDialog, Toast, SortableGrid, Charts, FieldInput, DateTimeField, RangeSlider, RobotMark, lib/, test/, the demo data and the mock auth. The demo credentials were removed.
- components/AuthLayout.tsx uses the UI3 login card (ui3-login classes), with this app's text (eyebrow, pitch and sign-in line on every sign-in page). No demo hint, no robot mark.
- Router: react-router (BrowserRouter basename from BASE_URL).

To sync later: diff the same paths against a newer ui3 commit, copy the changed kit files, then re-apply the local changes above.
