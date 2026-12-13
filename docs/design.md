# Promo Display: Design (approved)

Approved by the owner on 2026-12-12. The screens, the three designs (Classic, Bold, Grid) and the admin page are built to this doc.

## What it is

Screens that show promo slides: picture, name, price, promo dates, promo scheme.
Each screen is a **station**. One **master** server manages all stations, all data
connections (ERPNext now, more later) and all designs.

## The main rule

Stations only talk to the master. A station never knows where the data comes from.
A station never holds a data source key or password.

## Parts

1. **Master server**
   - **Data connections**: name, type (ERPNext for now), address, key and secret, settings (price list, company). Keys stay on the master. The admin page shows them masked.
   - **Stations**: name, design, screen width and height, data connection, settings (slide seconds, refresh seconds), station key.
   - **Admin page**: password protected. Manage connections, stations and designs. A "test connection" button.
   - **Station API**: gives each station its settings, its promo list and its pictures.
   - **Picture route**: the master fetches pictures from the source and serves them. Stations never get the source address.
2. **Connectors**: one file per data source. Each one turns that source's data into the common promo format. ERPNext comes first.
3. **Designs**: one file per design. Takes the common promo format and the screen size, and draws the slides. Each design also sets its own animation. New design = new file.
4. **Station page**: opens in the screen's browser with the station key in the address. Reads its settings and promos, shows slides, refreshes itself.

## Common promo format

`id, name, picture, price, old_price, currency, promo_title, promo_start, promo_end, discount_percent`

`picture` is a master address (for example `/station/<key>/picture/<promoId>`), never the source address.

## Station API (only its own key, no admin login)

- `GET /station/<key>/config`: name, design, width, height, slide_seconds, refresh_seconds, items_per_page
- `GET /station/<key>/promos`: list of promos in the common format
- `GET /station/<key>/picture/<promoId>`: the master looks up the source picture for that promo from its own data. It never fetches an address sent by the station, so no open proxy.

## Admin API (admin password)

- Connections: list, create, edit, delete, test
- Stations: list, create, edit, delete. Shows the station key and the screen link.
- Designs: list (read from the design files)

## Data flow

Screen → master (station key) → master cache (per connection, refreshed on a timer) → connector → ERPNext.
The cache stops many screens from hitting the ERP server at the same time.

## Stack (chosen by you)

- **MariaDB** holds connections, stations and settings.
- **Go** backend (standard library HTTP, one database driver). Serves the API, the station pages and the dashboard files.
- **React** dashboard, built from the ui2 desktop template (`Vernon-ui-dashboard-1/ui2/desktop`): same components, same tokens, same list and detail patterns.
- **Station page**: plain JavaScript served by the Go server (no React), so a cheap screen box stays light.
- API secrets are encrypted in the database. The encryption key comes from an environment variable.

## Approaches

- **A. Master fetches, stations ask only the master (chosen, your direction).** Keys in one place. Stations stay simple. A new data source needs no change on stations. Cost: if the master is down, screens get no new data.
- **B. Each station calls ERPNext itself (rejected).** Keys on every screen. Every station must know every source.
- **C. Master pushes to stations (not now).** More work. Can come later.

## Non-goals (version 1)

- User accounts with roles
- Video slides
- Offline mode when the master is down
- Hosting setup
- Showing promos at set times of day
- Any data source other than ERPNext

## My calls (change any of them)

- **Audience**: shoppers in a store. Big picture, big price.
- **Grid design**: one page of promos per slide. The number per page is set per screen (1, 2, 3, 4, 6, 8, 9 or 12). Rows and columns follow the screen shape; a last page with fewer promos fills only the cells it needs.
- **Screen size**: each screen has its own width and height. Presets: 1920×1080 (wide) and 1080×1920 (tall). The design scales to fit.
- **Promo source**: ERPNext Pricing Rule (title, dates, discount %). Price from Item Price. Promo price = price × (1 − discount %).
  - To check when building: which items each Pricing Rule covers.
- **Station key**: random. Shown in the admin page. Can be made new again.
- **Picture cache**: none in version 1. Shortcut: fetch on each request. Upgrade to a disk cache when many screens use it.
- **Data cache**: 5 minutes by default, per connection.
- **Animation**: products slide one after another, each shown for the screen's slide time (default 5 seconds). Classic slides in from the right. Bold slides up from the bottom. The picture slowly zooms out, and the text rises in. A progress bar shows time left. A screen can turn animation off when the reduce-motion setting is on.

## Open for later

- Real ERPNext address and key. The test server data looks like test data (for example "_Test Extra Item").
- Where the master runs (your server).
- User accounts and roles.

## Version 2: many clients (built)

Status: built on 2026-12-12. Server tests and browser checks pass. Sign-in from the wrong address is refused (added 2026-12-12). Not yet live on the real server: DNS, certificates and the first start are still to be done (to-dos 8u69bcmivf, 8ugo9j2ck7, 8uqjfkcrgq). Addresses: `dooh-console.vernon.id` and `dooh-dashboard.vernon.id`. Steps are in README.md under "Going live".

The app becomes a service for many clients. Each client manages its own screens and data connections. The developer manages all clients in a separate console.

**Who uses what**
- **Developer (`frontend/console`, own subdomain `dooh-console.vernon.id`):** creates clients, sees the list of clients, resets a client's password, and turns a client on or off.
- **Client (`frontend/dashboard`, own subdomain `dooh-dashboard.vernon.id`):** signs in with email and password. Adds its own data connections and screens. Sees only its own.
- **Both apps use the ui2 design.**
- **Screens:** no change. Each screen still opens with its own secret link on the dashboard subdomain, and the screen never knows which client owns it.

**Decisions (say go, or change any of them)**
1. Developers create client accounts. No public sign-up.
2. One login per client for now. More users per client come later.
3. No billing and no limit on screens.
4. The developer sets a client's password. Clients can also change their own password, after typing the current one.
5. Existing test data moves to a first client named "Test client".
6. The console and the client dashboard each get their own subdomain. Both use the ui2 design. Names: `dooh-console.vernon.id` and `dooh-dashboard.vernon.id`.

**Rules**
- Every connection and screen belongs to one client. Asking for another client's item returns "Not found", so nothing leaks.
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
- Developer only: `GET` and `POST /api/console/clients`. `GET`, `PUT` (name, on or off) and `POST /api/console/clients/{id}/reset-password` (sets the sign-in email and a new password; creates the sign-in if the client has none).
- Client: the existing `/api/admin/...` routes, now limited to the client's own connections and screens. The old `/api/admin/login` is replaced by `POST /api/login`.
- A connection or screen from another client is "Not found". A screen of a turned-off client returns a "turned off" answer, and its screen shows the waiting message.

## API contract (version 1)

Note: version 2 (above) changes the sign-in: `POST /api/admin/login` with a password is replaced by `POST /api/login` with an email and password.

All errors return JSON `{"error": "message"}` with a fitting status (400, 401, 404, 409, 422, 502).

### Admin API (`/api/admin/...`, header `Authorization: Bearer <token>`)

- `POST /api/admin/login` body `{password}` → `{token, expires_at}`. Token lasts 12 hours. Wrong password → 401.
- Connections
  - `GET /api/admin/connections` → list
  - `POST /api/admin/connections` body `{name, type, base_url, api_key, api_secret, price_list, company}` → created
  - `GET|PUT|DELETE /api/admin/connections/{id}`. On PUT, an empty `api_key` or `api_secret` keeps the saved value. Delete returns 409 if a station uses it.
  - `POST /api/admin/connections/{id}/test` → `{ok, promo_count}` or 502 with the reason
  - Fields returned: `id, name, type, base_url, price_list, company, has_key, created_at, updated_at`. Secrets are never returned.
  - Type: only `erpnext` in version 1.
- Stations
  - `GET /api/admin/stations` → list
  - `POST /api/admin/stations` body `{name, design, width, height, connection_id, slide_seconds, refresh_seconds, items_per_page}` → created, with a new `station_key`
  - `GET|PUT|DELETE /api/admin/stations/{id}`
  - `POST /api/admin/stations/{id}/new-key` → station with a new key. The old key stops working.
  - Fields returned: `id, name, design, width, height, connection_id, connection_name, slide_seconds, refresh_seconds, items_per_page, station_key, screen_path, created_at, updated_at`. `screen_path` is `/station/<key>/`.
  - Limits: name 1–100 characters. width 320–7680, height 320–4320. slide_seconds 2–120. refresh_seconds 30–3600. items_per_page is one of 1, 2, 3, 4, 6, 8, 9, 12 (default 6).
- `GET /api/admin/designs` → `[{id, name, station_count}]`. Version 1 has `classic`, `bold` and `grid`.

### Station API (no login, the key in the address is the only access)

- `GET /station/{key}/` → the player page (HTML)
- `GET /station/{key}/config` → `{name, design, width, height, slide_seconds, refresh_seconds, items_per_page}`
- `GET /station/{key}/promos` → `{updated_at, promos: [...]}`. Each promo has `id, name, picture, price, old_price, currency, promo_title, promo_start, promo_end, discount_percent`. `picture` is a path on the master. Dates are `YYYY-MM-DD` or `null`.
- `GET /station/{key}/picture/{promo_id}` → the picture bytes. The master fetches it from the source. Only promos that belong to this station can be fetched.
- Unknown key → 404 with no other detail.

### Dashboard

- Served by the Go server at `/admin/`. Any path under `/admin/` returns the dashboard page, so the browser can reload any screen.

### ERPNext rules (version 1)

- Promo = one active selling Pricing Rule (`disable = 0`, `selling = 1`, valid today) × one item in that rule, where the item has a price in the connection's price list.
- Promo price: `Discount Percentage` → price × (1 − discount %). `Discount Amount` → price − amount. `Rate` → the rule's rate.
- `promo_title` = rule title. Dates come from the rule. Picture = the item's `image`.
- Limit: first 50 active rules per refresh. Shortcut: one request per rule to read its items. Upgrade later with a batch query if the server allows it.
