# Technical SOT

## Non-Functional Requirements & Architecture Specification

### Suzuki Car Sales Website

**Document Type:** Technical Source of Truth
**Status:** Draft / Architecture Baseline
**Audience:** Product, Tech Lead, Backend Engineer, Frontend Engineer, QA Engineer, DevOps
**Primary Objective:** Mendefinisikan requirement non-functional, architecture, technology stack, engineering standards, dan technical constraints yang menjadi acuan implementasi sistem.

---

# 1. Purpose

Dokumen ini mendefinisikan keputusan teknis untuk website penjualan mobil Suzuki, dengan fokus utama:

* Performance.
* Reliability.
* Security.
* Scalability.
* Maintainability.
* SEO.
* Mobile experience.
* Development simplicity.
* Operational efficiency.

Dokumen ini menjadi **Technical Source of Truth (SOT)**.

Jika terdapat perbedaan antara implementasi dengan dokumen ini, implementasi harus mengikuti dokumen ini kecuali terdapat keputusan teknis baru yang telah disepakati dan didokumentasikan.

---

# 2. Technical Principles

Sistem harus dibangun berdasarkan prinsip:

> **Fast by Default, Simple by Design, Server First, API First, Secure by Default.**

Prioritas teknis:

1. Performance.
2. Simplicity.
3. Reliability.
4. Security.
5. Maintainability.
6. Scalability.

Sistem tidak boleh menggunakan teknologi atau dependency yang kompleks apabila kebutuhan tersebut dapat diselesaikan dengan pendekatan yang lebih sederhana.

---

# 3. High-Level Architecture

Architecture menggunakan pendekatan:

**Static-first frontend + API backend + relational database.**

```text
                         ┌─────────────────────┐
                         │       Visitor       │
                         │ Mobile / Desktop    │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │     CDN / Edge      │
                         │   Static Assets     │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │        Astro        │
                         │  Website Frontend   │
                         └──────────┬──────────┘
                                    │
                         Dynamic requests
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │      Go API         │
                         │    Backend Service  │
                         └──────┬─────┬────────┘
                                │     │
                 ┌──────────────┘     └───────────────┐
                 ▼                                    ▼
       ┌───────────────────┐                 ┌─────────────────┐
       │   PostgreSQL      │                 │ Object Storage  │
       │   Application DB  │                 │ Images/Assets   │
       └───────────────────┘                 └─────────────────┘
                 │
                 ▼
       ┌───────────────────┐
       │ External Services  │
       │ WhatsApp / Email   │
       │ Analytics / etc.   │
       └───────────────────┘
```

---

# 4. Architecture Strategy

## 4.1 Static First

Sebisa mungkin halaman publik dihasilkan sebagai static HTML atau pre-rendered HTML.

Contoh:

* Homepage.
* Car listing.
* Car detail.
* Promo listing.
* Promo detail.
* News/article.

Tujuannya:

* Mengurangi server processing.
* Mempercepat initial load.
* Meningkatkan SEO.
* Mengurangi API calls.
* Mengurangi infrastructure cost.

---

# 5. Frontend Architecture

## 5.1 Framework

### Astro

Astro menjadi framework utama frontend.

Alasan:

* Static-first architecture.
* Excellent performance.
* Minimal JavaScript by default.
* Cocok untuk content-heavy website.
* SEO friendly.
* Sangat cocok untuk landing page dan product catalog.
* Interactive component hanya dikirim ketika diperlukan.

---

# 6. Astro Rendering Strategy

Tidak semua halaman harus menggunakan rendering yang sama.

### Static / Pre-rendered

Digunakan untuk:

* Homepage.
* Car catalog.
* Car detail.
* Promo.
* News.
* FAQ.
* Informational pages.

### Client-side Interactive

Digunakan hanya pada:

* Simulation.
* Lead form.
* Countdown.
* Voucher interaction.
* Chatbot.
* Interactive filters jika diperlukan.

Prinsip:

> **HTML first, JavaScript only when necessary.**

---

# 7. Frontend Component Strategy

Component dibagi menjadi:

### Static Components

Contoh:

* Header.
* Footer.
* Hero.
* CarCard.
* PromoCard.
* NewsCard.
* SpecificationTable.
* CTA section.

Komponen ini tidak membutuhkan JavaScript berat.

### Interactive Components

Contoh:

* SimulationForm.
* LeadForm.
* Countdown.
* ChatWidget.
* CarFilter.

Interactive component hanya di-hydrate ketika diperlukan.

---

# 8. Frontend Technology Stack

| Area            | Technology                                            |
| --------------- | ----------------------------------------------------- |
| Framework       | Astro                                                 |
| Language        | TypeScript                                            |
| Styling         | Tailwind CSS                                          |
| Package Manager | pnpm                                                  |
| Build Tool      | Astro/Vite                                            |
| Validation      | Zod                                                   |
| Form            | Native Form + custom logic / lightweight form library |
| HTTP Client     | Axios                                                 |
| Server State    | TanStack Query                                        |
| Global State    | Zustand (hanya jika >3 halaman / >3 level komponen)  |
| Component Docs  | Storybook                                             |
| Analytics       | Plausible                                             |
| Image           | Astro Image                                           |
| Testing         | Vitest                                                |
| E2E Testing     | Playwright                                            |
| Linting         | ESLint                                                |
| Formatting      | Prettier                                              |

---

# 9. Frontend Dependency Principle

Dependency harus diminimalkan.

Jangan menambahkan library hanya karena tersedia.

Prioritas:

```text
Native Browser API
        ↓
Astro capability
        ↓
Small utility
        ↓
External library
```

Contoh:

Untuk HTTP request:

**Gunakan Axios** sebagai standard HTTP client dengan konfigurasi terpusat (base URL, interceptor, error handling).

Untuk server state:

**Gunakan TanStack Query** untuk data yang berasal dari API (query, cache, mutation, invalidation).

Untuk UI/client state:

Jangan menggunakan global state management seperti Redux/Zustand jika kebutuhan hanya terbatas pada component/page.

---

# 9.1 Frontend Low-Level Feature Structure

Frontend diorganisir berdasarkan **feature**, dengan layered architecture di dalam setiap feature.

Top-level structure:

```text
frontend/src/
│
├── customer/
│   ├── home/
│   ├── cars/
│   ├── promos/
│   ├── simulation/
│   ├── leads/
│   ├── news/
│   └── chat/
│
├── sales/
│   ├── dashboard/
│   ├── leads/
│   ├── prospects/
│   └── customers/
│
├── admin/
│   ├── dashboard/
│   ├── cars/
│   ├── variants/
│   ├── stock/
│   ├── promos/
│   ├── vouchers/
│   ├── banners/
│   ├── news/
│   ├── leads/
│   └── users/
│
└── shared/
    ├── components/   generic UI (Button, Input, Modal, Table, Card, Badge)
    ├── api/          axios client, interceptors, errors
    ├── lib/          query client config, date/currency formatting
    └── types/        generic types
```

Layered structure di dalam setiap feature:

```text
customer/cars/
│
├── pages/          *.astro
├── components/     *.tsx
├── api/
│   ├── car.api.ts          axios request definition
│   ├── car.queries.ts      TanStack Query queries
│   └── car.mutations.ts    TanStack Query mutations
├── schemas/        Zod schemas
├── types/          TypeScript types
└── utils/          feature-local helpers
```

Prinsip:

* Query dan mutation logic tidak diletakkan langsung di UI component.
* TanStack Query key harus feature-specific.
* Shared hanya berisi code yang benar-benar generic, bukan feature business logic.

---

# 10. Backend Architecture

Backend menggunakan:

### Go

Backend berfungsi sebagai:

* REST API.
* Business logic.
* Authentication/authorization admin.
* Lead processing.
* Product management.
* Promo management.
* Voucher management.
* Stock management.
* Simulation logic.
* Content management.
* Integration layer.

---

# 11. Go Architecture Style

Backend menggunakan **feature-based modular architecture**.

Top-level `internal/` diorganisir berdasarkan **feature**, bukan berdasarkan layer global.

Di dalam setiap feature terdapat **layered architecture**:

```text
domain → application → repository → handler
```

Hal yang bersifat cross-cutting (bukan milik satu feature) ditaruh di `internal/platform/`.

Recommended structure:

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── auth/
│   │   ├── domain/
│   │   ├── application/
│   │   ├── repository/
│   │   └── handler/
│   │
│   ├── car/
│   │   ├── domain/
│   │   ├── application/
│   │   ├── repository/
│   │   └── handler/
│   │
│   ├── variant/
│   ├── stock/
│   ├── promo/
│   ├── voucher/
│   ├── lead/
│   ├── prospect/
│   ├── customer/
│   ├── simulation/
│   ├── banner/
│   ├── news/
│   ├── faq/
│   ├── chatbot/
│   ├── notification/
│   ├── sales/
│   ├── admin/
│   │
│   └── platform/
│       ├── database/
│       ├── storage/
│       ├── whatsapp/
│       ├── email/
│       ├── middleware/
│       └── router/
│
├── migrations/
├── pkg/
└── go.mod
```

Setiap feature memiliki internal layering:

```text
lead/
├── domain/        business entities + business rules
├── application/   use cases
├── repository/    persistence implementation
└── handler/       HTTP handler + dto + validation
```

Feature tidak boleh mengakses internal implementation feature lain secara langsung.

Komunikasi antar-feature melalui use case, public interface, atau shared contract.

Cross-cutting concern (database, storage, whatsapp, email, middleware, router) hanya diakses melalui `internal/platform/`.

---

# 12. Backend Layer Responsibility

Layered architecture berlaku **di dalam setiap feature**.

## Domain (per feature)

Berisi business entities dan business rules milik feature tersebut.

Contoh:

```text
Car
Variant
Promo
Voucher
Lead
Simulation
```

Domain tidak boleh bergantung pada HTTP framework atau database implementation.

---

## Application (per feature)

Berisi use cases milik feature tersebut.

Contoh:

```text
CreateLead
GetCarDetail
CreatePromo
GenerateVoucher
CalculateSimulation
UpdateStock
```

Application layer mengorkestrasi business logic.

---

## Repository (per feature)

Berisi persistence implementation milik feature tersebut.

Contoh:

* PostgreSQL query.
* `sqlc` generated code.

---

## Handler (per feature)

Berisi HTTP/API layer milik feature tersebut.

Tanggung jawab:

* Request parsing.
* DTO mapping.
* Validation.
* Response formatting.
* HTTP status code.

Authentication dan authorization diterapkan sebagai middleware di `internal/platform/`, tidak di dalam feature handler.

---

## Platform (cross-cutting, bukan feature)

Berisi implementasi teknologi eksternal yang digunakan lintas feature.

Contoh:

* PostgreSQL connection.
* Object storage.
* Email provider.
* WhatsApp provider.
* Middleware (auth, rate limit, CORS).
* Router.

---

# 13. Recommended Go Libraries

## HTTP Router

### Chi

Package:

`github.com/go-chi/chi/v5`

Reason:

* Lightweight.
* Idiomatic Go.
* Middleware friendly.
* Tidak terlalu opinionated.
* Cocok untuk REST API.

---

## Database Driver

### pgx

Package:

`github.com/jackc/pgx/v5`

Reason:

* Native PostgreSQL driver.
* High performance.
* Mature.
* Lightweight.

---

# 14. ORM / Database Access

### Recommendation: SQLC

Gunakan:

**sqlc**

untuk menghasilkan type-safe Go code dari SQL.

Alasan:

* SQL tetap terlihat jelas.
* Type-safe.
* Tidak memiliki ORM magic.
* Query performance predictable.
* Cocok untuk sistem yang relatif straightforward.

Architecture:

```text
SQL
 ↓
sqlc
 ↓
Generated Go Code
 ↓
Application
```

Alternatif:

Jika tim membutuhkan ORM karena kecepatan development, **GORM** dapat digunakan.

Namun default SOT:

> **PostgreSQL + pgx + sqlc**

---

# 15. Database

### PostgreSQL

PostgreSQL menjadi database utama.

Alasan:

* Mature.
* Reliable.
* Strong relational model.
* Excellent indexing.
* Transaction support.
* Cocok untuk product, lead, promo, voucher, dan admin data.

---

# 16. Database Migration

Gunakan:

### golang-migrate

Package:

`github.com/golang-migrate/migrate/v4`

Migration harus disimpan di repository.

Contoh:

```text
migrations/
├── 000001_create_cars.up.sql
├── 000001_create_cars.down.sql
├── 000002_create_variants.up.sql
├── 000002_create_variants.down.sql
└── ...
```

Database schema tidak boleh diubah manual pada production tanpa migration.

---

# 17. Object Storage

Image kendaraan, banner, promo, dan media tidak disimpan sebagai binary di PostgreSQL.

Gunakan object storage.

Contoh:

```text
Astro
  ↓
CDN
  ↓
Object Storage
```

Database hanya menyimpan:

```text
image_url
```

atau object key.

Recommended compatible providers:

* Cloudflare R2.
* AWS S3.
* MinIO untuk local development.

Default recommendation:

> **Cloudflare R2**

karena cocok untuk static asset dan image storage dengan biaya operasional yang relatif efisien.

---

# 18. Image Optimization

Image merupakan salah satu faktor performance terbesar.

Requirements:

* WebP/AVIF jika memungkinkan.
* Responsive image size.
* Lazy loading.
* Width/height harus diketahui.
* Hero image tidak boleh di-lazy-load jika menjadi LCP image.
* Thumbnail menggunakan resolution lebih rendah.
* Original image tidak langsung dikirim ke browser.

Target:

> Jangan mengirim image 5 MB hanya karena source image tersedia dalam 5 MB.

---

# 19. API Architecture

Backend menyediakan REST API.

Base URL:

```text
/api/v1
```

Contoh:

```text
GET    /api/v1/cars
GET    /api/v1/cars/{slug}
GET    /api/v1/promos
GET    /api/v1/promos/{slug}

POST   /api/v1/leads
POST   /api/v1/simulations

POST   /api/v1/admin/auth/login

POST   /api/v1/admin/cars
PATCH  /api/v1/admin/cars/{id}
DELETE /api/v1/admin/cars/{id}

POST   /api/v1/admin/promos
PATCH  /api/v1/admin/promos/{id}

GET    /api/v1/admin/leads
PATCH  /api/v1/admin/leads/{id}/status
```

---

# 20. API Response Standard

API response harus konsisten.

Success:

```json
{
  "data": {},
  "meta": {}
}
```

Error:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request",
    "details": {}
  }
}
```

HTTP status code harus digunakan sesuai semantic meaning.

Contoh:

```text
200 OK
201 Created
204 No Content
400 Bad Request
401 Unauthorized
403 Forbidden
404 Not Found
409 Conflict
422 Unprocessable Entity
429 Too Many Requests
500 Internal Server Error
```

---

# 21. API Validation

Semua input dari client dianggap tidak terpercaya.

Validation harus dilakukan di backend.

Contoh:

```text
Name
→ required

WhatsApp
→ required
→ valid format

Email
→ valid email jika diberikan

Car ID
→ must exist

Promo ID
→ must exist and active
```

Frontend validation hanya berfungsi meningkatkan UX.

Backend validation tetap wajib.

---

# 22. Authentication

Admin dashboard menggunakan authentication.

Public website tidak membutuhkan login.

Recommended:

### Access Token + Refresh Token

Untuk admin API.

Token dapat menggunakan JWT.

Package:

`github.com/golang-jwt/jwt/v5`

Password hashing:

### Argon2id

atau bcrypt jika operational simplicity lebih diutamakan.

Default recommendation:

> **Argon2id**

---

# 23. Authorization

Internal role:

```text
ADMIN
SALES
```

Customer tidak memiliki account pada MVP, sehingga tidak ada role `CUSTOMER` di sisi authentication.

Jika MVP hanya memiliki satu role internal, dapat dimulai dengan:

```text
ADMIN
```

Authorization harus diterapkan pada endpoint admin.

Contoh:

```text
GET /api/v1/admin/leads
```

tidak boleh dapat diakses public.

---

# 24. Rate Limiting

Endpoint yang dapat menghasilkan data atau memiliki potensi abuse harus memiliki rate limiting.

Prioritas:

```text
POST /leads
POST /simulation
POST /auth/login
POST /chat
```

Rate limiter dapat menggunakan middleware berbasis memory untuk single-instance deployment.

Jika deployment berkembang menjadi multiple instances:

> Gunakan Redis-based rate limiting.

---

# 25. Spam Protection

Lead form merupakan target potensial bot/spam.

MVP dapat menggunakan:

* Honeypot field.
* Rate limiting.
* Server-side validation.
* Minimum submission interval.
* Optional CAPTCHA/Turnstile jika spam meningkat.

Recommended:

### Cloudflare Turnstile

Digunakan hanya jika diperlukan agar tidak menambah friction pada user normal.

---

# 26. Security Requirements

Minimal:

* HTTPS only.
* Secure headers.
* Input validation.
* SQL injection prevention.
* XSS protection.
* CSRF protection jika menggunakan cookie-based authentication.
* Rate limiting.
* Password hashing.
* Secret management.
* No secrets in repository.
* Database credentials tidak boleh exposed.
* Admin endpoint protected.
* File upload validation.
* File type validation.
* Maximum upload size.

---

# 27. CORS

CORS harus restrictive.

Development:

```text
localhost
```

Production:

Hanya domain website yang diperbolehkan.

Tidak menggunakan:

```text
Access-Control-Allow-Origin: *
```

untuk authenticated API.

---

# 28. File Upload Security

Admin dapat upload:

* Car image.
* Promo banner.
* News image.

File upload harus:

* Validate MIME type.
* Validate extension.
* Limit file size.
* Generate safe object key.
* Tidak menggunakan original filename sebagai trusted path.
* Tidak menjalankan uploaded file sebagai executable.

---

# 29. Caching Strategy

Caching digunakan pada data yang relatif jarang berubah.

Potentially cacheable:

* Car catalog.
* Car detail.
* Promo.
* News.
* FAQ.

Tidak boleh menggunakan cache agresif untuk:

* Lead creation.
* Admin mutation.
* Stock jika harus near-real-time.
* Authentication.

---

# 30. Frontend Caching

Astro-generated pages dapat di-cache di CDN.

Ideal flow:

```text
User
 ↓
CDN Cache
 ↓
Static HTML
```

API hanya dipanggil ketika diperlukan.

---

# 31. Backend Caching

MVP tidak wajib menggunakan Redis.

Default:

> **No Redis initially.**

Redis baru ditambahkan apabila terdapat kebutuhan nyata:

* Distributed rate limiting.
* Shared cache.
* Background job coordination.
* Session storage.
* High traffic.

Prinsip:

> Jangan menambahkan Redis hanya karena "backend modern harus memakai Redis".

---

# 32. Background Jobs

Beberapa proses tidak perlu menunggu request selesai.

Contoh:

* Email notification.
* External notification.
* Analytics event.
* Image processing.

MVP dapat menggunakan asynchronous processing sederhana.

Jika kebutuhan meningkat, gunakan:

### Asynq

Package:

`github.com/hibiken/asynq`

dengan Redis sebagai broker.

Namun:

> Asynq + Redis bukan dependency wajib pada initial MVP.

---

# 33. Email Integration

Lead dapat dikirimkan notification melalui email.

Backend harus menggunakan email provider melalui SMTP/API.

Provider dapat dipilih berdasarkan operational requirement.

Contoh:

* Resend.
* Postmark.
* Amazon SES.

Backend harus mengisolasi email provider di `internal/platform/` sehingga provider dapat diganti tanpa mengubah business logic.

---

# 34. WhatsApp Integration

WhatsApp menjadi primary sales communication channel.

MVP dapat menggunakan WhatsApp deep link:

```text
https://wa.me/{phone}?text={message}
```

Flow:

```text
Lead Created
      ↓
Generate WhatsApp Message
      ↓
Open WhatsApp
      ↓
Sales Conversation
```

Jika nantinya diperlukan WhatsApp Business API:

```text
Application
    ↓
WhatsApp Provider/API
    ↓
Customer
```

Integrasi tersebut harus berada di `internal/platform/`.

---

# 35. Simulation Engine

Simulation harus diimplementasikan sebagai business logic terpisah.

Contoh:

```text
Simulation Input
        ↓
Validation
        ↓
Calculation Engine
        ↓
Simulation Result
```

Calculation tidak boleh berada di HTTP handler.

Contoh:

```text
HTTP Handler
     ↓
Simulation Use Case
     ↓
Simulation Calculator
```

Dengan demikian formula dapat diuji secara independent menggunakan unit test.

### Formula (MVP)

> **Placeholder flat rate** digunakan pada MVP: estimasi cicilan dihitung dengan bunga tetap (mis. 6–8%/tahun) yang dikonfigurasi per environment.

Formula ini **bukan final** dan harus mudah diganti ketika formula bisnis/leasing resmi disepakati. Struktur calculator harus isolasi formula di satu unit agar pergantian tidak mengubah use case/handler.

---

# 36. SEO Requirements

Semua halaman public harus SEO-friendly.

Requirements:

* Semantic HTML.
* Unique title.
* Meta description.
* Canonical URL.
* Open Graph.
* Twitter/X metadata jika diperlukan.
* Sitemap.
* Robots.txt.
* Structured data.
* Clean URL.
* SSR/pre-rendered HTML.

Car detail harus memiliki metadata yang relevan dengan kendaraan.

Promo page harus memiliki metadata promo.

---

# 37. Performance Requirements

Target utama:

### Core Web Vitals

Target:

```text
LCP  < 2.5s
INP  < 200ms
CLS  < 0.1
```

Target ini terutama harus dipenuhi pada mobile.

---

# 38. JavaScript Budget

Frontend harus membatasi JavaScript yang dikirim ke browser.

Prinsip:

> JavaScript harus justified.

Jika suatu komponen dapat dibuat dengan HTML + CSS, jangan menggunakan JavaScript.

Jika interaksi membutuhkan JavaScript:

> Kirim JavaScript hanya ke halaman/component yang membutuhkannya.

---

# 39. API Performance

Target awal:

```text
Simple GET API:
p95 < 300ms

Lead creation:
p95 < 500ms

Simulation:
p95 < 300ms
```

Angka tersebut merupakan target application processing dan tidak termasuk latency internet user maupun third-party provider.

---

# 40. Database Performance

Requirement:

* Semua query production harus memiliki query plan yang wajar.
* Foreign key harus di-index jika diperlukan.
* Search field yang sering digunakan harus memiliki index.
* Slug harus unique.
* Pagination wajib digunakan untuk list besar.
* Jangan mengambil seluruh database untuk endpoint listing.

---

# 41. Pagination

API list menggunakan pagination.

Recommended:

```text
GET /cars?page=1&limit=20
```

Untuk data yang berpotensi besar, cursor pagination dapat digunakan.

Admin lead listing:

```text
GET /admin/leads?page=1&limit=20
```

Default limit:

```text
20
```

Maximum:

```text
100
```

---

# 42. Observability

Minimal production observability:

### Application Logs

Log:

* Request.
* Error.
* Important business event.
* Authentication failure.
* Lead creation.
* External integration failure.

Log tidak boleh menyimpan:

* Password.
* Access token.
* Sensitive credentials.

---

# 43. Error Tracking

Production error tracking direkomendasikan menggunakan:

### Sentry

Frontend dan backend dapat menggunakan Sentry untuk:

* Exception tracking.
* Stack trace.
* Error frequency.
* Performance monitoring.

Jika budget MVP terbatas, application logging tetap wajib meskipun Sentry ditambahkan kemudian.

---

# 44. Health Check

Backend menyediakan:

```text
GET /health
```

dan:

```text
GET /ready
```

### `/health`

Menunjukkan application process hidup.

### `/ready`

Menunjukkan application siap menerima traffic dan dependency penting tersedia.

---

# 45. Graceful Shutdown

Go API harus mendukung graceful shutdown.

Ketika server menerima:

```text
SIGTERM
SIGINT
```

server harus:

1. Stop menerima request baru.
2. Menyelesaikan request yang sedang berjalan.
3. Menutup database connection.
4. Menutup dependency.
5. Exit dengan cleanly.

---

# 46. Deployment Architecture

Recommended initial production:

```text
                   Internet
                      │
                      ▼
                Cloudflare CDN
                      │
          ┌───────────┴───────────┐
          │                       │
          ▼                       ▼
      Astro Site                Go API
      Static/SSR                 Server
                                  │
                      ┌───────────┴───────────┐
                      ▼                       ▼
                 PostgreSQL              Object Storage
```

MVP tidak membutuhkan Kubernetes.

Tidak membutuhkan microservices.

Tidak membutuhkan service mesh.

Tidak membutuhkan event-driven architecture yang kompleks.

---

# 47. Backend Deployment

Default deployment (MVP):

> **VPS + Docker.**

Initial deployment dapat menggunakan:

* VPS. **(default)**
* Managed container platform.
* Cloud VM.

Go application dijalankan sebagai single service.

Contoh:

```text
go-api
  ↓
PostgreSQL
```

Jika traffic meningkat:

```text
Load Balancer
      ↓
┌─────┴─────┐
Go API     Go API
    \       /
     PostgreSQL
```

---

# 48. Containerization

Backend direkomendasikan menggunakan Docker.

Contoh architecture:

```text
Docker
 ├── Go API
 └── Migration command
```

Docker image harus menggunakan multi-stage build.

Goal:

> Small production image.

---

# 49. CI/CD

Repository menggunakan Git-based workflow.

Recommended pipeline:

```text
Pull Request
    ↓
Lint
    ↓
Unit Test
    ↓
Build
    ↓
Integration Test
    ↓
Docker Build
    ↓
Deploy
```

Tidak boleh deploy production jika required checks gagal.

---

# 50. Testing Strategy

Testing dibagi menjadi:

### Unit Test

Digunakan untuk:

* Business rules.
* Simulation calculation.
* Voucher rules.
* Promo status.
* Lead validation.

Backend:

**Go testing package**

Frontend:

**Vitest**

---

### Integration Test

Digunakan untuk:

* API.
* Database.
* Repository.
* Authentication.
* Lead creation.

---

### E2E Test

Gunakan:

**Playwright**

Test critical journey:

```text
Homepage
 ↓
Car Detail
 ↓
Simulation
 ↓
Lead Form
 ↓
Lead Created
```

dan:

```text
Admin Login
 ↓
Create Promo
 ↓
Publish Promo
 ↓
Promo Appears
```

---

# 51. QA Critical Business Scenarios

QA harus memprioritaskan:

### Lead

* Lead berhasil dibuat.
* Invalid phone number ditolak.
* Required field kosong ditolak.
* Duplicate submission ditangani.
* Lead tersimpan dengan source yang benar.

### Promo

* Promo belum aktif tidak muncul sebagai active.
* Promo expired tidak dianggap active.
* Countdown mengikuti end date.
* Promo dapat di-publish/unpublish.

### Voucher

* Voucher valid dapat ditampilkan.
* Voucher expired tidak dianggap valid.
* Voucher inactive tidak dapat digunakan.
* Voucher memiliki relasi promo yang benar.

### Simulation

* Input valid menghasilkan result.
* Input invalid ditolak.
* Formula sesuai business requirement.
* Edge cases diuji.

### Admin

* Public user tidak dapat mengakses admin endpoint.
* Admin dapat membuat/edit/delete data sesuai permission.
* Invalid data ditolak.

---

# 52. Accessibility

Website harus mengikuti basic accessibility principles.

Minimal:

* Semantic HTML.
* Keyboard navigation.
* Proper heading hierarchy.
* Form label.
* Accessible error message.
* Alt text.
* Sufficient contrast.
* Focus state.
* Button bukan hanya icon tanpa accessible label.

Target:

> WCAG 2.2 AA sebagai guideline.

---

# 53. Browser Support

Target browser:

### Mobile

* Safari iOS modern.
* Chrome Android modern.

### Desktop

* Chrome.
* Safari.
* Edge.
* Firefox.

Tidak perlu mendukung browser yang sudah obsolete kecuali ada business requirement khusus.

---

# 54. Internationalization

MVP:

> Bahasa Indonesia sebagai primary language.

Architecture sebaiknya tidak membuat text hardcoded di business logic sehingga English atau bahasa lain dapat ditambahkan di masa depan jika diperlukan.

---

# 55. Environment

Minimal environment:

```text
Development
Staging
Production
```

Environment harus memiliki konfigurasi berbeda.

Tidak boleh:

* Development database digunakan production.
* Production secret berada di source code.
* API production digunakan automated test tanpa kontrol.

---

# 56. Configuration Management

Configuration menggunakan environment variable.

Contoh:

```text
APP_ENV
APP_PORT

DATABASE_URL

JWT_SECRET

S3_ENDPOINT
S3_ACCESS_KEY
S3_SECRET_KEY
S3_BUCKET

WHATSAPP_NUMBER

PLAUSIBLE_DOMAIN

EMAIL_API_KEY
```

Secret tidak boleh disimpan di Git repository.

---

# 57. Recommended Repository Structure

Jika frontend dan backend berada dalam satu repository:

```text
suzuki-sales/
│
├── frontend/
│   ├── astro.config.mjs
│   ├── package.json
│   └── src/
│       ├── customer/
│       ├── sales/
│       ├── admin/
│       └── shared/
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── auth/
│   │   ├── car/
│   │   ├── ...
│   │   └── platform/
│   ├── migrations/
│   └── go.mod
│
├── docs/
│   ├── business-context.md
│   ├── product-brief.md
│   ├── prd.md
│   ├── technical-sot.md
│   └── engineering-constitution.md
│
├── docker/
│
└── README.md
```

Frontend dan backend tetap memiliki boundary yang jelas.

---

# 58. Low-Level Backend Flow

Contoh request Lead:

```text
POST /api/v1/leads
        │
        ▼
HTTP Handler
        │
        ▼
Request Validation
        │
        ▼
CreateLead Use Case
        │
        ├──────────────► Car Repository
        │
        ├──────────────► Promo Repository
        │
        ▼
Lead Repository
        │
        ▼
PostgreSQL
        │
        ▼
Response
        │
        ▼
Frontend
        │
        ▼
WhatsApp CTA
```

---

# 59. Low-Level Simulation Flow

```text
Simulation Request
        │
        ▼
HTTP Handler
        │
        ▼
Validate Input
        │
        ▼
Simulation Use Case
        │
        ▼
Simulation Calculator
        │
        ├── Vehicle Price
        ├── DP
        ├── Tenor
        └── Financing Parameters
        │
        ▼
Simulation Result
        │
        ▼
API Response
```

Calculator tidak boleh bergantung pada HTTP atau database.

---

# 60. Low-Level Promo Flow

```text
Admin
  │
  ▼
Create Promo
  │
  ▼
Validate
  │
  ▼
Promo Use Case
  │
  ▼
Promo Repository
  │
  ▼
PostgreSQL
  │
  ▼
Publish
  │
  ▼
Astro Revalidation / Rebuild Strategy
  │
  ▼
Public Website
```

Implementasi revalidation/rebuild dapat disesuaikan dengan deployment architecture.

---

# 61. Technology Decision Matrix

| Requirement       | Decision                 |
| ----------------- | ------------------------ |
| Frontend          | Astro                    |
| Frontend Language | TypeScript               |
| CSS               | Tailwind CSS             |
| HTTP Client       | Axios                    |
| Server State      | TanStack Query           |
| Global State      | Zustand (terbatas)       |
| Component Docs    | Storybook                |
| Analytics         | Plausible                |
| Backend           | Go                       |
| API               | REST                     |
| API Documentation | Swaggo (code-first)      |
| Logging           | log/slog (stdlib)        |
| HTTP Router       | Chi                      |
| Database          | PostgreSQL               |
| DB Driver         | pgx                      |
| Query Generation  | sqlc                     |
| Migration         | golang-migrate           |
| Object Storage    | Cloudflare R2            |
| Authentication    | JWT                      |
| Password Hash     | Argon2id                 |
| Validation        | Zod / backend validation |
| Testing Frontend  | Vitest                   |
| E2E               | Playwright               |
| Testing Backend   | Go testing               |
| Container         | Docker                   |
| CDN               | Cloudflare               |
| Error Tracking    | Sentry                   |
| Queue             | None initially           |
| Redis             | None initially           |
| Kubernetes        | None                     |
| Microservices     | None                     |

---

# 62. Why This Architecture

Architecture ini dipilih karena karakteristik website:

```text
High public traffic
       +
Content-heavy
       +
SEO important
       +
Mobile first
       +
Mostly read operations
       +
Relatively small number of write operations
       +
Lead generation
```

Astro menangani public-facing experience dengan static-first approach.

Go menangani business logic dan API dengan runtime yang ringan.

PostgreSQL menangani relational business data.

Object storage menangani media.

CDN menangani delivery static assets.

Hasil akhirnya:

```text
Simple Architecture
        +
Fast Frontend
        +
Fast Backend
        +
Low Operational Complexity
```

---

# 63. What We Explicitly Avoid

Untuk MVP, architecture **tidak menggunakan**:

* Microservices.
* Kubernetes.
* Service mesh.
* Kafka.
* Elasticsearch.
* Redis tanpa requirement.
* GraphQL.
* Heavy frontend state management.
* Heavy client-side rendering.
* Full SPA architecture.
* Complex event-driven architecture.

Alasannya bukan karena teknologi tersebut buruk, tetapi karena belum diperlukan oleh business scale MVP.

---

# 64. Non-Functional Requirement Summary

| Category        | Requirement                                      |
| --------------- | ------------------------------------------------ |
| Performance     | Mobile-first, Core Web Vitals target             |
| Frontend        | Static-first Astro                               |
| Backend         | Lightweight Go API                               |
| Database        | PostgreSQL                                       |
| Security        | HTTPS, validation, authentication, authorization |
| Availability    | Graceful failure & health check                  |
| Scalability     | Stateless API design                             |
| SEO             | Pre-rendered HTML + metadata                     |
| Accessibility   | WCAG 2.2 AA guideline                            |
| Testing         | Unit + Integration + E2E                         |
| Deployment      | Docker + CI/CD                                   |
| Monitoring      | Logs + optional Sentry                           |
| Storage         | Object storage                                   |
| CDN             | Cloudflare                                       |
| Maintainability | Layered architecture                             |
| Dependency      | Minimal by default                               |

---

# 65. Final Technical Principle

Technical implementation harus selalu mengutamakan:

> **"Send less, process less, depend on less."**

Artinya:

* Kirim HTML terlebih dahulu.
* Kirim JavaScript hanya jika diperlukan.
* Query database hanya data yang diperlukan.
* Jangan menambahkan service tanpa kebutuhan.
* Jangan menambahkan dependency tanpa alasan.
* Jangan membuat architecture lebih kompleks daripada kebutuhan bisnis.

Target akhir architecture:

```text
                 FAST
                  ▲
                  │
        ┌─────────┴─────────┐
        │                   │
    Astro Web            Go API
        │                   │
        │              PostgreSQL
        │                   │
        └────── CDN ────────┘
                  │
            Object Storage
```

**Technical SOT ini menjadi baseline untuk PRD, Technical Design, API Contract, Database Design, Infrastructure Design, dan QA Test Strategy.**

Setiap keputusan teknis berikutnya harus mempertahankan prinsip utama:

**Fast → Simple → Secure → Maintainable → Scalable when needed.**
