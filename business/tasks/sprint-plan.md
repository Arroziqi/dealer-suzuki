# Sprint Plan — Suzuki Sales Platform

**Document Type:** Sprint Planning Source of Truth
**Status:** Source of Truth
**Related Documents:** `README.md` (tasks index), `00-shared.md`, `01-customer.md`, `02-sales.md`, `03-admin.md`, `04-system.md`, `../user_story.md`, `../prd.md`

---

# 1. Team & POC Matrix

| Role      | POC (nama diisi) | Tanggung jawab                                                                 |
| --------- | ---------------- | ------------------------------------------------------------------------------ |
| Tech Lead | TL               | Ownership arsitektur, code review, cross-feature boundary, dependency, DoD gate |
| Backend   | BE               | `internal/*` (domain/application/repository/handler), database, API             |
| Frontend  | FE               | `src/*` (pages/components/api/queries/mutations/schemas), TanStack Query, Axios |
| QA        | QA               | Unit/integration/E2E test, acceptance, mobile audit, regression                  |
| DevOps    | DevOps           | Docker, CI/CD, migration deployment, environment, infrastructure                |

**POC default per task type:**

| Task type        | POC          | Catatan                                        |
| ---------------- | ------------ | ---------------------------------------------- |
| Scaffold FE      | FE           | SHD-T1, SHD-T2                                 |
| Test infra FE    | QA + FE      | SHD-T3                                         |
| Scaffold BE      | BE           | SHD-T4, SHD-T5, SHD-T6                         |
| Docker & CI      | DevOps       | SHD-T7                                         |
| Feature foundation BE | BE      | SHD-T8 … SHD-T15, SHD-T16                      |
| Backend task story | BE         |                                                |
| Frontend task story | FE        |                                                |
| Test task story  | QA           | Dev authoring, QA execution + ownership        |
| Cross-cutting    | QA / TL      | CU-019 (QA), CU-020 (FE+QA), AD-020 (QA+TL)    |

---

# 2. Cadence & Capacity

* Durasi sprint: **2 minggu (10 hari kerja)**.
* Kapasitas per role per sprint (asumsi, dikurangi meeting/admin):
  * TL = 10 dev-day · BE = 10 dev-day · FE = 10 dev-day · QA = 10 dev-day · DevOps = 5 dev-day.
* Estimasi memakai **Story Point (SP)**, 1 SP ≈ 0.5 dev-day.
* Target velocity awal per role: **15–20 SP/sprint**.
* SP adalah **estimasi awal**; validasi ulang saat planning poker (hari 1 sprint).
* **Keseimbangan kapasitas sudah dihitung** (total SP per role per sprint di bawah — lihat tabel tiap sprint).

---

# 3. Sprint Mapping

| Sprint      | Scope                                                                        | Goal |
| ----------- | ---------------------------------------------------------------------------- | ---- |
| **Sprint 1** | Foundation + Catalog/Promo display (Customer P0) + System P0 dasar           | Public display: homepage, katalog, detail, promo |
| **Sprint 2** | Customer conversion (simulation, lead, WhatsApp) + SEO + mobile + System P0  | Funnel customer tuntas: simulation → lead → WhatsApp |
| **Sprint 3** | Sales P0                                                                     | Sales kelola lead |
| **Sprint 4** | Admin P0                                                                     | Admin kelola car/promo/lead |
| **Sprint 5** | P1 — Customer + System                                                       | Content & conversion: filter, countdown, voucher, news, chatbot, analytics, notification, audit |
| **Sprint 6** | P1 — Sales + Admin                                                           | Notes, timeline, stock, banner, news mgmt, FAQ |
| **Backlog**  | P2 (CU-021, AD-018, AD-019)                                                  | Future |

> Semua System P0 (SY-001 … SY-004, SY-006) selesai di Sprint 1–2.

---

# 4. SPRINT 1 — Foundation + Catalog & Promo Display

## 4.1 Sprint Goal

> **Public display jalan:** homepage, katalog mobil, detail mobil, promo list & detail live dari backend — mobile-first, SEO base, dengan standard API (validation + promo state).

## 4.2 Scope

**Foundation (00-shared):** SHD-T1, T2, T3, T4, T5, T6, T7, T9, T10, T16
**Customer (P0):** CU-001, CU-002, CU-004, CU-007, CU-008
**System (P0):** SY-001, SY-006

> SHD-T8 (auth), SHD-T11 (lead), SHD-T12 (simulation) digeser ke Sprint 2 karena belum dipakai di Sprint 1.

## 4.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| SHD-T1    | Setup Astro + TS + Tailwind + lint            | FE     | 2  |
| SHD-T2    | Shared layer (UI, Axios, Query, env, utils)  | FE     | 3  |
| SHD-T3    | Vitest + Playwright setup                     | QA+FE  | 1  |
| SHD-T4    | Go module + chi + graceful shutdown + health  | BE     | 2  |
| SHD-T5    | Platform layer (config, envelope, middleware) | BE     | 3  |
| SHD-T6    | pgx + sqlc + migrate + baseline schema        | BE     | 3  |
| SHD-T7    | Docker multi-stage + compose + CI             | DevOps | 3  |
| SHD-T9    | Car/Variant/Stock feature foundation          | BE     | 3  |
| SHD-T10   | Promo/Voucher feature foundation              | BE     | 3  |
| SHD-T16   | Seed data                                     | BE     | 1  |
| CU-001    | Homepage sections + wiring                    | FE     | 5  |
| CU-002    | Car catalog + CarCard                         | FE     | 3  |
| CU-004    | Car detail + gallery + CTA                    | FE     | 5  |
| CU-007    | Promo list + PromoCard                        | FE     | 2  |
| CU-008    | Promo detail (display)                        | FE     | 3  |
| SY-001    | Validation standard + structured error        | BE 1 / QA 1 | 2 |
| SY-006    | Promo state (DRAFT/SCHEDULED/ACTIVE/EXPIRED)  | BE 1 / QA 1 | 2 |

**Kapasitas per role:** FE ≈ 23 SP · BE ≈ 17 SP · QA ≈ 3 SP · DevOps ≈ 3 SP.

> FE paling padat sprint ini (core display). QA ringan — gunakan waktu untuk build E2E harness + Journey catalog/promo.

## 4.4 Execution Order

1. **Hari 1-2 (paralel):** SHD-T1/T2 (FE) · SHD-T4/T5 (BE) · SHD-T7 (DevOps).
2. **Hari 2-5 (BE):** SHD-T6, SHD-T9, SHD-T10, SHD-T16 → SY-001, SY-006.
3. **Hari 3-8 (FE):** CU-001, CU-002, CU-004 → CU-007, CU-008.
4. **Hari 5-10 (QA):** SHD-T3, SY-001, SY-006, E2E catalog/promo, mobile smoke.
5. **Hari 10:** review + demo + retro.

## 4.5 Definition of Done Sprint 1

* Semua story scope lolos DoD story.
* Homepage, katalog, detail mobil, promo list/detail live dari API.
* API standard validation + promo state benar.
* CI hijau. Tidak ada bug critical/high.

## 4.6 Deliverable Demo

Homepage + katalog + detail mobil + promo (list/detail) tampil dari backend; promo expired tidak tampil.

---

# 5. SPRINT 2 — Customer Conversion + System P0

## 5.1 Sprint Goal

> **Funnel customer tuntas:** simulation → submit lead → WhatsApp CTA, plus SEO, mobile audit, auth foundation, dan System P0 tersisa.

## 5.2 Scope

**Foundation (00-shared):** SHD-T8, SHD-T11, SHD-T12
**Customer (P0):** CU-005, CU-006, CU-011, CU-012, CU-013, CU-014, CU-015, CU-016, CU-019, CU-020
**System (P0):** SY-002, SY-003, SY-004

## 5.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| SHD-T8    | Auth feature (login/refresh/logout, Argon2id) | BE     | 3  |
| SHD-T11   | Lead feature foundation (status, source)     | BE     | 5  |
| SHD-T12   | Simulation feature foundation + calculator   | BE     | 2  |
| CU-005    | Specification table + fallback               | FE     | 1  |
| CU-006    | Promo aktif di car detail                    | FE     | 1  |
| CU-011    | SimulationForm + result + disclaimer         | FE     | 3  |
| CU-012    | Simulation → Lead context                    | FE     | 1  |
| CU-013    | Submit Lead (BE use case + FE form + success)| BE 2 / FE 3 / QA 3 | 8 |
| CU-014    | Lead form validation (zod)                   | FE     | 1  |
| CU-015    | Duplicate protection (button guard)          | FE     | 1  |
| CU-016    | WhatsApp CTA + message template              | FE     | 2  |
| CU-019    | Mobile audit seluruh customer funnel         | QA     | 2  |
| CU-020    | SEO base (meta, sitemap, robots, structured) | FE 2 / QA 1 | 3 |
| SY-002    | Role-based authorization                     | BE 1 / QA 1 | 2 |
| SY-003    | Lead idempotency                             | BE 1 / QA 1 | 2 |
| SY-004    | Lead source tracking (canonical)             | BE     | 1  |

**Kapasitas per role:** FE ≈ 15 SP · BE ≈ 15 SP · QA ≈ 8 SP.

> SHD-T11 = **critical path** (dipakai CU-013, SY-003, SY-004, dan nanti Sales/Admin).

## 5.4 Execution Order

1. **Hari 1-4 (BE):** SHD-T8, SHD-T12, SHD-T11, SHD-T16 update → SY-002, SY-003, SY-004.
2. **Hari 1-5 (FE):** CU-005, CU-006, CU-011, CU-012.
3. **Hari 4-8 (FE):** CU-013 (bersamaan QA), CU-014, CU-015, CU-016, CU-020.
4. **Hari 6-10 (QA):** CU-013 test, CU-019 mobile audit, E2E Journey A + C (user_story §13), SY-002/003.
5. **Hari 10:** review + demo + retro.

## 5.5 Definition of Done Sprint 2

* Semua story scope lolos DoD.
* E2E Journey A (home → detail → simulation → lead → WhatsApp) dan Journey C (simulation → lead) hijau.
* Auth foundation siap (belum ada UI admin/sales — dipakai Sprint 3).
* Mobile critical funnel selesai. CI hijau. Tidak ada bug critical/high.

## 5.6 Deliverable Demo

Simulasi → submit lead → lead masuk DB dengan source benar → WhatsApp CTA; duplicate submit tidak bikin lead ganda.

---

# 6. SPRINT 3 — Sales P0

## 6.1 Sprint Goal

> **Sales bekerja:** login, dashboard ringkasan, lead list/detail, update status dengan transition rules, contact via WhatsApp.

## 6.2 Scope

**Foundation (00-shared):** SHD-T15
**Sales (P0):** SA-001 … SA-006

## 6.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| SHD-T15   | Sales/Admin feature foundation + dashboard summary | BE | 3  |
| SA-001    | Sales login + route guard                     | BE 1 / FE 2 / QA 1 | 4 |
| SA-002    | Sales dashboard summary                       | BE 1 / FE 2 / QA 1 | 4 |
| SA-003    | Sales lead list + pagination                  | BE 2 / FE 3 / QA 1 | 6 |
| SA-004    | Sales lead detail                             | BE 1 / FE 2 / QA 1 | 4 |
| SA-005    | WhatsApp CTA sales                            | FE 1 / QA 1 | 2 |
| SA-006    | Update lead status + transition rules         | BE 2 / FE 2 / QA 2 | 6 |

**Kapasitas per role:** FE ≈ 12 SP · BE ≈ 10 SP · QA ≈ 7 SP.

> Sprint ringan → manfaatkan sisa kapasitas untuk: regression Sprint 1-2, perbaikan technical debt, dan persiapan test data Sprint 4.

## 6.4 Execution Order

1. **Hari 1-3 (BE):** SHD-T15, SA-002, SA-003, SA-006.
2. **Hari 1-5 (FE):** SA-001, SA-002, SA-003, SA-004.
3. **Hari 4-8 (FE):** SA-005, SA-006 UI.
4. **Hari 4-10 (QA):** auth E2E, Journey F (lead → sales → CONVERTED), transition rules.
5. **Hari 10:** review + demo + retro.

## 6.5 Definition of Done Sprint 3

* Semua story scope lolos DoD.
* Sales login; sales tidak bisa akses admin endpoint.
* E2E Journey F hijau. Invalid status transition ditolak.
* Regression Sprint 1-2 hijau. CI hijau.

## 6.6 Deliverable Demo

Sales login → dashboard → lead list/detail → update status (NEW → … → CONVERTED) → WhatsApp ke customer.

---

# 7. SPRINT 4 — Admin P0

## 7.1 Sprint Goal

> **Admin bekerja:** login, dashboard ringkasan, kelola mobil (CRUD+archive), variant, promo (create/publish), dan lead.

## 7.2 Scope

**Admin (P0):** AD-001 … AD-006, AD-008, AD-009, AD-015, AD-017, AD-020

## 7.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| AD-001    | Admin login + route guard                     | FE 2 / QA 1 | 3 |
| AD-002    | Admin dashboard summary                       | BE 1 / FE 2 / QA 1 | 4 |
| AD-003    | Create car + upload image                     | BE 2 / FE 3 / QA 2 | 7 |
| AD-004    | Update car                                   | BE 1 / FE 2 / QA 1 | 4 |
| AD-005    | Archive car (soft delete)                     | BE 1 / FE 1 / QA 1 | 3 |
| AD-006    | Variant CRUD                                  | BE 2 / FE 2 / QA 1 | 5 |
| AD-008    | Create promo (draft)                          | BE 2 / FE 3 / QA 1 | 6 |
| AD-009    | Publish promo → tampil public                 | BE 1 / FE 1 / QA 2 | 4 |
| AD-015    | Admin lead list                               | BE 2 / FE 2 / QA 1 | 5 |
| AD-017    | Admin lead detail                             | BE 1 / FE 1 / QA 1 | 3 |
| AD-020    | CMS acceptance (cars/variants/promos)         | QA 1 / TL 1 | 2 |

**Kapasitas per role:** FE ≈ 19 SP · BE ≈ 13 SP · QA ≈ 12 SP.

## 7.4 Execution Order

1. **Hari 1-4 (BE):** AD-002, AD-003, AD-008, AD-015.
2. **Hari 1-5 (FE):** AD-001, AD-002, AD-003, AD-008.
3. **Hari 4-9 (FE):** AD-004, AD-005, AD-006, AD-009, AD-015, AD-017.
4. **Hari 5-10 (BE):** AD-004, AD-005, AD-006, AD-009, AD-017.
5. **Hari 5-10 (QA):** E2E Journey D + Admin Promo (prd §65), AD-020.
6. **Hari 10:** review + demo + retro.

## 7.5 Definition of Done Sprint 4

* Semua story scope lolos DoD.
* Admin login; endpoint admin hanya untuk role ADMIN.
* E2E Journey D (admin create car → publish → public) dan Admin Promo (create → set period → publish → countdown aktif) hijau.
* AD-020 parsial (banner/news diverifikasi di Sprint 6). CI hijau.

## 7.6 Deliverable Demo

Admin login → create car + promo → publish → tampil di public site; archive car hilang dari public tapi historical lead tetap.

---

# 8. SPRINT 5 — P1 Customer + System

## 8.1 Sprint Goal

> **Content & conversion enhancement sisi customer + system:** filter catalog, countdown, voucher, news, chatbot, analytics events, voucher validity, notification, audit metadata.

## 8.2 Scope

**Foundation (00-shared):** SHD-T13, SHD-T14, SHD-T14b
**Customer (P1):** CU-003, CU-009, CU-010, CU-017, CU-018
**System (P1):** SY-005, SY-007, SY-008, SY-009

## 8.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| SHD-T13   | Banner/News feature foundation                | BE     | 3  |
| SHD-T14   | FAQ feature foundation                        | BE     | 2  |
| SHD-T14b  | Chatbot feature foundation                    | BE     | 2  |
| CU-003    | Filter catalog (BE filter + FE CarFilter)     | BE 1 / FE 2 / QA 1 | 4 |
| CU-009    | Countdown (ACTIVE + SCHEDULED)                | FE 1 / QA 1 | 2 |
| CU-010    | View voucher valid                            | FE 1 / QA 1 | 2 |
| CU-017    | News list + detail                            | FE 2 / QA 1 | 3 |
| CU-018    | Chatbot widget + endpoint                     | BE 1 / FE 2 / QA 1 | 4 |
| SY-005    | Analytics events                              | FE 2 / QA 1 | 3 |
| SY-007    | Voucher validity rules                        | BE 1 / QA 1 | 2 |
| SY-008    | New-lead notification                         | BE 2 / FE 1 / QA 1 | 4 |
| SY-009    | Audit metadata                                | BE 2 / QA 1 | 3 |

**Kapasitas per role:** FE ≈ 11 SP · BE ≈ 14 SP · QA ≈ 9 SP.

## 8.4 Execution Order

1. **Hari 1-4 (BE):** SHD-T13, SHD-T14, SHD-T14b → SY-007, SY-009, SY-008.
2. **Hari 1-5 (FE):** CU-017, CU-018, CU-009, CU-010, CU-003.
3. **Hari 4-8 (FE):** SY-005, SY-008 UI (notification bell).
4. **Hari 5-10 (QA):** SY-005, E2E Journey B (promo → voucher → lead), chatbot, notification.
5. **Hari 10:** review + demo + retro.

## 8.5 Definition of Done Sprint 5

* Semua story scope lolos DoD.
* E2E Journey B hijau.
* Chatbot fallback ke WhatsApp; voucher invalid tidak tampil.
* Notification tidak menghalangi penyimpanan lead. CI hijau.

## 8.6 Deliverable Demo

Filter catalog, countdown promo, voucher valid, news, chatbot, analytics event, notification lead baru, audit metadata.

---

# 9. SPRINT 6 — P1 Sales + Admin

## 9.1 Sprint Goal

> **Enhancement sisi sales & admin:** notes, timeline, prospect/customer list, stock, unpublish, voucher management, banner, news management, filter lead, FAQ.

## 9.2 Scope

**Sales (P1):** SA-007 … SA-010
**Admin (P1):** AD-007, AD-010 … AD-014, AD-016, AD-021

## 9.3 Assignment & Estimate

| Task      | Subtask scope                                | POC    | SP |
| --------- | -------------------------------------------- | ------ | -- |
| SA-007    | Sales note (create + auth)                    | BE 1 / FE 2 / QA 1 | 4 |
| SA-008    | Lead timeline events                          | BE 2 / FE 1 / QA 1 | 4 |
| SA-009    | Qualified prospects list                      | BE 1 / FE 1 / QA 1 | 3 |
| SA-010    | Converted customers list                      | BE 1 / FE 1 / QA 1 | 3 |
| AD-007    | Stock status management                       | BE 1 / FE 1 / QA 1 | 3 |
| AD-010    | Unpublish promo                               | BE 1 / QA 1 | 2 |
| AD-011    | Generate voucher (unique code)                | BE 2 / FE 1 / QA 1 | 4 |
| AD-012    | Manage voucher validity                       | BE 1 / FE 1 / QA 1 | 3 |
| AD-013    | Banner CRUD                                   | BE 2 / FE 2 / QA 1 | 5 |
| AD-014    | News management                               | BE 3 / FE 3 / QA 1 | 7 |
| AD-016    | Filter leads                                  | BE 1 / FE 1 / QA 1 | 3 |
| AD-021    | FAQ management + public page                  | BE 2 / FE 2 / QA 1 | 5 |

**Kapasitas per role:** FE ≈ 16 SP · BE ≈ 18 SP · QA ≈ 12 SP.

## 9.4 Execution Order

1. **Hari 1-4 (BE):** AD-014, AD-013, AD-021 → SA-007, SA-008.
2. **Hari 1-6 (FE):** AD-014, AD-013, AD-021, AD-011, AD-012, AD-007, AD-016.
3. **Hari 4-9 (FE):** SA-007, SA-008, SA-009, SA-010.
4. **Hari 6-10 (BE):** AD-010, SA-009, SA-010.
5. **Hari 5-10 (QA):** AD-020 tuntas (banner/news), full regression Sprint 1-5, E2E Journey E.
6. **Hari 10:** review + demo + retro + release check.

## 9.5 Definition of Done Sprint 6

* Semua story scope lolos DoD.
* E2E Journey E (admin promo → countdown) hijau.
* AD-020 CMS acceptance tuntas (banner/news ikut diverifikasi).
* Full regression Sprint 1-5 hijau. Tidak ada bug critical/high.
* Release readiness checklist tervalidasi DevOps.

## 9.6 Deliverable Demo

Sales notes/timeline, prospects & customers list; admin: stock, banner, news, voucher, FAQ; full regression hijau.

---

# 10. BACKLOG (P2)

| Story | Feature                              | Catatan                                          |
| ----- | ------------------------------------ | ------------------------------------------------ |
| CU-021 | Landing page (campaign)              | Butuh `internal/campaign` future + source `Landing Page` |
| AD-018 | Manage Sales accounts                | Butuh user management di auth                    |
| AD-019 | Assign lead to sales                 | Butuh AD-018 + PRD §25 (future assignment rules) |

---

# 11. Decided & Open Decisions

## Sudah diputuskan

| Keputusan                    | Nilai                                      | Source                                  |
| ---------------------------- | ------------------------------------------ | --------------------------------------- |
| Analytics provider           | **Plausible**                              | Technical SOT §8/§61, PRD §51, SY-005    |
| Formula simulasi             | **Placeholder flat rate** (MVP)            | Technical SOT §35, PRD §16, SHD-T12      |
| Email lead form              | **Optional**                               | PRD §18, CU-013                         |
| Deployment target            | **VPS + Docker**                           | Technical SOT §47, SHD-T7                |
| Cadence                      | 6 sprint × 2 minggu = 12 minggu            | Sprint Plan ini                          |

## Masih open

| # | Keputusan                                 | Owner    | Deadline         |
| - | ----------------------------------------- | -------- | ---------------- |
| 1 | Konfirmasi nama POC tiap role             | Product  | hari 1 Sprint 1  |
| 2 | Validasi estimasi SP via planning poker   | TL + tim | hari 1 tiap sprint |

---

# 12. Definition of Done (Sprint Level)

1. Semua story sprint lolos DoD story (user_story §14).
2. Critical E2E journey untuk scope sprint hijau (user_story §13 / prd §65).
3. CI/CD hijau (lint, unit, integration, build).
4. Tidak ada bug severity critical/high yang terbuka.
5. API contract yang berubah didokumentasikan.
6. Production readiness checklist (env, secret, migration) tervalidasi DevOps.

---

# 13. Risks & Mitigation

| Risk                                              | Mitigasi                                                   |
| ------------------------------------------------- | ---------------------------------------------------------- |
| FE padat Sprint 1 (core display)                   | BE API-first; QA fokus harness E2E; jika overload tarik CU-007/CU-008 ke Sprint 2 (hasil Sprint 2 ringan) |
| SHD-T11 (lead) di critical path (Sprint 2)        | Prioritaskan awal sprint; jangan ubah requirement lead saat sprint berjalan |
| DB schema berubah di tengah sprint                | Migration diawal sprint (SHD-T6); perubahan = diskusi TL + update dokumen |
| Estimasi SP belum akurat                           | Planning poker hari-1; kalibrasi velocity tiap sprint      |
| AD-020 tergantung banner/news (P1)                | Acceptance parsial di Sprint 4, tuntas di Sprint 6         |
| Dependency WhatsApp deep link                      | Tanpa dependency eksternal (wa.me); cukup config nomor    |

---

# 14. Cadence Ritual

* **Daily standup:** 15 menit, fokus blocker + dependency.
* **Planning:** hari pertama sprint (validasi SP, breakdown task).
* **Review + Demo:** hari terakhir sprint.
* **Retro:** setelah review, catat action item ke sprint berikutnya.
