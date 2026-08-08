# Sprint Planning Tasks — Suzuki Sales Platform

**Document Type:** Task Breakdown / Sprint Planning Source of Truth
**Status:** Source of Truth
**Related Documents:** `../prd.md`, `../user_story.md`, `../non_functional_req.md`, `../engineering_constitution.md`, `../business_sot.md`, `../business_context.md`, `../../specs/api-contract.md`, `../../specs/frontend-spec.md`, `../../specs/db-schema.md`

---

# 1. Purpose

Dokumen ini menerjemahkan setiap user story menjadi task dan sub-task yang siap digunakan untuk sprint planning, estimation, dan development.

Setiap task merujuk pada:

* User story di `../user_story.md`.
* Requirement di `../prd.md`.
* Standard teknis di `../non_functional_req.md`.

---

# 2. How to Read

File ini dibagi berdasarkan area:

```text
business/tasks/
├── README.md         index, legend, sprint mapping
├── 00-shared.md      prerequisite / infrastructure (dikerjakan sekali)
├── 01-customer.md    CU-001 … CU-021
├── 02-sales.md       SA-001 … SA-010
├── 03-admin.md       AD-001 … AD-021
└── 04-system.md      SY-001 … SY-009
```

Setiap user story memiliki blok dengan format:

```text
## [ID] — Title (Px)
- **PRD ref:** §section
- **Backend feature:** internal/<feature>
- **Frontend feature:** src/<area>/<feature>
- **Depends on:** <task ID atau story ID>
- **Tasks:**
  1. [ID]-T1 Backend — nama task
     - [ ] [ID]-T1.1 sub-task
     - [ ] [ID]-T1.2 sub-task
  2. [ID]-T2 Frontend — nama task
     - [ ] [ID]-T2.1 sub-task
  3. [ID]-T3 Test — nama task
     - [ ] [ID]-T3.1 sub-task
```

---

# 3. Legend

## Priority & Sprint

| Priority | Sprint              | Arti                             |
| -------- | ------------------- | -------------------------------- |
| P0       | Sprint 1–4          | Must have, core sales funnel     |
| P1       | Sprint 5–6          | Important, content & enhancement |
| P2       | Backlog             | Future, tidak masuk sprint ini   |

> Mapping sprint detail (scope, POC, estimasi, kapasitas) diatur di **`sprint-plan.md`**.

## Task ID Convention

```text
[Story ID]-T[n]         = task ke-n pada story
[Story ID]-T[n].[m]     = sub-task ke-m dari task ke-n
SHD-T[n]                = shared task (00-shared.md)
```

Contoh:

```text
CU-013-T2 = task Frontend story CU-013
CU-013-T2.1 = sub-task pertama dari task tersebut
```

## Status Marking

```text
- [ ] belum dikerjakan
- [x] selesai
```

---

# 4. Sprint Mapping

> Mapping resmi (dengan POC, estimasi, urutan eksekusi) ada di **`sprint-plan.md`**. Ringkasan:

## Sprint 1 (P0 — Foundation + Catalog/Promo display)

Foundation `00-shared.md` SHD-T1–T7, T9, T10, T16 · Customer CU-001, 002, 004, 007, 008 · System SY-001, 006

## Sprint 2 (P0 — Customer conversion + System)

Foundation SHD-T8, T11, T12 · Customer CU-005, 006, 011–016, 019, 020 · System SY-002, 003, 004

## Sprint 3 (P0 — Sales)

Foundation SHD-T15 · Sales SA-001…006

## Sprint 4 (P0 — Admin)

Admin AD-001…006, 008, 009, 015, 017, 020

## Sprint 5 (P1 — Customer + System)

Foundation SHD-T13, T14, T14b · Customer CU-003, 009, 010, 017, 018 · System SY-005, 007, 008, 009

## Sprint 6 (P1 — Sales + Admin)

Sales SA-007…010 · Admin AD-007, 010…014, 016, 021

## Backlog (P2)

```text
CU-021, AD-018, AD-019
```

---

# 5. Architecture Reference

Semua task mengikuti arsitektur yang sudah dilinear:

### Backend (feature-based + layered)

```text
backend/
├── cmd/api/main.go
└── internal/
    ├── auth/  car/  variant/  stock/  promo/  voucher/
    ├── lead/  prospect/  customer/  simulation/
    ├── banner/  news/  faq/  chatbot/  notification/  sales/  admin/
    └── platform/  (database, storage, whatsapp, email, middleware, router)
```

Setiap feature:

```text
<feature>/
├── domain/        business entities + business rules
├── application/   use cases
├── repository/    persistence
└── handler/       HTTP handler + dto + validation
```

### Frontend (feature-based + layered)

```text
frontend/src/
├── customer/  (home, cars, promos, simulation, leads, news, chat)
├── sales/     (dashboard, leads, prospects, customers)
├── admin/     (dashboard, cars, variants, stock, promos, vouchers, banners, news, leads, users, faqs)
└── shared/    (components, api, lib, types)
```

Setiap feature:

```text
<feature>/
├── pages/          *.astro
├── components/     *.tsx
├── api/            *.api.ts, *.queries.ts, *.mutations.ts
├── schemas/        Zod schemas
├── types/          TypeScript types
└── utils/          feature-local helpers
```

---

# 6. Dependencies

* Semua story bergantung pada **00-shared** (scaffolding frontend, backend, database, test infra, CI).
* Backend story bergantung pada `SY-001` (validation) dan `SY-002` (authorization) untuk endpoint yang butuh input/role.
* Story yang berbagi feature menggunakan **task ID yang sama** (tidak diduplikasi). Contoh: lead feature dibangun sekali, dipakai CU-013, SA-003, AD-015, SY-003.

---

# 7. Definition of Done

Task dianggap selesai apabila memenuhi Definition of Done pada `../user_story.md` §14 dan acceptance criteria story terkait.
