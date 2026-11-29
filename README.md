# Oja

An open-source business suite for small and growing companies. CRM, Books, Projects, Desk and People share one login, one customer list and one ledger. You can self-host the whole thing with a single command.

Built with Go, PostgreSQL and Next.js.

**Live demo:** https://oja-sigma.vercel.app. Choose *Explore the demo company*. The free API sleeps when idle, so the first load can take about 30 seconds. The demo resets every night at 03:00 WAT.

![Home dashboard](docs/screenshots/home.png)

## What's inside

| App | What it does |
| --- | --- |
| **CRM** | Companies and contacts, a drag-and-drop deals pipeline with editable stages, and calls, meetings, tasks and notes with due dates |
| **Books** | Items, quotes, invoices and part payments, expenses, VAT, and a double-entry ledger with profit and loss, a balance sheet and receivables aging |
| **Projects** | Projects linked to customers and deals, a task board, comments, and billable time tracking |
| **Desk** | Support tickets from email, phone, WhatsApp, web or walk-ins, with first-reply and resolution SLAs per priority and internal notes |
| **People** | Staff directory with reporting lines, leave requests with approvals and annual balances, and daily check-in and check-out |
| **Platform** | Organisations, owner, admin and member roles, and an audit log of every change |

The apps share their records. A deal becomes a quote, then an invoice, then a project. Opening a company shows its deals, invoices, quotes, tickets and activity in one place.

| | |
| --- | --- |
| ![Pipeline](docs/screenshots/pipeline.png) | ![Invoice](docs/screenshots/invoice.png) |
| ![Project board](docs/screenshots/project.png) | ![Ticket](docs/screenshots/ticket.png) |
| ![Reports](docs/screenshots/reports.png) | ![People](docs/screenshots/people.png) |

## Run it

```sh
docker compose up --build
```

Open `http://localhost:3000`. With `DEMO_MODE=true` (the default in compose), Oja creates a demo company, Adeyemi Solar & Power Ltd, a Lagos solar installer. It comes with six months of deals, invoices, payments, expenses, projects, support tickets and staff. On the sign-in page, choose **Explore the demo company**, or sign in with `demo@oja.dev` / `oja-demo-2026`.

| Service | Port | Image |
| --- | --- | --- |
| `web` (Next.js) | 3000 | about 300 MB |
| `server` (Go API) | 8080 | about 24 MB, distroless |
| `db` (PostgreSQL 18) | internal | |

## How Books stays correct

Every money movement posts a balanced journal entry to a double-entry ledger, and every report is read from that ledger.

| Event | Debit | Credit |
| --- | --- | --- |
| Invoice sent | Accounts receivable (total) | Sales (subtotal), VAT payable (tax) |
| Payment recorded | Bank or cash | Accounts receivable |
| Expense recorded | Expense category | Bank or cash |
| Invoice voided, payment or expense removed | Reversing entry | Reversing entry |

Amounts are integers in the smallest currency unit (kobo for NGN), so nothing is lost to floating point. The rules are enforced in the API:
- sent invoices can't be edited;
- payments can't exceed the balance;
- paid invoices can't be voided;
- receivables can't be used as a bank account.

The integration tests build the whole demo company through the HTTP API, then check three things:
- debits equal credits;
- the balance sheet balances;
- the receivables account matches the sum of open invoice balances.

## Desk SLAs

Each priority has a first-reply target and a resolution target, which you can edit in Settings. Tickets count down to their next target and are flagged when they pass it. A reply to the customer stops the first-reply clock and an internal note doesn't. A new customer message reopens the ticket. Changing a ticket's priority recalculates its targets from when it was opened.

## Multi-tenancy and roles

Every row belongs to an organisation. Every request is scoped through `/api/orgs/{orgID}/...` after a membership check. References between records, like a deal's company or an invoice's contact, are checked against the same organisation, so an ID from another tenant is rejected.

| Role | Can |
| --- | --- |
| Member | Work in every app, request leave, check in |
| Admin | Also manage settings, team, pipeline stages, chart of accounts, SLAs, employees and leave approvals, and see salaries and the audit log |
| Owner | Also promote admins and owners. An organisation always keeps at least one owner |

## Architecture

```
web (Next.js 16, React 19, Tailwind 4)
  └─ /api/* proxied at runtime ──► server (Go 1.27, chi, pgx)
                                     ├─ platform: auth (argon2id, cookie sessions), orgs, roles, audit
                                     ├─ crm · books · projects · desk · people
                                     └─ embedded SQL migrations, advisory-locked
                                         └─► PostgreSQL 18
```

The Go server is a modular monolith. Each app is its own package with its own handlers and SQL, and they share only the platform packages. Queries are hand-written SQL through pgx, and every write runs in a transaction alongside its audit event.

## Development

You only need Docker. Go and Node are optional.

```sh
docker run -d --name oja-testdb -e POSTGRES_USER=oja -e POSTGRES_PASSWORD=oja -e POSTGRES_DB=oja -p 5432:5432 postgres:18-alpine
cd server && OJA_TEST_DATABASE_URL=postgres://oja:oja@localhost:5432/oja?sslmode=disable go test -p 1 ./...
cd web && npm ci && API_URL=http://localhost:8080 npm run dev
```

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://oja:oja@localhost:5432/oja?sslmode=disable` | PostgreSQL connection |
| `ADDR` | `:8080` | API listen address |
| `ALLOW_SIGNUP` | `true` | Allow new organisations to sign up |
| `DEMO_MODE` | `false` | Create the demo company on start |
| `COOKIE_SECURE` | `false` | Set `true` behind HTTPS |
| `DEMO_RESET_TOKEN` | unset | With `DEMO_MODE`, enables `POST /api/demo/reset` (Bearer token), which wipes all data and reseeds the demo. The `demo-reset` workflow calls it nightly |
| `API_URL` (web) | `http://localhost:8080` | Where the web app reaches the API |

CI runs gofmt, go vet and the Go tests against a real PostgreSQL. It also type-checks, lints and builds the web app on every push.

## License

MIT
