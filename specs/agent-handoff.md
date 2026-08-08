# Agent Handoff — Instruksi untuk Agentic Code Generation

**Document Type:** Technical Spec (handoff untuk AI code generation)
**Tujuan:** Memberikan konteks lengkap + aturan agar agent menghasilkan kode konsisten, tanpa mengubah requirement.

---

# 1. Konteks Proyek

* Produk: website penjualan mobil Suzuki — digital sales funnel (traffic → lead → sales follow-up).
* Stack: **Backend Go** (REST API) + **Frontend Astro/TypeScript** + PostgreSQL.
* Backend feature-based modular + layered di dalam feature. Frontend feature-based + layered.
* Dokumen wajib dibaca oleh agent (hierarchy):

```text
1. business/business_context.md      — istilah & aturan bisnis (lead, promo, voucher, source)
2. business/business_sot.md          — product brief & MVP scope
3. business/prd.md                   — requirement (arsitektur, fitur, API ownership)
4. business/user_story.md            — user stories + acceptance criteria
5. business/non_functional_req.md    — Technical SOT (stack, struktur, standar)
6. business/engineering_constitution.md — aturan wajib (LOC, SOLID, testing, dll)
7. specs/api-contract.md             — kontrak API (request/response per endpoint)
8. specs/openapi.yaml                — kontrak API canonical (types)
9. specs/db-schema.md                — schema database
10. specs/migrations/                — SQL migration siap pakai
11. specs/frontend-spec.md           — route map, komponen, hooks
12. business/tasks/                  — task breakdown per story
```

**Source of truth order:** kontrak API (`api-contract.md` + `openapi.yaml`) dan `db-schema.md` lebih detail dari dokumen business. Jika ada perbedaan → ikuti spec teknis, tapi laporkan inkonsistensi.

---

# 2. Scope Build Order (Backend)

Urutan wajib agar dependency terpenuhi:

1. **Setup**: `backend/go.mod`, `cmd/api/main.go`, config env, chi router, graceful shutdown, `/health` `/ready`.
2. **Platform**: middleware (CORS, request id, logging `log/slog`, recovery, rate limit, auth JWT), response envelope, error type, Swaggo setup.
3. **Database**: pakai `specs/migrations/` verbatim → `golang-migrate`; generate `sqlc` query dari `db-schema.md`.
4. **Feature foundation** (per feature, urut):
   `auth` → `car`+`variant`+`stock` → `promo`+`voucher` → `lead`+`prospect`+`customer` → `simulation` → `banner`+`news` → `faq` → `chatbot` → `notification` → `sales`+`admin`.
5. **Setiap feature**: `domain` → `application` → `repository` → `handler` (layered).
6. **Handler**: tambah anotasi Swaggo; mapping error → HTTP status; gunakan dto.

## Aturan Backend

* Business logic HANYA di `domain`/`application`. Handler tipis.
* Envelope: `{ "data": ..., "meta": ... }` sukses; `{ "error": { "code", "message", "details" } }` error.
* Enum/status mengikuti `api-contract.md` §2.
* Lead status transition wajib divalidasi (SY-006).
* `POST /leads` wajib idempotent (`Idempotency-Key`).
* Promo state (`SCHEDULED/ACTIVE/EXPIRED`) dihitung dari tanggal — jangan disimpan di kolom.
* Unit test table-driven; coverage domain/application ≥80%.
* Max LOC/file <200 (pengecualian: generated sqlc/swaggo, migration, seed, config).

---

# 3. Scope Build Order (Frontend)

Urutan:

1. **Setup**: Astro + TS strict + Tailwind + pnpm; struktur `src/{customer,sales,admin,shared}`.
2. **Shared**: `api/axios.ts` (base URL env, interceptor auth, unwrap envelope, timeout 10s), `api/endpoints.ts`, `api/errors.ts`, `lib/queryClient.ts`, `lib/queryKeys.ts`.
3. **Types**: generate dari `openapi.yaml` (openapi-typescript/orval) → `shared/types/`.
4. **Shared components** (atomic) + Storybook.
5. **Feature** per story: hooks → components → pages. Urutan sesuai sprint (`tasks/sprint-plan.md`).

## Aturan Frontend

* Semua API state via **Axios + TanStack Query**. Dilarang `fetch()` untuk data API.
* Logic di hook; komponen hanya render. LOC komponen <200.
* Zod schema per form; tipe diinfer dari schema.
* Global store (Zustand) hanya untuk session/auth (>3 halaman). Dilarang simpan data API di Zustand.
* Query key via factory, feature-scoped.
* Path URL mengikuti `frontend-spec.md` §2. Path API via `endpoints.ts`.
* Interactive komponen pakai island (`client:load`) hanya saat perlu; statis default.
* Storybook story untuk semua shared component.

---

# 4. Kontrak API — Aturan Mutlak

* **DILARANG mengubah nama field, shape response, atau endpoint tanpa update `api-contract.md` + `openapi.yaml`.**
* Frontend membaca tipe dari `openapi.yaml`; jika backend menambahkan field → update yaml + regenerate types.
* Field filtering: response hanya field di kontrak. Jangan kirim entity DB mentah.
* Error handling: frontend pakai `ApiError`; tampilkan `message` yang user-friendly, log detail via interceptor.

---

# 5. Standar Umum (Konstitusi — ringkas)

* SOLID, KISS, DRY.
* LOC <200 (source code); exception hanya generated/migration/seed/config.
* Tidak ada secret di code; semua via env.
* Naming: Go `snake_case` file/PascalCase exported; TS `kebab-case` file/PascalCase component.
* Error tidak di-swallow; selalu log (`slog`) + propagate.
* Test wajib: backend (go test, coverage), frontend (vitest), E2E (Playwright).

---

# 6. Definisi Selesai per Task

Task dianggap selesai bila:

* Acceptance criteria story terpenuhi (`business/user_story.md`).
* Kode memenuhi kontrak API + schema DB + frontend-spec.
* Lint + format + test hijau.
* Tidak ada bug critical/high.
* Dokumentasi terkait (kontrak) diupdate jika API berubah.

---

# 7. Saat Ragu

Jangan menebak. Tanyakan / laporkan:

* Field atau endpoint yang tidak ada di kontrak.
* Perbedaan antara dokumen business dan spec teknis.
* Keputusan yang berdampak schema DB.
* Scope yang melewati batas sprint yang sedang dikerjakan.
