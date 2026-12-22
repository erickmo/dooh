UI3 source copied into this app.
Source: https://github.com/erickmo/Vernon-ui-dashboard-1, path ui3/src
Commit: d4226e9 (synced 2026-12-21 from cba5f9b8. Before that, ace38f57 in steps; upstream changed kit/styles.css for reports table rules and login card rules. ReportsScreen.tsx and LoginScreen.tsx are not copied; components/AuthLayout.tsx follows the new login card layout with this app's own text.)

Copied and kept: kit/ (Button, Card, Dialog, Drawer, FormField, TextInput, SearchableSelect, DataTable, Pager, PageHeader, SplitPanes, StatusBadge, Icon, Overlay, theme, hooks, styles.css, AppShell), config/types.ts (trimmed to Tone, Option and AppConfig), config/app.config.ts (this app's colours).

Since 2026-12-21 the page frame (kit/AppShell.tsx) and the dashboard pages use the UI3 markup and classes. The console (frontend/console/src/kit) has the same AppShell.tsx and styles.css.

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
- kit/AppShell.tsx (copied, then changed in these places only): imports from react-router; `brand` prop replaces the robot mark and the name (the TAMPILNO logo); `search` prop replaces the visual search (the "Jump to page" search); `topbarExtra` prop (quota chips); `userMenuItems` prop (language, Change password) above Log out; the "Help and support" line, the version and the unread dot on the bell are left out; Log out is only in the account menu; the user name line says "Signed in" through t(); `useShellCrumbs` lets a page's Breadcrumbs show in the top bar (components/Breadcrumbs.tsx draws nothing itself).
- Not copied: ConfirmDialog, Toast, SortableGrid, Charts, FieldInput, DateTimeField, RangeSlider, RobotMark, lib/, test/, the demo data and the mock auth. The demo credentials were removed.
- components/AuthLayout.tsx uses the UI3 login card (ui3-login classes), with this app's text (eyebrow, pitch and sign-in line on every sign-in page). No demo hint, no robot mark.
- Router: react-router (BrowserRouter basename from BASE_URL).
- kit/styles.css sidebar: UI3 values (cloned from UI3 d4226e9 on 2026-12-22, owner: "clone the component from UI3"), except the menu sizes below. The sidebar loop iterations 1 to 3 of 2026-12-22 are reverted. Same in console kit.
- kit/styles.css sidebar menu sizes, 2026-12-22 (owner: "the sidebar menu item is too condensed"): rows 40px high (UI3: 36px), text 14px (UI3: 13px), icons 32px (UI3: 28px), 4px between rows (UI3: 2px). Both apps, same kit. The console-only override in console app.css was moved here and removed.
- kit/AppShell.tsx sidebar: same markup as UI3 except the brand slot (the app's logo) and no footer (see next bullet). Same in console kit.

To sync later: diff the same paths against a newer ui3 commit, copy the changed kit files, then re-apply the local changes above.
- kit/AppShell.tsx and kit/styles.css: sidebar footer removed (owner 2026-12-22): no user card, no "Help and support" line, no version. The account menu in the top bar stays the only account control. The footer CSS rules and folded overrides are removed too. Same change in console kit.
- kit/styles.css phone (639px and below) cards: a flush card around a table gets 12px padding, so the cards do not touch the card edge (2026-12-22 fix). Same change in console kit.
- kit/SplitPanes.tsx: dark prop (adds ui3-split--dark). kit/styles.css: dark list pane rules (.ui3-split--dark, .ui3-docked__*) for the console Settings page (2026-12-22). Same change in console kit. Dashboard does not use dark.
- kit/styles.css: .ui3-input padding 14px; number inputs flush spin buttons (pr-0, spin height full). kit/TextInput.tsx: ref prop typed (2026-12-22). Same change in console kit. Dashboard news item input now uses TextInput.
- kit/styles.css table body rows: 52px high, text 14px (was 40px, 13px). Header rows stay 40px. Phone cards unchanged. Same change in console kit (2026-12-22, owner: clients rows too condensed).
- 2026-12-22 (shared components, owner ask): kit/SelectInput.tsx (native select, same height as text inputs (--ui3-control-h, 40px)); kit/Button.tsx adds ButtonLink (a link that looks like a Button, router link with `to`, plain link with `href`); kit/DockedMenu.tsx moved here from console components (rows take `meta`; `empty` shown with no rows); dark pane CSS moved from console app.css into kit/styles.css so both apps share it; one field height 40px, set once by --ui3-control-h in kit/styles.css (text inputs, selects, top search, data card tools, page size select; was 36px, top search was 32px); select.ui3-input gets right padding for the arrow; ui3-trow table CSS removed (tables use DataTable).
- 2026-12-22 (owner: buttons and number boxes): kit/styles.css: every button (default, small, icon, block) is --ui3-control-h high, the same as text inputs. Number boxes: text right-aligned, and a shared stepper (kit/TextInput.tsx: .ui3-numfield) with its own up and down buttons, full height, replacing the browser arrows. Rupiah boxes (inputmode numeric) right-aligned too. kit/AppShell.tsx: topbar menu, collapse and bell buttons are the kit Button. kit/DockedMenu.tsx: classes renamed to .ui3-docked__head and .ui3-docked__empty (light by default; dark only inside ui3-split--dark). Links in the docked menu with `active` light up by exact address. kit/Button.tsx: ButtonLink takes `to` or `href`, not both. Dashboard Screen groups pane is light again (owner 2026-12-22).
- 2026-12-22 (owner: typed number touched the stepper): kit/styles.css .ui3-numfield > .ui3-input right padding 32px to 40px, so the number keeps a gap from the up and down buttons. Same change in console kit.
- 2026-12-22 (owner: stepper gaps): kit/TextInput.tsx: stepper buttons are disabled on read-only boxes too. Seconds boxes (GroupDialog, ScreenDialog) have min and max (2-120 slide, 30-3600 refresh), so the stepper stops at the range. Same change in console kit.
