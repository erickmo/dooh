# Promo Display

Shows promo slides on screens. It serves many clients. One master server holds each client's data connections and screens, and the two web apps. Each screen only talks to the master, and never sees the data source.

- **Developer console** (`frontend/console`, its own web address `tampilno-console.vernon.id`): creates clients, sets their sign-in, turns them on or off.
- **Client dashboard** (`frontend/dashboard`, its own web address `tampilno-dashboard.vernon.id`): a client manages its own data connections and screens.

Both apps use the ui2 design. One server runs both apps and picks the app by the web address used.

## Folders

- `backend/api/` — Go backend: sign-in, client API, developer API, screen API, screen player pages, picture route. Creates and updates its database tables on start.
- `frontend/console/` — React developer console, built from the ui2 design. Its build goes into `backend/api/web/console/`.
- `frontend/dashboard/` — React client dashboard, built from the ui2 design. Its build goes into `backend/api/web/admin/`.
- `frontend/app-android/` — Android screen app. Not started yet.
- `backend/api/web/player/` — screen player (plain JavaScript, three designs: Classic, Bold and Grid).
- `backend/api/web/site/` — public website (plain HTML and CSS). See `SITE_HOST` below.
- `docs/` — design notes and the visual design page.

## Run it on your computer

1. Start MariaDB and make a database and a user for it.
2. Build the two web apps:
   ```
   cd frontend/dashboard && npm install && npm run build
   cd ../console && npm install && npm run build
   ```
3. Start the server:
   ```
   cd backend/api
   export DATABASE_DSN="user:password@tcp(127.0.0.1:3306)/promo_display?parseTime=true"
   export DEVELOPER_EMAIL="you@example.com"
   export ADMIN_PASSWORD="at-least-8-characters"
   export APP_SECRET="at-least-32-random-characters"
   export CONSOLE_HOST="console.localtest.me"
   go run ./cmd/promodisplay
   ```
4. The first start creates the first developer. Its email is `DEVELOPER_EMAIL` and its password is `ADMIN_PASSWORD`. After that, these two settings are not used to sign in.
5. Open the console at `CONSOLE_HOST` (port 8080) and sign in as the developer. Add a client and give it a sign-in email and password.
6. Open the dashboard at any other web address and sign in as the client. Add a data connection (ERPNext address, key and secret). Test it.
7. Add a screen. Copy its screen link and open it in the screen's browser.

Optional settings: `LISTEN_ADDR` (default `:8080`), `CACHE_TTL` (default `5m`). `CONSOLE_HOST` is the web address of the developer console. Leave it empty and the console is not served. `SITE_HOST` is the web address of the public website, for example `example.com`; leave it empty and the website shows only under `/site/`. `TRUST_PROXY=true` when a proxy sits in front of the server, so the sign-in limit counts each real visitor instead of the proxy.

## Sign-in

- Each client has one sign-in: an email and a password. Developers create clients and set their passwords. There is no public sign-up.
- Passwords are stored scrambled. Ten wrong tries in ten minutes from one address blocks that address for the ten minutes.
- A client changes its own password in the dashboard, and a developer changes theirs in the console: account menu, Change password. The current password comes first. Other devices are signed out.
- Both can also sign in with a fingerprint, face or screen lock (passkeys): account menu, Fingerprint sign-in, on the device itself. It needs https. A new password or email removes all of them.
- A turned-off client cannot sign in. Its screens show the waiting message.
- When `CONSOLE_HOST` is set, the console address only lets developers in, and every other address only lets clients in. A sign-in from the wrong address is refused, with a message that says which address to use. With `CONSOLE_HOST` empty, this check is off.

## Going live

Addresses: `tampilno-console.vernon.id` (developer console) and `tampilno-dashboard.vernon.id` (client dashboard).

1. Add a DNS record for each address that points to the server.
2. Get an https certificate for both addresses, and make sure the server answers on them.
3. On the server, set the settings from "Run it on your computer", with these changes:
   - `CONSOLE_HOST=tampilno-console.vernon.id`
   - `TRUST_PROXY=true` only if a gateway sits in front of the server
   - Use real values for `DATABASE_DSN`, `DEVELOPER_EMAIL`, `ADMIN_PASSWORD` and `APP_SECRET`. Keep them out of the code and out of chat.
4. Start the server. Check that the console address shows the developer console, and the dashboard address shows the client dashboard.
5. Sign in as the developer on the console address. Set up the Test client sign-in and check it on the dashboard address.

## Tests

```
cd backend/api
go test ./...
TEST_DATABASE_DSN="user:password@tcp(127.0.0.1:3306)/promo_display_test?parseTime=true" go test ./...
```

## Adding things later

- **A new design**: add a function to `designs` in `backend/api/web/player/app.js`, add its id and name to `designs` in `backend/api/internal/server/server.go`, and add its CSS to `backend/api/web/player/app.css`. A design gets the promos for one slide as a list. Grid gets a page of promos; the number per page is set per screen.
- **A new data source**: add a file in `backend/api/internal/source/` that gives the common promo format, and add one case in `source.New`.

## Notes

- `APP_SECRET` encrypts the saved API keys. If it changes, the saved keys cannot be read, and each connection must be given its key again.
- A screen's link is its key. Making a new key stops the old link working.
- Existing data from before clients existed belongs to a client named "Test client".
- Only ERPNext works for now.
