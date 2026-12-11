# ESSP — External Service Simulation Platform

A multi-tenant platform for simulating third-party e-commerce services — payments, shipping, tax, customs, compliance, currency, notifications and identity — so integrations can be developed and tested against deterministic, scenario-driven responses instead of live providers.

ESSP ships as a Go API plus a Next.js admin console.

---

## Repository layout

```
.
├── Backend/essp/          # Go API, worker, migrations and platform docs
├── Frontend/essp-admin/   # Next.js admin dashboard
└── docker-compose.yml     # (in Backend/essp) full local stack
```

### Backend (`Backend/essp`)

- **Language:** Go (see `go.mod`)
- **HTTP:** chi router
- **Database:** PostgreSQL with `pgx`, row-level security (RLS) per tenant
- **Cache / queue:** Redis
- **Migrations:** goose (`postgres` driver)
- **Docs:** Swagger UI at `/swagger/index.html`

Module structure:

| Path | Purpose |
|---|---|
| `internal/modules/*` | Domain modules: payment, shipping, tax, customs, compliance, currency, notification, identity |
| `internal/core/*` | Shared primitives: scenario engine, provider abstraction, state, webhooks, faults, responses |
| `internal/platform/*` | Platform concerns: tenants, environments, auth, admin, async jobs, middleware |
| `internal/infrastructure/*` | Config, database, cache, logging, persistence |
| `internal/api/*` | HTTP handlers, unified API and provider-compatibility layers |
| `migrations/` | Goose SQL migrations |
| `cmd/api` | API server entrypoint |
| `cmd/worker` | Async worker entrypoint |
| `cmd/*` | Operational utilities (admin reset, RLS checks, migration helpers) |

### Frontend (`Frontend/essp-admin`)

- **Framework:** Next.js (App Router)
- **UI:** Tailwind CSS v4, Base UI primitives, shadcn-style components
- **Icons:** lucide-react
- **Auth:** admin token stored in `localStorage`, React context

Pages: dashboard overview, tenants, environments, API keys, provider configs, scenarios, webhooks, transactions, audit logs, admin users.

---

## Getting started

### Prerequisites

- Go 1.26+
- Node.js 20+
- PostgreSQL 16+
- Redis 7+ (optional for some flows)
- goose (for migrations)

### 1. Configure the backend

```bash
cd Backend/essp
cp .env.example .env      # fill in your database/redis values
```

Configuration is read from `configs/config.yaml`, then overridden by `ESSP_*` environment variables:

| Variable | Description |
|---|---|
| `ESSP_DB_HOST` / `ESSP_DB_PORT` | PostgreSQL host and port |
| `ESSP_DB_USER` / `ESSP_DB_PASSWORD` / `ESSP_DB_NAME` | PostgreSQL credentials |
| `ESSP_REDIS_HOST` / `ESSP_REDIS_PORT` / `ESSP_REDIS_PASSWORD` | Redis connection |
| `ESSP_LOG_LEVEL` | `debug`, `info`, `warn`, `error` |
| `ESSP_PORT` | API listen port (default `8080`) |
| `ESSP_ADMIN_TOKEN` | Override for the bootstrap admin token |

> **Note:** `.env` is not loaded automatically — export the variables (or use your shell/IDE run config) before starting the process.

### 2. Run migrations

```bash
cd Backend/essp
goose -dir migrations postgres "postgres://USER:PASSWORD@HOST:5432/essp?sslmode=disable" up
```

### 3. Start the API

```bash
cd Backend/essp
go run ./cmd/api
# or: go build -o essp-api.exe ./cmd/api && ./essp-api.exe
```

- API: http://localhost:8080
- Health: `GET /health` → `{"status":"ok","service":"essp-api"}`
- Readiness: `GET /ready`
- Swagger: http://localhost:8080/swagger/index.html

### 4. Start the admin dashboard

```bash
cd Frontend/essp-admin
npm install
npm run dev
```

- Dashboard: http://localhost:3000

Set the API URL in `Frontend/essp-admin/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### Docker Compose

`Backend/essp/docker-compose.yml` brings up PostgreSQL, Redis, the API, a one-shot migration container and the dashboard:

```bash
cd Backend/essp
docker compose up --build
```

---

## Authentication

### Admin console

Admins sign in with email + password. The API issues a bearer token used by the dashboard.

```bash
curl -X POST http://localhost:8080/admin/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@essp.local","password":"<your-admin-password>"}'
```

Development seed credentials are `admin@essp.local` / `admin123`. **Change them before exposing an instance.** To reset a local password:

```bash
cd Backend/essp
go run ./cmd/reset_admin_password
```

### Tenant API

API calls under `/v1/*` authenticate with a tenant API key (`Authorization: Bearer <key>`) and resolve the tenant/environment through middleware. Database access is additionally scoped by RLS using the `app.current_tenant_id` session variable.

---

## API surface

| Prefix | Description |
|---|---|
| `/health`, `/ready` | Liveness and readiness |
| `/swagger/*` | OpenAPI documentation |
| `/admin/*` | Admin console API (login, tenants, environments, API keys, provider configs, transactions, audit logs, admin users) |
| `/v1/*` | Tenant-facing unified API (payment, shipping, tax, customs, compliance, currency, notification, identity) |
| `/v1/stripe/*`, `/v1/adyen/*` | Provider-compatibility endpoints, so existing SDKs can point at ESSP |

---

## Development notes

- Run migrations with goose using the `postgres` driver.
- Set `app.current_tenant_id` on the connection/session or RLS policies will return no rows.
- The Next.js version in use has breaking changes relative to older releases; consult the docs in `node_modules/next/dist/docs/` before writing frontend code.
- Tailwind CSS v4 uses `@import` and `@theme inline` in `app/globals.css` — there is no `tailwind.config.js`.
- `NEXT_PUBLIC_API_URL` is the only frontend environment variable required.

---

## License

No license has been declared for this repository.