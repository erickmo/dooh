# Promo Display: Design (approved)

Approved by the owner on 2026-12-12. The screens, the seven designs (Classic, Bold, Grid, Hero, Sale, Banner, Two grids; the last four were added on 2026-12-16) and the admin page are built to this doc.

Revised 2026-12-15: sections inside screen groups; a screen can show one section. Earlier: data model v3 (screen groups, contents through the API, templates; connections removed).

## What it is

Screens that show promo slides: picture, name, price, promo dates, promo scheme.
Each screen is a **screen**. One **master** server manages all screen groups, screens, promo contents and templates.

## The main rule

Screens only talk to the master. A screen never holds anything but its screen key.

## Parts

1. **Master server**
   - **Screen groups**: name only. One group has many screens.
   - **Screens**: name, template, screen width and height, group, settings (slide seconds, refresh seconds, items per page), screen key, and the one section it shows (or all). A screen uses one template.
   - **Sections**: parts of one screen group, for one kind of promo (for example Product promo or Membership invitation). A section has a name only. Deleting a section moves its promos to no section.
   - **Contents**: one item each, of two kinds. A **promo** is one product slide: section (or none), name, promo title, price, old price, currency, promo dates and time, discount percent, picture. A **banner** is a label and caption drawn over the slides: format (`full`, `half` or `strip`, a third of the screen), position (top, bottom, left, right or center), label, caption. A banner has no picture. Its price, discount and section are not used on the screen. Each promo also has show time (on or off) and time zone (WIB, WITA or WIT). The time zone is a label from older versions; every content starts and stops on the client's own clock (Time zone page). Set only through the Content API. The picture is stored in object storage (DigitalOcean Space); the database keeps only its object key.
   - **Client API tokens**: created and revoked in the client dashboard. Valid for that client only. Only a SHA-256 hash is stored. The token is shown once, at creation.
   - **Admin page**: password protected. Manage screen groups, screens, templates and API tokens. Contents are read-only here.
   - **Screen API**: gives each screen its settings, its promo list and its pictures.
   - **Content API**: lets a client add, change and delete contents with its API token.
   - **Picture route**: answers with a short signed link to the stored picture of a content. Screens never get any other address.
2. **Templates**: one file per template. Takes the common promo format and the screen size, and draws the slides. Each template also sets its own animation. New template = new file.
3. **Screen page**: opens in the screen's browser with the screen key in the address. Reads its settings and promos, shows slides, refreshes itself.

## Common promo format

`id, kind, name, promo_title, caption, price, old_price, currency, promo_start, promo_end, show_time, time_zone, discount_percent, banner_format, banner_position`

`picture` is a master address, for a promo only (for example `/screen/<key>/picture/<content_id>`).

## Screen API (only its own key, no admin login)

- `GET /screen/{key}/config`: name, template, width, height, slide_seconds, refresh_seconds, items_per_page
- `GET /screen/{key}/promos`: list of promos in the common format
- `GET /screen/{key}/picture/{content_id}`: answers 302 to a short signed link to the picture in object storage (DigitalOcean Spaces). Only contents of this screen's group can be fetched; other contents give 404. 503 while storage is not set (Storage page in the console) or the link cannot be made. It never fetches an address set by a client.

## Admin API (admin password)

- Screen groups: list, create, edit, delete. Delete is refused while the group has screens.
- Screens: list, create, edit, delete. Shows the screen key and the screen link.
- Templates: list (read from the template files)
- API tokens: list, create (token shown once), revoke
- Contents: read-only list for each screen

## Data flow

Client's system → Content API (API token) → MariaDB.
Screen → master (screen key) → MariaDB.

The master reads the database. There is no outside data source and no cache.

## Stack (chosen by you)

- **MariaDB** holds screen groups, screens, contents (with the object key of each picture) and API token hashes.
- **Go** backend (standard library HTTP, one database driver). Serves the API, the screen pages and the dashboard files.
- **React** dashboard, built from the ui1 desktop template (`Vernon-ui-dashboard-1/ui1/desktop`, sidebar layout): same components, same tokens, same list and detail patterns.
- **Screen page**: plain JavaScript served by the Go server (no React), so a cheap screen box stays light.

## Non-goals (version 1)

- User accounts with roles
- Video slides
- Offline mode when the master is down
- Hosting setup
- Showing promos at set times of day

## My calls (change any of them)

- **Audience**: shoppers in a store. Big picture, big price.
- **Two grids template** (`split`, added 2026-12-16): the screen is split into two grids, one per section of the group (side by side on a wide screen, one above the other on a tall screen). The group picks the two sections. Each slide shows one page from each grid; a grid with fewer pages starts again while the other is still going. The screen's own "show one section" pick does not apply here.
- **QR code** (added 2026-12-18): a screen group can show a QR code on all its screens (`qr_enabled`, and the link it opens in `qr_url`). The player draws it (`stageHTML` in `backend/api/web/player/app.js`) and `app.css` places it: each look and shape has its own corner (the `--qr-*` rules), bottom right by default. Grids and the looks with sections keep a strip free for it: the right side on a wide screen, the bottom on a tall one. It sits on a white card above the slides, and never over the footer or over text or a promo card. On some looks it covers part of the photo. Banners are not checked against it yet.
- **YouTube video** (added 2026-12-22): a promo can hold a YouTube link (`youtube_url`; the screen keeps only the 11-character `youtube_id`). The screen plays the video in place of the picture, from start to end, and the slide moves on when it ends. If the video cannot play (player not loaded, blocked, removed, or a live stream), the picture shows for `slide_seconds`. A video that stalls falls back after its length plus 60 seconds. Each group has `youtube_sound` (default off): the first video of a slide plays with sound when it is on; the others play muted. Dashboard only for now; the developer console cannot add links. The player loads the YouTube player from `youtube.com`.
- **Special event** (added 2026-12-19): each screen group picks one special event (`event`: `''` for none, or `christmas`, `new-year`, `eid`, `ramadan`, `valentine`, `independence`, `double-date`, `chinese-new-year`). Every screen in the group then shows a colored frame and the event's colors. The player adds an `ev-<id>` class to the stage and an `ev-frame` element (see `app.css`). A group accent color that is set still wins. The server only accepts ids from its list (`specialEvents` in `server.go`), else 422.
- **Modern looks** (added 2026-12-19): ten more one-promo looks, `glass`, `big-number`, `bento`, `aurora`, `pill`, `neo-brutal`, `minimal`, `gradient-photo`, `tilt` and `stripe-split`. Their QR corners are set in `app.css` so the code sits on the picture, never on the text.
- **Advertising looks** (added 2026-12-23): twelve one-promo looks in the style of modern Asian TV and city-screen ads: `prime-time`, `seoul`, `tokyo`, `shibuya`, `mega-sale`, `gold-reserve`, `fresh-table`, `idol-stage`, `lookbook`, `nusantara`, `keynote`, `led-corner`. Each plays like a spot (picture, name, price) and then holds a readable end frame. They use two fonts served from `/player/fonts` (Archivo and Shippori Mincho, Open Font License 1.1). Long names and prices shrink by themselves (`adScale` in `app.js`). A group accent color gets a text color that reads on it (`--on-accent`). `banner` and `three-rows` were fixed the same day: text no longer touches the edge, and pictures stand beside the text on a wide screen.
- **Looks taken out** (2026-12-23): 12 looks that were hard to read or hid the picture: `cover`, `coin-flip`, `front-page`, `comic`, `receipt`, `big-number`, `aurora`, `pill`, `film-strip`, `stamp-sheet`, `classifieds`, `riso-print`. The list then had 37 looks. A group or screen that used one moves to another look at the next start (`retiredTemplates` in `store.go`).
- **Looks with sections** (added 2026-12-16): six looks with two grids (`two-side` Side by side, `two-side-left`, `two-side-right`, `two-stack` Top and bottom, `two-stack-top`, `two-stack-bottom`) and six with three grids (`three-columns`, `three-rows`, `three-big-left`, `three-big-right`, `three-big-top`, `three-big-bottom`). Each has a fixed layout, set in `backend/api/web/player/app.css`, and its grid shares are in `LAYOUTS` in `backend/api/web/player/app.js`. The group picks one section per grid, in grid order (`split_left`, `split_right`, `split_third`). Each look is tagged with its section count (`sections` in the templates list) and the dashboard can filter by it. Each slide shows one page from each grid, as for Two grids.
- **TAMPILNO logo** (new 2026-12-23): a display on a stand, split into content blocks that make a T, with hand-drawn capitals. All versions (light, dark, purple, one color, icon, symbol) are in `docs/logo`. The apps use the light one (`tampilno-logo.svg`), the purple one on the sign-in side (`tampilno-logo-light.svg`) and the icon as `favicon.png`. The folded sidebar shows the left part only, so the symbol must stay at the left, 1.2 times as wide as the logo is high.
- **App color** (2026-12-23): both apps use the brand violet `#5f1fd1`. It is set once per app, `theme.primary` in `src/config/app.config.ts`; the kit makes its tints from it. The dashboard's drawings use the `--brand` values in `tokens.css`, and the sign-in side has its own gradient in `login.css`.
- **Public website** (added 2026-12-23): one Indonesian page in `backend/api/web/site`, plain HTML, CSS and JavaScript with no build step. It opens at `/site/` on every address, and at `/` on the address in `SITE_HOST` (its `www.` address too). There, any page that is not part of the website (`/register`, `/login`) goes to the saved client dashboard address. The screens at the top (three on a wide window, one on a phone) and the small one beside the look's description are the real screen player: `tv.html` loads `/player/app.js`, and `tv.js` answers its requests with the promo the visitor types, so nothing is sent to the server. The pictures `look-*`, `ev-*`, `tall-qr` and `multi-menu` are photos of the player; make them again when those looks change. The number of free screens and the lowest price of a paid screen (with the number of screens it starts from) and the price of the first paid screen come from `/api/register/status`, because both are console settings; with no price saved the price line stays hidden.
- **Branding per group** (added 2026-12-16): each group can set a logo, footer news (a ticker along the bottom of the screen, one item per line) an accent color (any color, or the template's own colors; the labels, badges, footer and progress bar use it), a background color (shows on Classic, Grid and Two grids only; the text turns white or dark to read on it), a footer text color, and the logo side (left or right of the footer). Screens of the group show the same branding.
- **Hero, Sale and Banner templates** (added 2026-12-16): Hero has the full picture with a white price card on it. Sale is red, with a big yellow panel showing the discount (or the word SALE when the promo has no discount), then the picture and price. Banner has the full picture with a dark strip along the bottom for the name and price.
- **Banner boxes** (added 2026-12-17): a banner is a label and caption drawn over the slides, in a box of the chosen format (whole screen, half, or a third) at the chosen position (top, bottom, left, right or center). The promos keep sliding under it. Banners show on every screen of the group, whatever section the screen shows. Any template can show them.
- **Grid template**: one page of promos per slide. The number per page is set per screen (1, 2, 3, 4, 6, 8, 9 or 12). Rows and columns follow the screen shape; a last page with fewer promos fills only the cells it needs.
- **Screen size**: each screen has its own width and height. Presets: 1920×1080 (wide) and 1080×1920 (tall). The template scales to fit.
- **Promo source**: each promo is a content added through the API. No outside data source.
- **Screen key**: random. Shown in the admin page. Can be made new again.
- **Picture storage**: the picture is uploaded with the content to object storage (DigitalOcean Space, set on the console Storage page). The database keeps only its object key. No fetching from any other address.
- **Animation**: products slide one after another, each shown for the screen's slide time (default 5 seconds). Classic slides in from the right. Bold slides up from the bottom. Hero, Sale, Banner and Two grids slide in from the right, like Classic. The picture slowly zooms out, and the text rises in. A progress bar shows time left. A screen can turn animation off when the reduce-motion setting is on.

## Open for later

- Where the master runs (your server).
- User accounts and roles.

## Version 2: many clients (built)

Status: built on 2026-12-12. Server tests and browser checks pass. Sign-in from the wrong address is refused (added 2026-12-12). Not yet live on the real server: DNS, certificates and the first start are still to be done (to-dos 8u69bcmivf, 8ugo9j2ck7, 8uqjfkcrgq). Addresses: `tampilno-console.vernon.id` and `tampilno-dashboard.vernon.id`. Steps are in README.md under "Going live".

The app becomes a service for many clients. Each client manages its own screen groups, screens and API tokens. The developer manages all clients in a separate console.

**Who uses what**
- **Developer (`frontend/console`, own subdomain `tampilno-console.vernon.id`):** creates clients, sees the list of clients, resets a client's password, and turns a client on or off.
- **Client (`frontend/dashboard`, own subdomain `tampilno-dashboard.vernon.id`):** signs in with email and password. Adds its own screen groups, screens and API tokens. Sees only its own.
- **Both apps use the ui1 design** (sidebar layout, ui1 shared components and CSS). Forms stay in dialogs. Each dialog has its own address, for example `/groups/1?dialog=edit-group`, so a link opens it. A dialog about one row adds `&item=<id>`. The client dashboard page keeps its purple gradient band.
- **Screens:** no change. Each screen still opens with its own secret link on the dashboard subdomain, and the screen never knows which client owns it.

**Decisions (say go, or change any of them)**
1. Developers create client accounts. No public sign-up.
2. One login per client for now. More users per client come later.
3. No billing and no limit on screens.
4. The developer sets a client's password. Clients can also change their own password, after typing the current one (`POST /api/account/password`), and so can a developer in the console (`POST /api/console/account/password`). The change ends every older sign-in; the answer carries a new token for this device. Fingerprint sign-in uses passkeys (WebAuthn, table `passkeys`, `passkeys.go`): the server keeps a public key only, a key works on the one web address where it was added, adding one needs the current password, and any new password or email deletes them. Routes: `POST /api/passkey/login/start` and `/finish`; `GET`, `POST .../start`, `POST .../finish` and `DELETE .../{id}` under `/api/account/passkeys` and `/api/console/account/passkeys`.
5. Existing test data moves to a first client named "Test client".
6. The console and the client dashboard each get their own subdomain. Both use the ui1 design. Names: `tampilno-console.vernon.id` and `tampilno-dashboard.vernon.id`.

**Rules**
- Every screen group, screen and API token belongs to one client. Asking for another client's item returns "Not found", so nothing leaks.
- A client that is turned off cannot sign in, and its screens show the waiting message.
- Passwords are stored in scrambled form, never as plain text.
- Sign-in keeps the same limit: 10 failed tries per 10 minutes from one address. Behind a proxy (`TRUST_PROXY=true`) the address is the one the proxy saw.
- An unknown email takes as long to answer as a wrong password, so the wait does not show which emails have accounts.
- On first start, `DEVELOPER_EMAIL` and `ADMIN_PASSWORD` create the first developer, if no developer exists yet.
- One server runs both apps. It picks the app by the web address used: the console subdomain serves the developer app, the dashboard subdomain serves the client app.
- Each app lets in only its own kind of user. A client who signs in on the console address, or a developer who signs in on the dashboard address, is told to use the other address.
- A client who is turned off while signed in is signed out of the dashboard at its next request, and sees the reason on the sign-in page.

**Routes (new or changed)**
- `POST /api/login` with email and password. Returns a sign-in token and the user's role (developer or client). Replaces the old `/api/admin/login`.
- Developer only: `GET` and `POST /api/console/clients`. `GET`, `PUT` (name, on or off, time zone, sign-in email; a field left out keeps its value; the email changes the address only, not the password, and needs an existing sign-in) and `POST /api/console/clients/{id}/reset-password` (sets the sign-in email and a new password; creates the sign-in if the client has none).
- Developer only: `GET` and `PUT /api/console/dashboard-address` (body `{"address": "..."}`): the client dashboard web address. The console shows it when a client is made and on the Dashboard page. Only `http` or `https` with a host name, at most 200 characters, no user name or password. Empty clears it. Stored in the one-row table `dashboard_settings`.
- `GET /api/console/clients` and `GET /api/console/clients/{id}`: the client object has `group_count` (screen groups, replaces `connection_count`) and `screen_count`.
- Client: the existing `/api/admin/...` routes, now limited to the client's own screen groups, screens and API tokens. The old `/api/admin/login` is replaced by `POST /api/login`.
- A group, screen or API token from another client is "Not found". A screen of a turned-off client returns a "turned off" answer, and its screen shows the waiting message.

## Migration to version 3

Dev only for now. On start the server drops the `connections` table. Each client's screens with no group go into a group named "Default". Screen keys and client logins are kept. Screens with no contents show the waiting message until contents arrive.

## API contract (version 3)

Note: version 2 (above) changes the sign-in: `POST /api/admin/login` with a password is replaced by `POST /api/login` with an email and password.

All errors return JSON `{"error": "message"}` with a fitting status (400, 401, 403, 404, 409, 422).

### Admin API (`/api/admin/...`, header `Authorization: Bearer <token>`)

- Screen groups
  - `GET /api/admin/groups` → `[{id, name, template, slide_seconds, refresh_seconds, items_per_page, news, color, background_color, footer_text_color, logo_side, logo, split_left, split_right, split_third, qr_enabled, qr_url, youtube_sound, screen_count, content_count, created_at, updated_at}]`
  - `POST /api/admin/groups` body `{name, template, slide_seconds, refresh_seconds, items_per_page, news, color, background_color, footer_text_color, logo_side, split_left, split_right, split_third, qr_enabled, qr_url, youtube_sound}` → created. A field that is not sent gets the default: classic, 10, 300, 6, no news, template colors, left logo, no sections, QR code off.
  - `GET|PUT|DELETE /api/admin/groups/{id}`. A PUT keeps the saved value of any field it does not send. Delete returns 409 if the group still has screens. Otherwise it removes the group's promo slides, their pictures and the logo.
  - Branding (applies to every screen of the group, whatever its own settings): `news` is the footer news, one item per line, up to 1000 characters. `color`, `background_color` and `footer_text_color` are `""` (the default) or a color as `#rrggbb`. `logo_side` is `left` or `right`. Anything else → 422.
  - QR code (on every screen of the group): `qr_enabled` is a boolean. When it is on, `qr_url` is the link the code opens: `http://` or `https://`, up to 500 characters, else 422. A link is kept while the code is off. The code itself holds a short link, `/q/{code}` on the `SITE_HOST` address (or the screen's own address), with one code per screen that never changes. It counts the scan and answers 302 to `qr_url`. Kept per hour: the screen, the group and the kind of phone; nothing else about the visitor. Link previews and robots are not counted.
  - `GET /api/admin/groups/{id}/qr-scans` → `{total, days, hours, week, phones, screens}` for the last 28 days (four full weeks; `week` is 7 days from Monday by 24 hours) on the client's own clock.
  - `GET /api/admin/groups/{id}/shown?month=2026-12` → `{month, since, contents, days, screens}`: how often and how long each slide and banner was on screen in that month (this month when left out), per day and per screen, and how long each screen was connected. The dashboard shows it as a tab of the group page (`/groups/{id}?tab=report`), to print or save as a PDF. A deleted slide stays in the report with its last name.
  - `GET /api/admin/screens/{id}/online` → `{since, days}`: when one screen was connected in the last 14 days, as minutes after midnight on the client's own clock.
  - Where the numbers come from: the player counts what is on screen and sends it once a minute to `POST /screen/{key}/shown`, body `{ago, shown: {"<content id>": [times, seconds]}}` → 204. `ago` is in seconds, because a TV's clock may be wrong. Without a connection it keeps the numbers for up to 3 days, until the TV is turned off. The screen's key is the only check. A preview counts nothing. The server notes the connected times itself; a silence of more than 3 minutes is a gap.
  - `PUT /api/admin/groups/{id}/logo`, `multipart/form-data` with the image in the `picture` field (JPEG, PNG or WebP, 5 MB or less) → the group (200). A new logo replaces the old one. `DELETE /api/admin/groups/{id}/logo` → the group (200), with no logo.
  - Looks with sections (`template` with 2 or 3 sections, see the templates list): one pick for each grid (`split_left`, `split_right`, and `split_third` for three), each a different section of this group, else 422. Picks beyond the look's count are ignored. Deleting a picked section sets its pick back to 0.
  - `GET /api/admin/groups/{id}/contents` → the group's promo slides, oldest first.
  - `POST /api/admin/groups/{id}/contents`, `multipart/form-data` → created. Same fields and rules as the Content API below.
  - `PUT /api/admin/contents/{id}`, `DELETE /api/admin/contents/{id}`: same as the Content API below.
- Sections (inside one screen group)
  - `GET /api/admin/groups/{id}/sections` → `[{id, group_id, name, content_count, created_at, updated_at}]`, oldest first. The same list is at `GET /api/v1/groups/{id}/sections` for the Content API.
  - `POST /api/admin/groups/{id}/sections` body `{name}` → created (201).
  - `PUT /api/admin/sections/{id}` body `{name}` → renamed. Its promos stay where they are.
  - `DELETE /api/admin/sections/{id}` → 204. Its promos go to no section (`section_id` 0). A screen that showed only this section shows all sections again.
  - Name 1–100 characters. Another client's section is "Not found".
  - A promo's `section_id` must be a section of the same group, or 0 for no section. Anything else → 400 "Pick a section of this group."
- Screens
  - `GET /api/admin/screens` → list
  - `POST /api/admin/screens` body `{name, template, width, height, group_id, slide_seconds, refresh_seconds, items_per_page}` → created, with a new `screen_key`
  - `GET|PUT|DELETE /api/admin/screens/{id}`
  - `POST /api/admin/screens/{id}/new-key` → screen with a new key. The old key stops working.
  - `PUT /api/admin/screens/{id}/shown-section` body `{section_id}` → screen. `0` shows every section of the screen's group; otherwise one of its sections. Moving a screen to another group resets this to 0. The screen's promo list (`GET /screen/<key>/promos`) gives only that section's promos.
  - `use_group_settings` (boolean): when true, the screen shows its group's `template`, `slide_seconds`, `refresh_seconds` and `items_per_page`. `own_settings` always holds the screen's own four values, kept while the switch is on, so turning it off brings them back. The four top-level values are the effective ones (what the screen shows).
  - Fields returned: `id, name, template, width, height, group_id, group_name, slide_seconds, refresh_seconds, items_per_page, screen_key, screen_path, content_count, created_at, updated_at`. `screen_path` is `/screen/<key>/`.
  - Limits: name 1–100 characters. width 320–7680, height 320–4320. slide_seconds 2–120. refresh_seconds 30–3600. items_per_page is one of 1, 2, 3, 4, 6, 8, 9, 12 (default 6). template is one of classic, bold, grid, hero, sale, banner, split. group_id must be one of this client's groups.
- Templates
  - `GET /api/admin/templates` → `[{id, name, sections, screen_count}]`. `sections` is how many sections of the group the look shows: 1 for `classic` (Classic), `bold` (Bold), `grid` (Grid), `hero` (Hero), `sale` (Sale) and `banner` (Banner); 2 for `split` (Two grids) and the six two-grid looks; 3 for the six three-grid looks.
- API tokens
  - `GET /api/admin/api-tokens` → `[{id, name, created_at, last_used_at}]`. Never the token value.
  - `POST /api/admin/api-tokens` body `{name}` → `{id, name, token, created_at}`. `token` is shown only in this response.
  - `DELETE /api/admin/api-tokens/{id}` → revoke (the token stops working).
- Billing and QR payments (the client's wallet; the price is always worked out on the server)
  - `POST /api/admin/payments/quote` body `{pack_id, pack_qty, months}` → `{storage_cost, screens, screens_cost, total}` in rupiah, at today's prices. Nothing is charged. 422 when the pack is gone or the prices are not set.
  - `POST /api/admin/payments` body `{pack_id, pack_qty, months}` (packs, or 1 to 12 months for every screen above the free ones, or both) → 201 with the new order, `status` `pending` and `qr_image`. If this client already has the same choice waiting, 200 with that same order. 422 when the client already has 5 orders waiting. 429 after 20 order attempts in an hour. 503 when online payment is not set up.
  - `GET /api/admin/payments/{id}` → the order. While it waits, the server asks Midtrans at most every 10 seconds. `status`: `pending` (waiting for the QR payment), `paid` (money is in the wallet, purchase not all made yet; `note` says why), `done` (paid and bought), `failed` (expired, cancelled, or could not start). A paid amount that does not match the order is set aside (`review`: the client is told not to pay again), nothing is credited, and a person must check.
  - A paid order is credited once. Its purchase is made in one transaction: all of it goes through, or none does. A refused purchase is retried every minute for 7 days after payment.
  - A background check asks Midtrans once a minute about orders waiting over a minute, least recently checked first (50 at a time). An order Midtrans has never seen is closed after 1 hour.
  - Screens: the oldest screens, up to the free number (the default free screens plus the client's bonus), stay on and are never charged. Every other screen needs a paid month: `POST /api/admin/billing/buy` body `{months}` pays for those screens only, at the price tier for their count. 422 when every screen is free. There is no screen limit. A screen that stops being free (the bonus is cut) stays on for one month at no charge (`grace_until`), then needs a paid month; renewal never charges it. A screen that becomes free gives back the unused part of what was paid for it to the wallet (ledger kind `refund`; `paid_from` and `paid_amount` on the screen keep what was paid).

### Online payment setup and reports (developer console, added 2026-12-23)

- `GET` and `PUT /api/console/payment-settings` body `{mode, sandbox_key, production_key}`: Midtrans mode `off`, `sandbox` (test, no real money) or `production` (live), and one server key for each side. Keys are stored encrypted and never sent back; a blank key keeps the saved one. `POST /api/console/payment-settings/test` checks the key of the current mode and charges nothing. Until something is saved here, `MIDTRANS_SERVER_KEY` and `MIDTRANS_PRODUCTION` apply. An order is always checked on the side it was opened on, also after the mode changes.
- A payment on the test side goes into the wallet as `test payment`, so it never counts as money in. It does turn on screens and storage, so test mode must not stay on for real clients.
- Credit added by hand is `credit` (the client paid) or `gift` (`gift: true`).
- A client that signs up is billed from the start: its free screens stay on, every other screen needs a paid month. Before 2026-12-23 sign-ups were not billed, so all their screens stayed on for nothing.
- `GET /api/console/reports/{name}`: `summary`, `calls`, `steps`, `clients`, `money`, `payments`. What each number means is in `backend/api/internal/store/reports.go`. Months and days are cut in Jakarta time.
- `POST /api/console/follow-ups` body `{client_id, reason, note}`: marks one line of the call list as done. The client stays off the list for that reason for 14 days.
- Low balance email: once an hour the server looks for active clients whose wallet cannot pay the charges of the next 4 days, and emails the owners (Indonesian and English), at most once in 3 days (`clients.low_balance_mail_at`). It needs the mail server and the dashboard address saved in the console.
- Recorded for the reports: one row a day in `daily_stats`, the `ref` of the sign-up link in `clients.source`, and `users.last_login_at`.

### Content API (client API token, header `Authorization: Bearer <api token>`)

The token is created and revoked in the client dashboard (API access). It works for one client only.

- Missing or unknown token → 401. Token of a turned-off client → 403 `{"error": "This client is turned off."}`.
- Screen or content of another client → 404 `{"error": "Not found"}`.
- `GET /api/v1/groups/{group_id}/contents` → list, oldest first.
- `POST /api/v1/groups/{group_id}/contents`, `multipart/form-data` → 201 with the content object.
  - Text fields: `kind` (optional: `promo` (default) or `banner`; set on create only); `section_id` (optional: a section of this group, or `0` for none); `name` (required, 1–100 characters; for a banner, the label); `promo_title` (optional, up to 200); `caption` (optional, up to 200; the text under a banner's label); `price` (required for a promo, 0 to 999999999.99); `old_price` (optional, same range); `currency` (optional, 3 capital letters, default `IDR`); `promo_start` and `promo_end` (optional `YYYY-MM-DDTHH:MM`, or `YYYY-MM-DD` for midnight; end not before start); `discount_percent` (optional, 0 to 100); `show_time` (optional, `true` or `false`, default `false`: the screen shows the time after the day); `time_zone` (optional: `Asia/Jakarta` (default), `Asia/Makassar` or `Asia/Jayapura`); `youtube_url` (optional: a YouTube video link starting with `https://`, promo only; the video plays in place of the picture; empty clears it; only its video ID is kept, 422 when the link is not a YouTube video); `banner_format` and `banner_position` (banner only: format `full`, `half` (default) or `strip` (a third of the screen); position `top` (default), `bottom`, `left`, `right` or `center`).
  - File field `picture` (required for a promo; leave out for a banner): `image/jpeg`, `image/png` or `image/webp`, up to 5 MB. The real file type is checked, not only the sent type.
  - Bad input → 400 `{"error": "..."}` naming the field.
- `PUT /api/v1/contents/{id}`, `multipart/form-data`: any field optional; only the sent fields change. A new `picture` replaces the old one. → 200 with the content object.
- `DELETE /api/v1/contents/{id}` → 204, no body.

Content object (used by the admin list and the Content API):
`{id, group_id, kind, section_id, name, promo_title, caption, price, old_price, currency, promo_start, promo_end, show_time, time_zone, discount_percent, banner_format, banner_position, youtube_id, created_at, updated_at}`
- `section_id` is the section the promo is in, or `0` for no section. Send it on create or update to move the promo. It is optional on create (default `0`).
- The admin and Content API replies have no picture path. A screen's promo list adds `picture`: the path `/screen/<key>/picture/<id>` on that screen's own address.
- `promo_start` and `promo_end` are `YYYY-MM-DDTHH:MM` or `null`. The start minute is included, the end minute is not. An end at `00:00` keeps that whole day.
- `show_days`, `show_from` and `show_until` are the weekly days and hours. A `show_until` before `show_from` is on the next day, and the day picked is the day it starts. All of these work for a promo and for a banner.
- `old_price` and `discount_percent` are numbers (0 when not set).

### Screen API (no login, the key in the address is the only access)

Every address below also works with `/station/` in place of `/screen/`. Screens set up before the rename still use those old links, so keep both.

- `GET /screen/{key}/` → the player page (HTML)
- `GET /screen/{key}/config` → `{name, template, width, height, slide_seconds, refresh_seconds, items_per_page, logo, news, accent, background, footer_text, logo_side, split, qr, event, youtube_sound}`. `logo` is the logo's path, or `""`. `news` is a list of items. `accent`, `background` and `footer_text` are a color as `#rrggbb`, or `""`. `logo_side` is `left` or `right`. `split` is the section ids of the look's grids, in grid order (two or three for a look with sections; the first two for the others). `qr` is the QR code as a picture (`data:image/png;base64,...`), or `""` when the group's QR code is off.
- `GET /screen/{key}/logo` → a short signed link to the group's logo (302). 404 when the group has no logo.
- `GET /screen/{key}/promos` → `{updated_at, next_change_in, promos: [...]}`. `next_change_in` is the number of seconds until a content may start or stop (at most until midnight); the player reads again then. Only contents that show at this minute are sent, on the client's own clock: inside `promo_start` and `promo_end`, on `show_days`, between `show_from` and `show_until`. Each item is a content, with `id, kind, name, promo_title, caption, price, old_price, currency, promo_start, promo_end, show_time, time_zone, discount_percent, banner_format, banner_position, youtube_id`, and `picture` (a path on the master) for a promo only. Banners are sent to every screen of the group, whatever section the screen shows. Order: `created_at`, then `id`. Dates are `YYYY-MM-DDTHH:MM` or `null`.
- `GET /screen/{key}/picture/{content_id}` → a short signed link to the stored picture (302). 404 unless the content belongs to this screen's group.
- Unknown key → 404 with no other detail.

### Dashboard

- Served by the Go server at `/admin/`. Any path under `/admin/` returns the dashboard page, so the browser can reload any screen.
- Pages: `/groups`, `/screens`, `/templates`, `/api-access`.

## Wallet, screens and banners (2026-12-24)

- **Wallet top-up:** `POST /api/admin/payments` with `{"top_up": rupiah}` alone, from 10.000 to 10.000.000. The paid amount goes into the wallet and buys nothing.
- **No month choice in the dashboard** (2026-12-25, owner): a client pays one month, for new quota or for screens that are off, and the wallet renews it. The server still takes 1 to 12 `months`.
- **Screen quota** (added 2026-12-25): a client can pay for screens before it makes them. `{screens: 1-1000}` buys one month, and the wallet renews it every month. It goes in `POST /api/admin/payments/quote`, `POST /api/admin/payments` (QR code) or `POST /api/admin/billing/buy` (wallet), alone or with `pack_id` and `pack_qty` in one payment (all of it is bought, or none), without months or a top-up. Screens that are off are paid first; the rest become places that no screen uses yet. A place is a row in `screens` without a group, so billing, renewal and refunds treat it as a screen, and it never shows as one. The next screens take the places. `GET /api/admin/billing` counts them in `screens` and gives them apart in `unused`. Unused places are renewed too; `DELETE /api/admin/billing/unused-screens` gives them up, with no money back. One QR payment is at most Rp 10.000.000.
- **One screen on one TV** (2026-12-25): the player sends `?tv=<browser>.<page>` with every request, and `open=1` when it starts. The first TV holds the screen (`tv_device`, `tv_tab`, `tv_held_at` on `screens`) and renews that with every request and ping. Another TV gets 409 `{reason: "device"}` and shows a page that sells one more screen (`showTaken` in `app.js`; its link, QR code and price come from `GET /screen/{key}/more` → `{url, qr, price}`, price 0 when none is saved or the client is not billed); it asks again every 20 seconds and starts when the first has been silent for 90 seconds. A reload in the same browser takes over at once, and the older page gets `reason: "tab"` at once: a page that starts tells the other pages of the browser (BroadcastChannel), and they ask the server again. A browser without that waits for the next ping. A new screen key lets the screen go. `?preview` holds nothing: it is marked as a preview and stops after 10 minutes.
- **Website popup** (2026-12-25): the public website offers the free screens in a window, 6 seconds after the page opens and once a week at most for each browser. The console turns it on or off (Settings, Website; `GET|PUT /api/console/site-popup` `{on}`), and the website reads `popup` in `GET /api/register/status`.
- **Months go to screens that are off first** (`buyTargets` in `store/billing.go`): a client who adds one screen pays for that one only. When every paid screen is on, the months are added to all of them. The price step still counts all paid screens.
- **A paid order never takes more than its paid amount** from the wallet. If prices or screens changed in between and it would cost more, nothing is bought and the money stays in the wallet.
- **Renewal:** once a minute, `RenewDue` charges one month for paid screens whose month has ended, when the wallet covers all of them. If not, they are off and it tries again every minute. A screen that was never paid for is not charged by itself.
- **Content source:** the dashboard form asks for one source: an uploaded file, a YouTube link, or (a banner only) text only. A promo needs a picture or a YouTube link; without a picture the screen falls back to YouTube's still picture. Each banner has its own content, so two banners can share the screen, for example the top half and the bottom half.
- **Banner media:** a banner may hold a picture, a video or a YouTube link, with or without a label. `remove_picture=true` takes the picture out. Videos in a banner play muted in a loop.
- **Preview:** the group page shows the real player in a dialog, on a chosen screen's address with `?preview=1`.
