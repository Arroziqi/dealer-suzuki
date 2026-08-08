# Engineering Constitution — Suzuki Sales Platform

**Document Type:** Engineering Standards / Constitution
**Status:** Source of Truth (binding)
**Audience:** Tech Lead, Backend Engineer, Frontend Engineer, QA Engineer, DevOps
**Related Documents:** `non_functional_req.md` (Technical SOT), `prd.md`, `business_context.md`, `tasks/`

---

# 1. Purpose

Dokumen ini adalah **konstitusi engineering** yang mengikat seluruh implementasi.

Perbedaan antara implementasi dengan dokumen ini dianggap pelanggaran, kecuali ada **exception terdokumentasi** yang disetujui Tech Lead (lihat Bagian 5).

Konstitusi ini berlaku untuk:

* Backend (Go).
* Frontend (Astro + TypeScript).
* Komunikasi antar keduanya (REST API).

---

# 2. Konstitusi Umum (Berlaku untuk Semua Stack)

## 2.1 Prinsip

* **SOLID** wajib dipatuhi:
  * SRP — satu file/fungsi satu tanggung jawab.
  * OCP — ekstensi via interface/abstraksi, bukan modifikasi tak terkontrol.
  * LSP — komposisi yang aman; hindari pewarisan bermasalah.
  * ISP — interface kecil dan spesifik.
  * DIP — domain tidak bergantung pada infrastructure/detail eksternal.
* **KISS & YAGNI** — jangan tambah abstraksi, dependency, atau teknologi tanpa kebutuhan nyata.
* **DRY** — reuse melalui shared code; dilarang duplikasi logic yang sama di banyak tempat.

## 2.2 Ukuran File

* **Max LOC per file: < 200** untuk source code.
* Pengecualian (boleh lebih):
  * Generated code (`sqlc`, swaggo, tooling-generated).
  * Migration SQL.
  * Seed data.
  * Config file.
  * Test fixture/data (bukan test logic).
* Jika file melewati batas, refactor dengan memecah tanggung jawab — bukan menekan aturan.

## 2.3 Naming Convention

### Go

| Item          | Convention            | Contoh              |
| ------------- | --------------------- | ------------------- |
| Exported      | PascalCase            | `CreateLead`        |
| Unexported    | camelCase             | `leadService`       |
| Interface     | akhiri `er`/deskriptif | `LeadRepository`    |
| File          | snake_case            | `create_lead.go`    |

### TypeScript

| Item          | Convention            | Contoh              |
| ------------- | --------------------- | ------------------- |
| Component     | PascalCase            | `LeadForm.tsx`      |
| Function/variable | camelCase         | `useLeadForm`       |
| Constant enum | SCREAMING_SNAKE       | `LEAD_STATUS`       |
| File          | kebab-case            | `lead-form.tsx`     |

## 2.4 Kode & Keamanan

* **Dilarang meletakkan secret/key di source code atau repository.**
* Dilarang magic number tanpa konteks — gunakan constant/enum bernama.
* Semua input dianggap tidak terpercaya sampai divalidasi backend.
* Error tidak boleh di-swallow; selalu log dan propagate.

## 2.5 Quality Gate (CI)

Wajib lolos sebelum merge:

1. Lint (golangci-lint / ESLint) hijau.
2. Formatting (gofmt / Prettier) bersih.
3. Unit test hijau (dengan coverage threshold yang berlaku).
4. Build sukses (backend + frontend).
5. Integration test hijau.
6. Storybook build hijau (frontend).
7. Code review (minimal 1 reviewer; perubahan arsitektur/API direview TL).

**Pelanggaran quality gate = blokir merge.**

## 2.6 Dokumentasi

* Perubahan arsitektur atau API **wajib** mengupdate dokumen terkait (PRD, Technical SOT, API contract, task).
* Tidak ada perubahan signifikan tanpa update dokumen.

---

# 3. Konstitusi Backend (Go)

## 3.1 Arsitektur

* **Wajib feature-based modular** + layered di dalam setiap feature:

```text
internal/<feature>/
├── domain/        business entities + business rules
├── application/   use cases
├── repository/    persistence
└── handler/       HTTP handler + dto + validation
```

* Cross-cutting di `internal/platform/` (database, storage, whatsapp, email, middleware, router).
* Feature tidak boleh mengakses internal implementation feature lain; komunikasi via use case/public interface/shared contract.
* **Handler wajib tipis**: parsing, validasi, delegasi ke use case, format response. Dilarang business logic di handler.

## 3.2 API Documentation (Wajib)

* **Wajib dokumentasi API menggunakan Swaggo** (code-first):
  * Semua handler diberi anotasi swagger.
  * Swagger UI diserve di endpoint dokumentasi.
  * Docs wajib akurat dan diperbarui saat API berubah.
* API contract = source of truth untuk komunikasi frontend-backend.

## 3.3 Logging (Wajib)

* **Wajib `log/slog`** (stdlib) dengan output structured (JSON).
* Setiap request wajib tercatat: `request_id`, `method`, `path`, `status`, `latency_ms`.
* **Dilarang log**: password, token, credential, atau data sensitif.
* Log penting: request, error, business event penting (lead created, auth failure, integration failure).

## 3.4 Testing (Wajib)

* **Unit test wajib**, table-driven.
* **Coverage ≥ 80% untuk `domain/` dan `application/`** (business rules). Melanggar = blokir merge.
* Repository/handler: integration test wajib (API + database), tanpa wajib threshold.
* Calculator simulation wajib diuji unit (formula placeholder).

## 3.5 Database & Data

* Akses database wajib melalui **`sqlc`**; dilarang raw query ad-hoc di luar sqlc/migration.
* Migration wajib via **golang-migrate**; dilarang ubah schema manual di production.
* Query production wajib punya index yang sesuai dan query plan wajar.

## 3.6 Concurrency & Reliability

* **Context propagation wajib** (request context) ke seluruh layer.
* Wajib timeout: HTTP server, database, external call.
* Wajib graceful shutdown (SIGTERM/SIGINT).
* Wajib panic recovery middleware; dilarang `panic` di alur normal.
* Wajib rate limit pada: `POST /leads`, `POST /simulations`, `POST /auth/login`, `POST /chat`.

## 3.7 Error Handling

* Gunakan sentinel/typed error di domain; handler memetakan ke HTTP status.
* Error response tidak boleh membocorkan stack trace / detail internal.
* Status code wajib sesuai semantik (200/201/204/400/401/403/404/409/422/429/500).

## 3.8 Dependency

* Dependency diminimalkan.
* Dependency baru wajib justifikasi + review TL (lihat Technical SOT §9).

---

# 4. Konstitusi Frontend (Astro + TypeScript)

## 4.1 TypeScript & Style

* **Wajib TypeScript strict**.
* Wajib Tailwind CSS (desain token), dilarang inline style untuk styling inti.

## 4.2 HTTP & Server State (Wajib)

* **Wajib Axios** melalui `shared/api/axios.ts` (base URL, interceptor, error handling).
* **Dilarang `fetch()` untuk API server state** (kecuali hal non-API seperti file/download).
* **Wajib TanStack Query** untuk server state (query, cache, mutation, invalidation).
* Dilarang fetch manual di `useEffect` untuk data API.
* Query key wajib feature-scoped dan terpusat (query key factory).

## 4.3 Global Store (Terbatas)

* **Global store (Zustand) HANYA boleh digunakan jika state dipakai di >3 halaman ATAU >3 level nested component.**
* Di luar itu wajib state lokal (`useState`) atau React Context yang dibatasi scope.
* Server state tetap milik TanStack Query — Zustand tidak boleh menyimpan data API.

## 4.4 Atomic Design (Wajib)

* UI component **wajib Atomic Design**:

```text
shared/components/
├── atoms/        Button, Input, Badge, Icon
├── molecules/    SearchBar, FormField, Card
└── organisms/    Header, Footer, CarCard, LeadTable
```

* Feature-specific component tetap di dalam feature (bukan di `shared/`).
* Page/template di `pages/` feature.
* `shared/` tidak boleh berisi business logic feature.

## 4.5 Storybook (Wajib)

* **Wajib dokumentasi semua shared UI component via Storybook** (atoms, molecules, organisms).
* Feature component: disarankan, wajib jika dianggap reusable.
* Storybook build hijau di CI = quality gate.

## 4.6 Logic vs UI (Wajib)

* **Wajib memisahkan logic di hook** dan komponen:
  * `useCarList`, `useSubmitLead`, `usePromoDetail` di feature.
  * Component JSX hanya render + memanggil hook + menampilkan state.
* Utils/helper logic dipisah di `utils/`, tidak menumpuk di component.

## 4.7 Form & Validation

* **Wajib Zod** untuk schema form + inferensi type.
* Validation client untuk UX; backend tetap source of truth.

## 4.8 Komponen & Performance

* Max komponen **< 200 LOC**.
* Props dibatasi (≤ 7); jika lebih, gunakan object/children pattern.
* Wajib Astro Image untuk asset; dilarang raw `<img>` untuk optimized asset.
* JavaScript dikirim hanya saat dibutuhkan (islands).
* Wajib accessibility (WCAG 2.2 AA): semantic HTML, label, focus state, alt text, contrast.

## 4.9 Test Frontend

* Unit test (Vitest + Testing Library) untuk hook, util, component logic.
* E2E (Playwright) untuk critical journey (user_story §13).

---

# 5. Konstitusi Komunikasi (REST API)

## 5.1 Standar Umum

* REST, base URL **`/api/v1`**.
* Wajib response envelope:

```json
{ "data": {}, "meta": {} }
```

Error:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "...", "details": {} } }
```

* HTTP status wajib sesuai semantik.

## 5.2 Field Filtering (Wajib)

* **Wajib dto per use case** — respons hanya berisi field yang dibutuhkan client.
* **Dilarang mengirim entity/DB record mentah ke response.**
* Dilarang mengekspos field internal/sensitive (hash, secret, internal id tanpa perlu, metadata internal).
* List respons wajib pagination (`page`/`limit`, default 20, max 100).

## 5.3 Idempotency & Anti-abuse

* **`POST /leads` wajib idempotent** (idempotency key).
* Endpoint write/public wajib rate limit + header `X-RateLimit-*`.
* Spam protection (honeypot, min interval) untuk lead form.

## 5.4 Security Komunikasi

* CORS restrictive (development: localhost; production: domain website saja).
* Autentikasi: JWT access token (Bearer) + refresh; role-based (ADMIN/SALES).
* Timeout client (Axios) dan server wajib dikonfigurasi.
* Error response dilarang membocorkan stack trace.
* HTTPS only.

## 5.5 Kontrak

* **OpenAPI/Swagger adalah kontrak wajib** antara backend dan frontend.
* Perubahan API wajib update dokumentasi Swagger + dokumen terkait sebelum merge.
* Field yang tidak dibutuhkan client tidak boleh dikirim (keep response small).

---

# 6. Enforcement & Exception

## 6.1 Enforcement

| Violation                              | Aksi                                   |
| -------------------------------------- | -------------------------------------- |
| Quality gate CI gagal                  | Merge diblokir                         |
| LOC > 200 (non-exception)              | Refactor wajib                         |
| Fetch manual untuk API server state    | Wajib ganti Axios + TanStack Query     |
| Global store tanpa threshold           | Wajib turunkan ke state lokal/Context  |
| Storybook build gagal                  | Merge diblokir                         |
| Coverage domain/application < 80%      | Merge diblokir                         |
| API tanpa dokumentasi Swagger          | Wajib lengkapi sebelum merge           |

## 6.2 Exception

Exception terhadap konstitusi **wajib**:

1. Alasan jelas dan terdokumentasi (PR note / decision record).
2. Disetujui Tech Lead.
3. Memiliki batas waktu (jangan jadi debt permanen tanpa follow-up).

Exception yang dibiarkan menjadi technical debt wajib masuk backlog dengan owner.

---

# 7. Review Checklist (Sebelum Merge)

* [ ] LOC < 200 (tanpa exception yang benar).
* [ ] SOLID terpenuhi, tidak ada duplikasi logic.
* [ ] Backend: handler tipis, business logic di domain/application.
* [ ] Backend: Swagger docs diupdate, unit test ≥80% domain/application, integration test ada.
* [ ] Frontend: Axios + TanStack Query, logic di hook, Zod.
* [ ] Frontend: global store hanya jika >3 halaman/>3 level.
* [ ] Frontend: komponen shared di atomic structure + Storybook ada.
* [ ] API: envelope benar, field filtering, pagination, error tanpa stack trace.
* [ ] Tidak ada secret di code.
* [ ] CI hijau (lint, test, build, Storybook).
* [ ] Dokumentasi terkait diupdate.
