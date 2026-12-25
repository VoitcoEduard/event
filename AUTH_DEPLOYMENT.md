# Administrator authentication deployment

The production app uses Google sign-in. New Google identities are immediately active as **hosts** (Tier 1: Solo Games + single-game Quick Games). To unlock full multi-module **Pro Events** and global admin tools, a host submits an in-app escalation request at `/request-access`, which an **owner** reviews at `/admin/users`. Players still use event admission and projectors remain public.

## Privilege tiers

Accounts hold one of three global roles, ranked `owner > admin > host`:

- **Host** (default for all signed-in users) — unrestricted Solo Games and single-game Quick Games (`/games`): browse public templates, create/edit/duplicate/delete own private Quiz & Wrong Pictures templates, upload question images, and launch/host/control their own Quick Games (`kind='quick_game'`). Cannot access Pro Events (`kind='event'`), global library/screensavers/tracks, media deletion, or Solo Admin.
- **Admin** — full Pro Events (`/admin/events`: multi-module events, slides, screensavers, timers, teams, manual scoring, simple quiz + judge links, data library), global public templates, screensavers/tracks, media deletion, and Solo Admin (`/admin/solo`).
- **Owner** — full product access plus user/role management and the **Admin Access Requests** review queue at `/admin/users`. Owner promotion stays server-CLI-only (`./server auth promote-owner --user-id ID`); owners cannot be modified or disabled through the UI.

New Google sign-ups are created with `role='host'`, `status='active'`. Hosts can request Admin access via `/request-access`; owners approve or deny requests at `/admin/users` (approving promotes the user to `admin` immediately without requiring re-login). Role changes keep the user's sessions alive (every request re-checks the live role); disabling a user still revokes their sessions.

### Optional escalation webhook

Set `ACCESS_REQUEST_WEBHOOK_URL` to receive an asynchronous JSON `POST` notification (compatible with Discord, Slack, or custom webhooks) whenever a host submits a new Admin access request. In production, the URL must use `https://` and cannot target localhost, `.local`/`.internal` domains, or private/loopback IP ranges.

## Google configuration

1. In Google Cloud Console, create a project and configure the OAuth consent screen for the people who will administer the app. Request only `openid`, `email`, and `profile`. If the app is in Google's testing mode, add the administrators as test users.
2. Create a **Web application** OAuth client. Set the authorized redirect URI to `https://YOUR-HOST/auth/google/callback`. The scheme, hostname, and path must match `PUBLIC_BASE_URL` exactly.
3. Put the client ID and secret into Portainer environment variables or a server-managed secret file. Never commit them or place them in a Vite variable.
4. Deploy an image containing this authentication implementation. Its runtime must reach `accounts.google.com` over HTTPS and trust public CAs.

## Production Compose values

`docker-compose.asustor.yml` requires `APP_IMAGE`, `PUBLIC_BASE_URL`, `GOOGLE_CLIENT_ID`, and `GOOGLE_CLIENT_SECRET`. Set `POSTGRES_PASSWORD`, `APP_DB_PASSWORD`, and `DATABASE_URL` for your deployment; the application password in the URL must match `APP_DB_PASSWORD`. Keep production and staging databases and OAuth clients separate. The backend and Vue app are served from one public origin, including `/auth/*` and `/ws`.

PostgreSQL runs on the private Compose network without a published port. The application uses its own non-superuser database account.

The production container refuses to start with development authentication, missing Google credentials, or a non-HTTPS `PUBLIC_BASE_URL`.

## First owner and recovery

1. Sign in with the intended owner's Google account. It will show **Access pending**.
2. On the NAS, run `docker compose -f docker-compose.asustor.yml exec app ./server auth list-users`. Identify that account by its displayed email and user ID.
3. Run `docker compose -f docker-compose.asustor.yml exec app ./server auth promote-owner --user-id ID` with the exact ID. The operation is idempotent and records an audit event.
4. Sign out and sign in again. The owner can now approve accounts, disable them, and manage the host/admin role of regular users at `/admin/users`.

Only the server command can promote an owner. Keep console access and a production database backup available for owner recovery. Disabling a user revokes their sessions; open privileged WebSockets close within thirty seconds or on the next privileged message.

## Development on the NAS

`docker-compose.nas-dev.yml` runs the same bundled image with `AUTH_MODE=google` (like production). Set `DEV_IMAGE`, an HTTPS `DEV_PUBLIC_BASE_URL`, `DEV_GOOGLE_CLIENT_ID`, `DEV_GOOGLE_CLIENT_SECRET`, `DEV_POSTGRES_PASSWORD`, `DEV_APP_DB_PASSWORD`, and `DEV_DATABASE_URL`. Register `https://YOUR-DEV-HOST/auth/google/callback` on a separate Google OAuth client from production. It uses the separate `quiz_dev` database by default and binds port `8082` on the NAS. Promote the first owner with `docker compose -f docker-compose.nas-dev.yml exec app ./server auth list-users` and `docker compose -f docker-compose.nas-dev.yml exec app ./server auth promote-owner --user-id ID`.

Local `docker-compose.yml` uses the Vite server at `http://localhost:8081`. Set `DEV_ADMIN_PASSWORD`, `DEV_POSTGRES_PASSWORD`, `DEV_APP_DB_PASSWORD`, and `DEV_DATABASE_URL` in a local `.env`. Vite proxies API, authentication, and WebSocket requests to the Go backend to preserve same-origin cookies. The dev login form lets you pick the sign-in role (owner, admin, or host); dev accounts never appear in `/admin/users`.

## Release checks and rollback

Verify Google sign-in, pending approval, owner management, host versus admin route gating (a host can run a live quiz but gets `403` on content, library, and solo-admin routes), session logout, blocked legacy bearer tokens, admin WebSocket hosting, public player joining, and projector viewing in staging. Promote the tested image digest to production during a maintenance window. Retain a database backup and the previous authenticated release image. Roll back to that authenticated image if needed; the earlier fixed-token image would reopen the authentication bypass.
