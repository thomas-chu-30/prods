# Local UI development (source-only HMR)

This opt-in workflow serves Go-rendered pages through a loopback gateway and loads UI source from Vite. It does not replace the production embedded assets, release build configs, or authentication/CSRF handlers.

## Prerequisites

Use **Node.js 24** and **pnpm 10.28.1**, matching `.github/workflows/ci.yml` and `web/ui/package.json` (the package manager is pinned there). CI uses **Go 1.27.1**. These are source-verified configuration values, not versions observed on an executing machine.

From the repository root:

```sh
pnpm --dir web/ui install --frozen-lockfile
```

Do not run the production build as a watcher. `pnpm --dir web/ui dev` uses a separate serve-only Vite config and does not write `internal/webapp/static`.

## Start three terminals

Run every command from the repository root. Ports are fixed; stop conflicting processes rather than silently moving a service. Use a new private directory outside the checkout, never a production database. The examples below are POSIX shell commands.

### 1. Go application / fresh Installer

```sh
mkdir -p "$HOME/.local/share/prods-ui-hmr"
go run ./cmd/prods \
  -config "$HOME/.local/share/prods-ui-hmr/prods.ini" \
  -listen 127.0.0.1:8080 \
  -base-url http://127.0.0.1:8081 \
  -data-dir "$HOME/.local/share/prods-ui-hmr/data" \
  -backup-dir "$HOME/.local/share/prods-ui-hmr/backups"
```

An absent database enters Installer mode. The application persists its initial config at the explicit path. Open the console's one-time `/install?token=...` URL **after changing only its port from 8080 to 8081**, or open `http://127.0.0.1:8081/install` and enter the console token. Do not paste tokens into issues, screenshots, or logs. Completing installation stops Go; restart the same command for Normal mode.

The listen address and canonical base URL deliberately differ: Go listens on 8080, while Host/Origin checks expect the browser's 8081 origin. Do not browse the backend directly or change the canonical URL to 8080. Do not use `localhost` in place of `127.0.0.1`.

The flags above are resolved by `internal/hostconfig/config.go`, called from `cmd/prods/main.go`. Corresponding environment variables are `PRODS_CONFIG`, `PRODS_LISTEN`, `PRODS_BASE_URL`, `PRODS_DATA_DIR`, and `PRODS_BACKUP_DIR`. Explicit CLI values override environment/config values. Use an isolated shell without production `PRODS_*` credentials/settings.

For an **alternative isolated PoC database**, use a separate directory and explicitly opt in (never add this flag to an installed site's command):

```sh
mkdir -p "$HOME/.local/share/prods-ui-hmr-poc"
go run ./cmd/prods \
  -config "$HOME/.local/share/prods-ui-hmr-poc/prods.ini" \
  -listen 127.0.0.1:8080 \
  -base-url http://127.0.0.1:8081 \
  -data-dir "$HOME/.local/share/prods-ui-hmr-poc/data" \
  -backup-dir "$HOME/.local/share/prods-ui-hmr-poc/backups" \
  -poc-fixtures
```

Use the temporary PoC Admin token shown in the Go console at `/admin`. `-admin-token` / `PRODS_ADMIN_TOKEN` is optional and only valid for explicit PoC mode; do not commit a credential. Normal installed sites reject PoC credentials. Recovery/Maintenance modes continue to be chosen by the real application, not by the gateway; never corrupt a real database to exercise a screen.

### 2. Vite source server

```sh
pnpm --dir web/ui dev
```

Vite listens only on `127.0.0.1:5173`, with base `/__dev/`, strict port selection and HMR advertised through port 8081. Do not open Vite as the application.

### 3. Same-origin gateway

```sh
go run ./cmd/prods-dev
```

Open **http://127.0.0.1:8081**. `/__dev/*` (including WebSocket upgrades) goes to Vite; other requests go to Go. Go retains Host, Origin, cookies, CSRF tokens, response statuses and redirects. The gateway rejects non-loopback peers, unexpected Host, foreign Origin and cross-site fetches, and discards spoofed forwarding headers. Never expose any of these services through a tunnel, public bind, or shared reverse proxy.

## What updates

- Installer, Recovery and Maintenance: System TSX/CSS.
- Admin/login: Admin TSX/CSS.
- Public listing/RFQ islands: public TSX and CSS, retaining Go-rendered markup.
- Published Product HTML: public source CSS is added even when the generated page has no public stylesheet link.

The gateway maps the exact production module/stylesheet tags to source modules, adds an external React Refresh preamble before application modules, and permits only the loopback HMR WebSocket in the existing `connect-src 'self'` CSP directive. It does not add unsafe script exceptions. A serve-only adapter tracks React roots and unmounts them when an entry is disposed, clearing public expanded-row classes. Component refresh may preserve state; entry changes can cause a full reload. This is not a guarantee of state-preserving refresh for every edit.

All gateway responses use `Cache-Control: no-store`, including upstream immutable assets and unchanged HTML. Rewritten HTML loses stale validators. A 502 means an upstream is unavailable or HTML could not safely be rewritten (compressed or over 16 MiB). Go/template changes still require restarting Go; published server markup still requires the application's normal publication flow.

## Validation checklist — NOT RUN in this change

The authoring environment lacked terminal/Modal credentials. No execution results are claimed. Run locally before making the draft ready:

```sh
gofmt -w cmd/prods-dev/main.go cmd/prods-dev/main_test.go
go test ./cmd/prods-dev -count=1
go test ./... -count=1
go vet ./...
pnpm --dir web/ui typecheck
pnpm --dir web/ui test
pnpm --dir web/ui build
```

The build command above is a one-off release regression check and may regenerate embedded assets; inspect its diff, do not commit generated drift as part of the source-only HMR change. Browser checks are also **NOT RUN**: verify the preamble executes before React modules, HMR WebSocket connects through 8081, CSS/TSX edits update all three surfaces, no duplicate roots/portal controls remain after entry edits, valid same-origin CSRF requests work, and missing/invalid CSRF requests still fail in Go. Check Installer claim/completion and Normal-mode login with disposable data; exercise Recovery/Maintenance only with purpose-built disposable fixtures. Stop the three processes with Ctrl-C; the normal production command and embedded-asset behavior are unchanged.
