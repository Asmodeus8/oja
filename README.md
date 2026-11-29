# Oja

An open-source business suite for small and growing companies: CRM, Books, Projects, Desk and People under one login. Self-host it with one command.

Built with Go and PostgreSQL, with a Next.js web app.

## Status

| App | API | Web |
| --- | --- | --- |
| Platform: accounts, organisations, roles, audit log | ✅ | ⏳ |
| CRM: companies, contacts, deals pipeline, activities | ✅ | ⏳ |
| Books: quotes, invoices, payments, expenses, double-entry ledger, reports | ✅ | ⏳ |
| Projects | ⏳ | ⏳ |
| Desk | ⏳ | ⏳ |
| People | ⏳ | ⏳ |

## Run it

```sh
docker compose up --build
```

The API listens on `http://localhost:8080`. With `DEMO_MODE=true` (the default in compose) it creates a demo company, Adeyemi Solar & Power Ltd, with six months of deals, invoices, payments and expenses.

Demo sign-in: `demo@oja.dev` / `oja-demo-2026`

## How Books stays correct

Every money movement posts a balanced journal entry to a double-entry ledger, and every report is read from that ledger.

| Event | Debit | Credit |
| --- | --- | --- |
| Invoice sent | Accounts receivable (total) | Sales (subtotal), VAT payable (tax) |
| Payment recorded | Bank or cash | Accounts receivable |
| Expense recorded | Expense category | Bank or cash |
| Invoice voided, payment or expense removed | Reversing entry | Reversing entry |

Amounts are stored as integers in the smallest currency unit (kobo for NGN), so nothing is lost to floating point. Sent invoices can't be edited, payments can't exceed the balance, and paid invoices can't be voided. The integration tests seed the whole demo company through the API and then check that debits equal credits, that the balance sheet balances, and that the receivables account equals the sum of open invoice balances.

## Multi-tenancy and roles

Every row belongs to an organisation, and every request is scoped to one through `/api/orgs/{orgID}/...` after the membership check. References to other records (a deal's company, an invoice's contact) are checked against the same organisation, so an ID from another tenant is rejected. Roles are `owner`, `admin` and `member`. Admins manage settings, people, pipeline stages and the chart of accounts, and can read the audit log, which records every change.

## Development

Go 1.27 and Docker are the only requirements.

```sh
cd server
docker run -d --name oja-testdb -e POSTGRES_USER=oja -e POSTGRES_PASSWORD=oja -e POSTGRES_DB=oja -p 5432:5432 postgres:18-alpine
OJA_TEST_DATABASE_URL=postgres://oja:oja@localhost:5432/oja?sslmode=disable go test -p 1 ./...
```

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://oja:oja@localhost:5432/oja?sslmode=disable` | PostgreSQL connection |
| `ADDR` | `:8080` | Listen address |
| `ALLOW_SIGNUP` | `true` | Allow new organisations to sign up |
| `DEMO_MODE` | `false` | Create the demo company on start |
| `COOKIE_SECURE` | `false` | Set `true` behind HTTPS |

## License

MIT
