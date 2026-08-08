# 00 — Shared / Prerequisite Tasks

**Scope:** Infrastructure dan scaffolding yang harus selesai sebelum story development.
**Depends on:** —

---

# 1. Frontend Scaffold

## SHD-T1 Setup Project Astro

- **PRD ref:** §8
- **PRD ref detail:** `non_functional_req.md` §5, §8, §9.1

- [ ] SHD-T1.1 Inisialisasi project Astro (`pnpm create astro`) dengan TypeScript.
- [ ] SHD-T1.2 Setup Tailwind CSS.
- [ ] SHD-T1.3 Setup ESLint + Prettier.
- [ ] SHD-T1.4 Struktur folder `src/{customer,sales,admin,shared}` sesuai PRD §8.
- [ ] SHD-T1.5 Layout dasar (Header, Footer) + route struktur area.

## SHD-T2 Shared Frontend Layer

- **PRD ref:** §42, §43, §44, §45

- [ ] SHD-T2.1 Shared UI components: Button, Input, Modal, Table, Card, Badge (atomic structure).
- [ ] SHD-T2.2 Axios client terpusat: `shared/api/axios.ts`, `shared/api/interceptors.ts`, `shared/api/errors.ts`.
- [ ] SHD-T2.3 Query client config (TanStack Query Provider).
- [ ] SHD-T2.4 Env configuration (API base URL per environment).
- [ ] SHD-T2.5 Utility: date formatting, currency formatting, validation helper.
- [ ] SHD-T2.6 Setup Storybook untuk shared UI components (build hijau di CI).

## SHD-T3 Frontend Test Infra

- [ ] SHD-T3.1 Setup Vitest + Testing Library.
- [ ] SHD-T3.2 Setup Playwright.
- [ ] SHD-T3.3 Setup test helpers/mocks untuk API.
- [ ] SHD-T3.4 Setup coverage report (konstitusi: backend domain/application ≥80%; frontend hook/util logic ter-cover) — terapkan di CI.

---

# 2. Backend Scaffold

## SHD-T4 Setup Project Go

- **PRD ref:** §37, §39 · `non_functional_req.md` §10, §11, §12

- [ ] SHD-T4.1 Init Go module + struktur `cmd/api` + `internal/<feature>` + `internal/platform`.
- [ ] SHD-T4.2 Chi router + wiring di `cmd/api/main.go`.
- [ ] SHD-T4.3 Graceful shutdown (SIGTERM/SIGINT).
- [ ] SHD-T4.4 Health check `GET /health` dan `GET /ready`.

## SHD-T5 Platform Layer

- [ ] SHD-T5.1 Config dari environment variable.
- [ ] SHD-T5.2 Response envelope standard (`data`/`meta`, `error`) + error type.
- [ ] SHD-T5.3 Middleware: CORS, Request ID, Logging, Recovery.
- [ ] SHD-T5.4 Middleware rate limit (memory-based untuk MVP).
- [ ] SHD-T5.5 Middleware auth (JWT access token) + role check (ADMIN/SALES).
- [ ] SHD-T5.6 Logging `log/slog` structured (request id, method, path, status, latency).
- [ ] SHD-T5.7 Setup Swaggo: anotasi handler + serve Swagger UI.

## SHD-T6 Database Setup

- **PRD ref:** §61 · `non_functional_req.md` §14, §15, §16

- [ ] SHD-T6.1 Setup pgx + sqlc.
- [ ] SHD-T6.2 Setup golang-migrate + folder `migrations/`.
- [ ] SHD-T6.3 Baseline migration: `users`, `cars`, `variants`, `stocks`, `promos`, `vouchers`, `banners`, `news`, `faqs`, `leads`, `lead_notes`, `lead_timeline`, `simulations`, `notifications`.
- [ ] SHD-T6.4 Index untuk field yang sering dipakai (slug, status, created_at, FK).

## SHD-T7 Docker & CI/CD

- [ ] SHD-T7.1 Dockerfile multi-stage (small production image).
- [ ] SHD-T7.2 docker-compose untuk local (api + postgres + minio).
- [ ] SHD-T7.3 CI pipeline: lint → unit test → build → integration test → docker build.
- [ ] SHD-T7.4 Deploy target default: **VPS + Docker** (Technical SOT §47); push image via CI, deploy manual.

---

# 3. Backend Feature Foundation

Foundation feature berikut dibangun sekali sebagai landasan semua story terkait.

## SHD-T8 Auth Feature

- **PRD ref:** §35, §36, §39, §40 · `non_functional_req.md` §22, §23

```text
internal/auth/{domain, application, repository, handler}
```

- [ ] SHD-T8.1 domain: user entity, role (ADMIN/SALES), password hash (Argon2id).
- [ ] SHD-T8.2 application: Login, RefreshToken, Logout use cases.
- [ ] SHD-T8.3 repository: user query by credential, token store.
- [ ] SHD-T8.4 handler: `POST /api/v1/auth/login`, `/auth/refresh`, `/auth/logout`.

## SHD-T9 Car Feature Foundation

- **PRD ref:** §27, §28, §29, §40 · `business_context.md` §12, §13, §14

```text
internal/car/{domain, application, repository, handler}
internal/variant/{domain, application, repository, handler}
internal/stock/{domain, application, repository, handler}
```

- [ ] SHD-T9.1 domain: Car, Variant, Stock entity + business rules.
- [ ] SHD-T9.2 application: GetCarDetail, ListCars, CRUD use cases dasar.
- [ ] SHD-T9.3 repository: query + sqlc generated code.
- [ ] SHD-T9.4 handler: `GET /api/v1/cars`, `GET /api/v1/cars/{slug}`.

## SHD-T10 Promo & Voucher Feature Foundation

- **PRD ref:** §13, §14, §15, §30, §40 · `business_context.md` §17, §18, §19, §20

```text
internal/promo/{domain, application, repository, handler}
internal/voucher/{domain, application, repository, handler}
```

- [ ] SHD-T10.1 domain: Promo, Voucher entity + status logic (DRAFT/SCHEDULED/ACTIVE/EXPIRED/INACTIVE).
- [ ] SHD-T10.2 application: ListPromos, GetPromoDetail, CreatePromo, GenerateVoucher.
- [ ] SHD-T10.3 repository: query + sqlc generated code.
- [ ] SHD-T10.4 handler: `GET /api/v1/promos`, `GET /api/v1/promos/{slug}`.

## SHD-T11 Lead Feature Foundation

- **PRD ref:** §18, §19, §20, §21, §22, §40 · `business_context.md` §5, §6, §36

```text
internal/lead/{domain, application, repository, handler}
internal/prospect/{domain, application, repository, handler}
internal/customer/{domain, application, repository, handler}
```

- [ ] SHD-T11.1 domain: Lead entity, Lead Status (NEW/CONTACTED/FOLLOW_UP/QUALIFIED/CONVERTED/CLOSED), Lead Source (canonical list), transition rules.
- [ ] SHD-T11.2 application: CreateLead (dengan idempotency hook), UpdateLeadStatus, ListLeads.
- [ ] SHD-T11.3 repository: insert lead + source + FK lookup (car/promo), query + sqlc.
- [ ] SHD-T11.4 handler: `POST /api/v1/leads`.

## SHD-T12 Simulation Feature Foundation

- **PRD ref:** §16, §17 · `business_context.md` §21, §22, §23 · `non_functional_req.md` §35

```text
internal/simulation/{domain, application, repository, handler}
```

- [ ] SHD-T12.1 domain: SimulationInput/Output entity, calculator murni (tanpa HTTP/DB).
- [ ] SHD-T12.2 application: CalculateSimulation use case.
- [ ] SHD-T12.3 handler: `POST /api/v1/simulations`.
- [ ] SHD-T12.4 Unit test formula simulation.
- [ ] SHD-T12.5 Formula **placeholder flat rate** (Technical SOT §35): bunga tetap dari config; isolasi formula agar mudah diganti formula bisnis resmi.

## SHD-T13 Banner & News Feature Foundation

- **PRD ref:** §31, §32 · `business_context.md` §31, §32

```text
internal/banner/{domain, application, repository, handler}
internal/news/{domain, application, repository, handler}
```

- [ ] SHD-T13.1 domain: Banner, News entity + content lifecycle (DRAFT/PUBLISHED/UNPUBLISHED/ARCHIVED).
- [ ] SHD-T13.2 application: CRUD + publish/unpublish use cases.
- [ ] SHD-T13.3 repository: query + sqlc.
- [ ] SHD-T13.4 handler: `GET /api/v1/news`, public banner query.

## SHD-T14 FAQ Feature Foundation

- **PRD ref:** §33 · `business_context.md` §34 · **User story:** AD-021

```text
internal/faq/{domain, application, repository, handler}
```

- [ ] SHD-T14.1 domain: FAQ entity (question, answer, category, order, publish status).
- [ ] SHD-T14.2 application: CRUD + publish/unpublish use cases.
- [ ] SHD-T14.3 repository: FAQ query + sqlc.
- [ ] SHD-T14.4 handler: `GET /api/v1/faqs` (public) + `POST/PATCH /api/v1/admin/faqs`.

## SHD-T14b Chatbot Feature Foundation

- **PRD ref:** §33 · `business_context.md` §34 · **User story:** CU-018 · **Depends on:** SHD-T14

```text
internal/chatbot/{domain, application, repository, handler}
```

- [ ] SHD-T14b.1 domain: intent → predefined answer mapping (menggunakan data FAQ).
- [ ] SHD-T14b.2 application: AnswerQuestion use case + fallback ke WhatsApp.
- [ ] SHD-T14b.3 repository: query FAQ melalui `internal/faq`.
- [ ] SHD-T14b.4 handler: `POST /api/v1/chat`.

## SHD-T15 Sales & Admin Feature Foundation

- **PRD ref:** §23, §24, §26, §38 · `non_functional_req.md` §19, §40

```text
internal/sales/{domain, application, repository, handler}
internal/admin/{domain, application, repository, handler}
```

- [ ] SHD-T15.1 domain: Sales user, Admin user, lead assignment rule (placeholder untuk MVP single sales/team).
- [ ] SHD-T15.2 application: Sales dashboard summary, Admin dashboard summary.
- [ ] SHD-T15.3 repository: aggregate query (total cars, active promos, new leads, vouchers, stock summary).
- [ ] SHD-T15.4 handler: `GET /api/v1/sales/*`, `GET /api/v1/admin/*`.

---

# 4. Seed & Test Data

## SHD-T16 Seed Data

- [ ] SHD-T16.1 Seed user ADMIN + SALES (dev/staging).
- [ ] SHD-T16.2 Seed car + variant + stock sample.
- [ ] SHD-T16.3 Seed promo + voucher sample.
- [ ] SHD-T16.4 Seed FAQ sample.
