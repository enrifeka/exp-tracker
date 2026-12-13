# AGENTS.md

Guide for coding agents (Claude Code, Codex, Cursor, …) working on **Shpenzimet**, a personal
expense tracker: Go + SQLite backend, React single-page app, and later a mobile client.

## Language

- Everything a user sees (UI text, API error messages, CLI output, README) is in **Albanian**.
  Keep it that way, and match the existing wording ("Shto shpenzim", "Kategoritë", …).
- Code, identifiers, comments, and commit messages are in English.

## Layout

```
main.go                 CLI: serve (default) | import | user …
frontend/               React SPA (Vite), built into frontend/dist and embedded in the binary
  embed.go              //go:embed all:dist → frontend.App()
  src/api/client.js     API client, no DOM/React deps (reusable from React Native)
  src/lib/format.js     amount/date formatting, pure functions (reusable from mobile)
  src/pages/            one component per screen (lazy-loaded)
  src/components/       AppLayout, FilterBar, ExpenseEditor (add/edit modal), StatCard, …
  src/theme.js          Mantine theme + category/chart colors
  src/queries.js        TanStack Query hooks and refreshData()
internal/api/           JSON API /api/v1 + serves the SPA (default UI)
internal/web/           classic server-rendered UI (html/template), run with -ui classic
internal/store/         SQLite: migrations and all queries; every rule and validation lives here
internal/money/         amount parsing/formatting in integer cents, date parsing
internal/importer/      CSV parsing (Albanian/English headers, Monefy exports)
```

## Commands

```sh
cd frontend && npm install && npm run build   # needed before go build/test: dist/ is embedded
go test ./...
go run .                                     # http://127.0.0.1:8080, React UI + /api/v1
go run . -ui classic                         # the old HTML UI
cd frontend && npm run dev                   # Vite on :5173, proxies /api → :8080 (run go run . too)
```

Docker: `docker compose up -d --build` (multi-stage `Dockerfile`: node → go → alpine, non-root,
DB in the `/data` volume, bound to `./data`). `frontend/dist/` is git-ignored; Docker builds it.

After changing anything under `frontend/src`, run `npm run build` so the Go binary embeds the new
version. `go build` fails if `frontend/dist` does not exist.

## Rules

- **Business logic lives in `internal/store`** (validation, ownership checks, rate snapshots).
  `internal/api` and `internal/web` are thin adapters; don't duplicate rules in handlers or in React.
- **Every query is scoped to the user.** Categories and expenses belong to one user (`user_id`);
  currencies and rates are shared. New queries must take a `userID` and filter by it. Tests check
  that one user can't read, edit, or delete another user's data. Keep them passing.
- **Money is integer cents** (`amount_cents`). Never use floats for amounts. Each expense stores
  `rate_to_all` at creation time; reports convert with that rate, not the current one.
- **Schema changes**: append a new entry to `migrations` in `internal/store/db.go`. Never edit
  an existing entry (it records `PRAGMA user_version`).
- **Import is all-or-nothing**: any bad row → nothing is inserted, all errors are listed.

## API (`/api/v1`): designed for web and mobile

- JSON in and out. Errors are `{"error": "mesazh shqip"}` with status 401/404/409/415/422.
- Auth has two modes on the same `sessions` table:
  - Browser: `POST /api/v1/login` sets an HttpOnly `sid` cookie. The token is never visible to JS.
  - Mobile/native: send `"issueToken": true` to login/register/reset, store `session.token`
    securely, and send `Authorization: Bearer <token>`. `POST /api/v1/logout` ends that session.
- Responses carry raw values (cents, `YYYY-MM-DD`, IDs). Clients format them (`src/lib/format.js`).
- `GET /api/v1/config` gives signup flag, min password length, and the date presets, so all
  clients show the same quick ranges.
- Writes must be JSON (`Content-Type: application/json`), except `POST /api/v1/import` (multipart).
  This, `SameSite=Lax`, and the Origin check in `sameOrigin` are the CSRF protection.
- **Breaking changes go to `/api/v2`.** Installed mobile apps can't be updated instantly. Adding
  fields is fine; renaming/removing fields or changing their meaning is not.
- New endpoints need a test in `internal/api/api_test.go` (with a browser and a mobile client).

Endpoints: `config`, `login`, `register`, `reset` (GET check / POST set), `me`, `logout`,
`account/password`, `dashboard`, `expenses` (+ `/{id}` GET/PUT/DELETE), `categories`
(+ `/{id}` PUT/DELETE), `currencies` (PUT upsert, `/{code}` DELETE), `import`.

## Frontend conventions

- Stack: **Mantine 9** (`@mantine/core`, `dates`, `charts` on Recharts, `notifications`, `modals`,
  `dropzone`), Tabler icons, **TanStack Query**, React Router. Inter is bundled locally (no CDN).
  Before using a Mantine API you're unsure about, check its `.d.ts` in `node_modules/@mantine/*`:
  v9 differs from older docs (e.g. date values are `YYYY-MM-DD` strings, the same as the API).
- Use Mantine components and theme tokens; don't add another CSS framework. Global CSS is minimal
  (`src/global.css`). Colors: `primaryColor` teal; light/dark/auto via `useMantineColorScheme`.
- Server data goes through hooks in `src/queries.js`. After any write call `refreshData()`.
  Feedback: `notifyOk` / `notifyError` (`src/notify.js`); destructive actions use
  `modals.openConfirmModal`.
- Add/edit expense is a global modal: `useExpenseEditor().openNew()` / `.openEdit(id)`, shortcut `N`.
- Filters live in the URL query (`q`, `category`, `currency`, `from`, `to`, `by`, `page`). Use
  `useFilter()` (`filter`, `update(changes)`, `active`) and `toQuery()` from `src/hooks.js`.
- Mobile matters: check pages at 375px. Lists switch to cards below `48em`; filters collapse.
- Numbers: never `toLocaleString` (browsers lack Albanian data); use `src/lib/format.js`
  (`formatAmount`, `formatAll`, `formatInt`, `formatDate`, …).
- Keep `src/api/` and `src/lib/` free of DOM and React imports, so the mobile app can reuse them.

## Data and privacy

- `expenses.db*` and `*.csv` are the owner's real financial data. Don't modify, commit, upload,
  or print their contents. For manual testing, use a copy or a fresh DB (`-db /tmp/x.db`) with a
  test user (`go run . user -db /tmp/x.db add test@example.test`).
- Re-importing the same file duplicates expenses.
