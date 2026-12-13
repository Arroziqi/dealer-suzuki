# Dealer Suzuki — Car Sales Platform

> **Disclaimer:** This is a personal/portfolio project. It is not an official Suzuki website and is not affiliated with, endorsed by, or sponsored by Suzuki.

A car-dealer sales website built as a lead-generation channel. Visitors browse cars and promos, run a credit simulation, and submit an inquiry (lead). Sales staff and admins then work those leads through a status pipeline. The repo has a Go REST API, an Astro + React frontend, and a set of business and technical spec documents.

> **Status:** Early stage / work in progress. The backend API and database schema are scaffolded with the core features. The frontend has its shared layer (API client, UI components, layout) and a landing page. Most customer, sales, and admin pages are not built yet.

## Features

Implemented in the backend:

- **Auth:** email/password login (argon2id password hashing) with JWT access and refresh tokens. Role-based access for `SALES` and `ADMIN`.
- **Car catalog:** public car list (filter by category, paginated) and car detail by slug. Admins can create, update, and archive cars.
- **Variants and stock:** admin create/update for variants and stock updates.
- **Promos:** public list/detail by slug. Admins can create and update promos. Promo state (`DRAFT`, `SCHEDULED`, `ACTIVE`, `EXPIRED`, `INACTIVE`) is computed from the publish status and start/end dates.
- **Vouchers:** admin create/update. Voucher validity is computed by the domain logic.
- **Credit simulation:** monthly installment estimate from price, down payment, tenor, and a configurable interest rate (annuity formula).
- **Leads:** public lead form with validation (name, WhatsApp number, optional email, source) and `Idempotency-Key` support. Sales and admins can list and view leads. Sales can add notes and move a lead through `NEW → CONTACTED → FOLLOW_UP → QUALIFIED → CONVERTED`, or `CLOSED` from any open state.
- **Platform:** request ID, panic recovery, structured logging (`log/slog`), CORS, `/health` and `/ready` probes, graceful shutdown, Swagger UI.

Frontend (scaffold):

- Astro static site with React islands and Tailwind CSS.
- Shared Axios client, TanStack Query setup, typed endpoint map, formatting helpers.
- Atomic UI components (Button, Input, Badge, EmptyState, Header, Footer), each with a Storybook story.
- Landing page (`/`).

## Tech Stack

| Layer     | Technology |
|-----------|------------|
| Backend   | Go 1.26, [chi](https://github.com/go-chi/chi) router, [pgx v5](https://github.com/jackc/pgx), golang-jwt, argon2id (`x/crypto`), swaggo (http-swagger) |
| Database  | PostgreSQL, SQL migrations (golang-migrate format), sqlc config |
| Frontend  | Astro 5, React 18, TypeScript, Tailwind CSS 3, TanStack Query, Axios, Zod, Zustand |
| Tooling   | Vitest + Testing Library, Playwright, Storybook 8, ESLint, Prettier, openapi-typescript, pnpm |
| Deploy    | Multi-stage Dockerfile for the API (Alpine runtime) |

## Architecture

```
dealer-suzuki/
├── backend/
│   ├── cmd/
│   │   ├── api/            # HTTP server entrypoint
│   │   └── seed/           # Seeds an admin and a sales user
│   ├── internal/
│   │   ├── auth/           # each feature: domain / application / repository / handler
│   │   ├── car/
│   │   ├── variant/
│   │   ├── stock/
│   │   ├── promo/
│   │   ├── voucher/
│   │   ├── lead/
│   │   ├── simulation/
│   │   └── platform/       # config, db, httpapi (JWT, middleware), logger, errs, response
│   ├── migrations/         # PostgreSQL schema (enums, users, catalog, content, leads, notifications)
│   ├── docs/               # Generated Swagger spec
│   ├── Dockerfile
│   ├── Makefile
│   └── sqlc.yaml
├── frontend/
│   ├── src/
│   │   ├── pages/          # Astro pages
│   │   ├── layouts/
│   │   ├── shared/         # api/, components/ (atoms, molecules, organisms), lib/
│   │   └── styles/
│   ├── .storybook/
│   └── package.json
├── specs/                  # OpenAPI contract, API contract, DB schema, frontend spec
├── business/               # PRD, business context, user stories, NFRs, task breakdown (Indonesian)
└── scripts/
    └── check-consistency.mjs  # Contract/convention consistency checker
```

Each backend feature follows a layered layout: `domain` (entities and rules) → `application` (use cases) → `repository` (PostgreSQL via pgx) → `handler` (HTTP).

## API Endpoints

Base path: `/api/v1`. Protected routes need `Authorization: Bearer <access_token>`.

### Public

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/login` | Log in, returns access and refresh tokens |
| POST | `/auth/refresh` | Get a new access token from a refresh token |
| POST | `/auth/logout` | Log out (returns 204) |
| GET | `/cars` | List cars (`page`, `limit`, `category`) |
| GET | `/cars/{slug}` | Car detail |
| GET | `/promos` | List promos (`page`, `limit`, `state`) |
| GET | `/promos/{slug}` | Promo detail |
| POST | `/simulations` | Calculate an installment simulation |
| POST | `/leads` | Submit a lead (optional `Idempotency-Key` header) |

### Sales (role `SALES` or `ADMIN`)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/sales/leads` | List leads (`page`, `limit`, `status`, `source`) |
| GET | `/sales/leads/{id}` | Lead detail |
| PATCH | `/sales/leads/{id}/status` | Update lead status |
| POST | `/sales/leads/{id}/notes` | Add a note to a lead |

### Admin (role `ADMIN`)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/admin/cars` | Create car |
| PATCH | `/admin/cars/{id}` | Update car |
| DELETE | `/admin/cars/{id}` | Archive car |
| POST | `/admin/variants` | Create variant |
| PATCH | `/admin/variants/{id}` | Update variant |
| PATCH | `/admin/stock/{id}` | Update stock |
| POST | `/admin/promos` | Create promo |
| PATCH | `/admin/promos/{id}` | Update promo |
| POST | `/admin/vouchers` | Create voucher |
| PATCH | `/admin/vouchers/{id}` | Update voucher |
| GET | `/admin/leads` | List leads |
| GET | `/admin/leads/{id}` | Lead detail |

### Operational (outside `/api/v1`)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness probe |
| GET | `/ready` | Readiness probe (503 if no database is configured) |
| GET | `/swagger/*` | Swagger UI |

The full planned contract, including endpoints not implemented yet (news, FAQs, banners, dashboards, notifications, chat), is in `specs/openapi.yaml`.

## Getting Started

### Prerequisites

- Go 1.26+
- PostgreSQL
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (for `make migrate-up`)
- Node.js and pnpm (frontend)
- Optional: Docker, [swag](https://github.com/swaggo/swag), golangci-lint

### Environment Variables

Backend (read in `internal/platform/config`):

| Name | Description |
|------|-------------|
| `APP_ENV` | Environment name (default `development`) |
| `APP_PORT` | HTTP port (default `8080`) |
| `DATABASE_URL` | PostgreSQL connection string. If empty, the API starts without a database and only `/health`, `/ready`, and `/swagger` work. |
| `JWT_SECRET` | Secret for signing JWTs. Always set this outside local dev. |
| `TOKEN_TTL` | Access token TTL in seconds |
| `REFRESH_TTL` | Refresh token TTL in seconds |
| `SIMULATION_INTEREST_RATE` | Annual interest rate (%) used by the simulation |
| `SEED_ADMIN_PASSWORD` | Password for the seeded admin user (`cmd/seed`) |
| `SEED_SALES_PASSWORD` | Password for the seeded sales user (`cmd/seed`) |

Frontend (`frontend/.env.example`):

| Name | Description |
|------|-------------|
| `PUBLIC_API_BASE_URL` | Base URL of the backend API, including `/api/v1` |

### Backend

```bash
cd backend
export DATABASE_URL=<postgres-connection-string>
export JWT_SECRET=<secret>

make migrate-up      # apply migrations
make seed            # create admin + sales users
make run             # start the API on :8080
```

Other Makefile targets:

```bash
make build           # build bin/api and bin/seed
make test            # go test ./...
make coverage        # coverage for domain/application packages
make vet             # go vet
make lint            # golangci-lint
make swagger         # regenerate Swagger docs
make migrate-down    # roll back one migration
make docker-build    # build the suzuki-sales-api Docker image
```

Run with Docker:

```bash
cd backend
make docker-build
docker run -p 8080:8080 -e DATABASE_URL=... -e JWT_SECRET=... suzuki-sales-api
```

Swagger UI: `http://localhost:8080/swagger/index.html`

### Frontend

```bash
cd frontend
cp .env.example .env
pnpm install
pnpm dev
```

Other scripts:

```bash
pnpm build           # static build
pnpm preview
pnpm test            # Vitest
pnpm e2e             # Playwright
pnpm storybook       # Storybook on :6006
pnpm lint
pnpm typecheck       # astro check
pnpm types           # generate TS types from specs/openapi.yaml
```

### Consistency check

```bash
node scripts/check-consistency.mjs
```

## Documentation

- `business/`: PRD, business context and glossary, user stories, non-functional requirements, sprint/task plan (in Indonesian)
- `specs/`: OpenAPI spec, API contract, DB schema, frontend spec
- `HANDOFF.md`, `AGENTS.md`: development log and contributor/agent conventions
