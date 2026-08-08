# 01 — Customer Tasks (CU-001 … CU-021)

**Sprint:** Sprint 1 = P0 · Sprint 2 = P1 · Backlog = P2
**Depends on:** `00-shared.md` (SHD-T1 … SHD-T16)

---

## CU-001 — View Homepage (P0)

- **PRD ref:** §10, §65 · **Frontend feature:** `src/customer/home` · **Depends on:** SHD-T1, SHD-T2, SHD-T9, SHD-T10

1. **CU-001-T1 Frontend — Homepage sections**
   - [ ] CU-001-T1.1 Hero section.
   - [ ] CU-001-T1.2 Featured cars section (query `SHD-T9`).
   - [ ] CU-001-T1.3 Featured promo section (query `SHD-T10`).
   - [ ] CU-001-T1.4 Simulation CTA + Lead CTA + WhatsApp CTA.
   - [ ] CU-001-T1.5 Why choose us + Latest news + Footer.
2. **CU-001-T2 Frontend — Data wiring**
   - [ ] CU-001-T2.1 `api/home.api.ts` + `home.queries.ts` (TanStack Query).
   - [ ] CU-001-T2.2 Loading/error/empty state.
   - [ ] CU-001-T2.3 Responsive mobile-first.
3. **CU-001-T3 Test**
   - [ ] CU-001-T3.1 Unit: render sections.
   - [ ] CU-001-T3.2 E2E: homepage menampilkan car + promo aktif.

---

## CU-002 — View Car Catalog (P0)

- **PRD ref:** §11 · **Frontend feature:** `src/customer/cars` · **Depends on:** SHD-T9

1. **CU-002-T1 Frontend — Car list**
   - [ ] CU-002-T1.1 `pages/CarList.astro` + route `/mobil`.
   - [ ] CU-002-T1.2 `components/CarCard.tsx` (image, model, starting price, promo badge, CTA).
   - [ ] CU-002-T1.3 `api/car.api.ts` + `car.queries.ts`.
   - [ ] CU-002-T1.4 Empty state + loading state.
2. **CU-002-T2 Test**
   - [ ] CU-002-T2.1 Unit: CarCard render.
   - [ ] CU-002-T2.2 E2E: catalog list + navigasi ke detail.

---

## CU-003 — Filter Car Catalog (P1)

- **PRD ref:** §11 · **Frontend feature:** `src/customer/cars` · **Depends on:** CU-002, SY-001

1. **CU-003-T1 Backend — Filter params**
   - [ ] CU-003-T1.1 Extend `ListCars` use case: filter category, price range, transmission, availability.
   - [ ] CU-003-T1.2 Validation filter params di handler.
2. **CU-003-T2 Frontend — Filter UI**
   - [ ] CU-003-T2.1 `components/CarFilter.tsx` (interactive).
   - [ ] CU-003-T2.2 Wire filter ke query + query key `cars` dengan params.
   - [ ] CU-003-T2.3 Empty state ("tidak ada kendaraan sesuai filter").
3. **CU-003-T3 Test**
   - [ ] CU-003-T3.1 Integration: API filter.
   - [ ] CU-003-T3.2 Unit: CarFilter behavior.

---

## CU-004 — View Car Detail (P0)

- **PRD ref:** §12 · **Frontend feature:** `src/customer/cars` · **Depends on:** SHD-T9

1. **CU-004-T1 Frontend — Car detail page**
   - [ ] CU-004-T1.1 `pages/CarDetail.astro` + route `/mobil/{slug}`.
   - [ ] CU-004-T1.2 `components/CarGallery.tsx`, `CarSpecification.tsx`, `CarCTA.tsx`.
   - [ ] CU-004-T1.3 Tampilkan variant, price, promo, availability.
   - [ ] CU-004-T1.4 CTA: Ajukan Penawaran, Simulasi, WhatsApp.
2. **CU-004-T2 Test**
   - [ ] CU-004-T2.1 Unit: detail render.
   - [ ] CU-004-T2.2 E2E: car detail → CTA visible.

---

## CU-005 — View Vehicle Specification (P0)

- **PRD ref:** §12 · **Frontend feature:** `src/customer/cars` · **Depends on:** CU-004

1. **CU-005-T1 Frontend — Specification table**
   - [ ] CU-005-T1.1 `components/CarSpecification.tsx` data dari backend.
   - [ ] CU-005-T1.2 Fallback ketika specification tidak tersedia.
2. **CU-005-T2 Test**
   - [ ] CU-005-T2.1 Unit: table render + fallback.

---

## CU-006 — View Vehicle Promotion (P0)

- **PRD ref:** §12, §13 · **Frontend feature:** `src/customer/cars` · **Depends on:** SHD-T10

1. **CU-006-T1 Frontend — Promo on car detail**
   - [ ] CU-006-T1.1 Tampilkan promo aktif pada detail mobil.
   - [ ] CU-006-T1.2 Navigasi ke promo detail.
   - [ ] CU-006-T1.3 Promo expired tidak tampil sebagai active.
2. **CU-006-T2 Test**
   - [ ] CU-006-T2.1 Unit: active promo hanya yang valid.

---

## CU-007 — View Promotion List (P0)

- **PRD ref:** §13 · **Frontend feature:** `src/customer/promos` · **Depends on:** SHD-T10

1. **CU-007-T1 Frontend — Promo list**
   - [ ] CU-007-T1.1 `pages/PromoList.astro` + route `/promo`.
   - [ ] CU-007-T1.2 `components/PromoCard.tsx` (banner, title, period, CTA).
   - [ ] CU-007-T1.3 `api/promo.api.ts` + `promo.queries.ts`.
   - [ ] CU-007-T1.4 Tampilkan hanya `ACTIVE` (dan `SCHEDULED` jika dikonfigurasi).
2. **CU-007-T2 Test**
   - [ ] CU-007-T2.1 Unit: expired promo tidak muncul.

---

## CU-008 — View Promotion Detail (P0)

- **PRD ref:** §13, §17 · **Frontend feature:** `src/customer/promos` · **Depends on:** SHD-T10

1. **CU-008-T1 Frontend — Promo detail page**
   - [ ] CU-008-T1.1 `pages/PromoDetail.astro` + route `/promo/{slug}`.
   - [ ] CU-008-T1.2 Tampilkan benefit, applicable vehicles, periode, terms, CTA.
   - [ ] CU-008-T1.3 Countdown + voucher **display-only** (data dari backend; interaksi countdown & validitas voucher dikerjakan di CU-009/CU-010).
   - [ ] CU-008-T1.4 Disclaimer simulation jika ada.
2. **CU-008-T2 Test**
   - [ ] CU-008-T2.1 Unit: detail render.

---

## CU-009 — View Promotion Countdown (P1)

- **PRD ref:** §14 · **Frontend feature:** `src/customer/promos` · **Depends on:** CU-008

1. **CU-009-T1 Frontend — Countdown**
   - [ ] CU-009-T1.1 `components/Countdown.tsx` interactive (berfungsi penuh; CU-008 hanya display data).
   - [ ] CU-009-T1.2 `ACTIVE` → countdown ke end date; `SCHEDULED` → countdown ke start date.
   - [ ] CU-009-T1.3 Berhenti saat `EXPIRED`; source waktu dari server.
2. **CU-009-T2 Test**
   - [ ] CU-009-T2.1 Unit: countdown math + state.

---

## CU-010 — View Voucher (P1)

- **PRD ref:** §15 · **Frontend feature:** `src/customer/promos` · **Depends on:** SHD-T10

1. **CU-010-T1 Frontend — Voucher display**
   - [ ] CU-010-T1.1 Tampilkan voucher valid pada promo detail.
   - [ ] CU-010-T1.2 Copy action jika UI menyediakan.
   - [ ] CU-010-T1.3 Voucher expired/inactive tidak tampil sebagai valid.
2. **CU-010-T2 Test**
   - [ ] CU-010-T2.1 Unit: voucher validity.

---

## CU-011 — Start Vehicle Simulation (P0)

- **PRD ref:** §16, §17 · **Frontend feature:** `src/customer/simulation` · **Depends on:** SHD-T12

1. **CU-011-T1 Frontend — Simulation form**
   - [ ] CU-011-T1.1 `components/SimulationForm.tsx` interactive.
   - [ ] CU-011-T1.2 Input: vehicle, variant, DP, tenor.
   - [ ] CU-011-T1.3 `api/simulation.api.ts` + `simulation.mutations.ts`.
   - [ ] CU-011-T1.4 Result: price, DP, estimasi cicilan, tenor + disclaimer.
2. **CU-011-T2 Test**
   - [ ] CU-011-T2.1 Unit: form validation.
   - [ ] CU-011-T2.2 E2E: simulation → result.

---

## CU-012 — Submit Simulation (P0)

- **PRD ref:** §16, §61 · **Frontend feature:** `src/customer/simulation` · **Depends on:** CU-011, SHD-T11

1. **CU-012-T1 Frontend — Simulation to Lead**
   - [ ] CU-012-T1.1 Lanjut dari result ke Lead Form (context simulation dibawa).
   - [ ] CU-012-T1.2 Vehicle data tidak perlu diinput ulang.
   - [ ] CU-012-T1.3 Hasil simulation terasosiasi ke Lead (simulation reference).
2. **CU-012-T2 Test**
   - [ ] CU-012-T2.1 E2E: simulation → lead form terisi.

---

## CU-013 — Submit Lead (P0)

- **PRD ref:** §18, §19, §20, §65 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/customer/leads` · **Depends on:** SHD-T11, SY-001, SY-003

1. **CU-013-T1 Backend — CreateLead use case**
   - [ ] CU-013-T1.1 `domain`: Lead entity + source (canonical) + FK lookup.
   - [ ] CU-013-T1.2 `application`: CreateLead + idempotency hook.
   - [ ] CU-013-T1.3 `repository`: insert lead + source + timestamp.
   - [ ] CU-013-T1.4 `handler`: `POST /api/v1/leads` + dto + response.
2. **CU-013-T2 Frontend — Lead form**
   - [ ] CU-013-T2.1 `components/LeadForm.tsx` interactive.
   - [ ] CU-013-T2.2 Fields: name, WhatsApp, email, vehicle, variant, promo, message.
   - [ ] CU-013-T2.3 `api/lead.api.ts` + `lead.mutations.ts`.
   - [ ] CU-013-T2.4 Success state + WhatsApp CTA.
3. **CU-013-T3 Test**
   - [ ] CU-013-T3.1 Unit: CreateLead use case.
   - [ ] CU-013-T3.2 Integration: `POST /leads`.
   - [ ] CU-013-T3.3 E2E: Journey A (homepage → detail → lead).

---

## CU-014 — Validate Lead Form (P0)

- **PRD ref:** §20, §55 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/customer/leads` · **Depends on:** CU-013, SY-001

1. **CU-014-T1 Frontend — Validation**
   - [ ] CU-014-T1.1 Zod schema lead form (name, WhatsApp format, email format).
   - [ ] CU-014-T1.2 Error dekat field + submit disabled saat invalid.
   - [ ] CU-014-T1.3 Backend tetap validasi (bukan hanya frontend).
2. **CU-014-T2 Test**
   - [ ] CU-014-T2.1 Unit: schema validation.

---

## CU-015 — Prevent Duplicate Lead Submission (P0)

- **PRD ref:** §21 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/customer/leads` · **Depends on:** SY-003

1. **CU-015-T1 Frontend — Submission guard**
   - [ ] CU-015-T1.1 Button disabled selama request berjalan.
   - [ ] CU-015-T1.2 Multiple rapid clicks tidak menghasilkan duplicate request.
2. **CU-015-T2 Test**
   - [ ] CU-015-T2.1 E2E: double click → single lead.

---

## CU-016 — Contact Sales via WhatsApp (P0)

- **PRD ref:** §16, §65 · `non_functional_req.md` §34 · **Frontend feature:** `src/customer/leads`, `src/customer/cars`, `src/customer/promos`, `src/customer/simulation` · **Depends on:** SHD-T5

1. **CU-016-T1 Frontend — WhatsApp CTA**
   - [ ] CU-016-T1.1 `components/WhatsAppCTA.tsx` (deep link `wa.me`).
   - [ ] CU-016-T1.2 Context message dinamis (vehicle/variant/promo/simulation).
   - [ ] CU-016-T1.3 CTA di: car detail, promo detail, simulation, lead success.
2. **CU-016-T2 Test**
   - [ ] CU-016-T2.1 Unit: message template.

---

## CU-017 — View News (P1)

- **PRD ref:** §32 · **Frontend feature:** `src/customer/news` · **Depends on:** SHD-T13

1. **CU-017-T1 Frontend — News list + detail**
   - [ ] CU-017-T1.1 `pages/NewsList.astro` + `pages/ArticleDetail.astro`.
   - [ ] CU-017-T1.2 `components/NewsCard.tsx`.
   - [ ] CU-017-T1.3 `api/news.api.ts` + `news.queries.ts`.
2. **CU-017-T2 Test**
   - [ ] CU-017-T2.1 Unit: card render.

---

## CU-018 — Use Chatbot (P1)

- **PRD ref:** §33 · **Backend feature:** `internal/chatbot` · **Frontend feature:** `src/customer/chat` · **Depends on:** SHD-T14b

1. **CU-018-T1 Backend — Chat endpoint**
   - [ ] CU-018-T1.1 `POST /api/v1/chat` jawab FAQ predefined.
   - [ ] CU-018-T1.2 Fallback: arahkan ke WhatsApp.
2. **CU-018-T2 Frontend — Chat widget**
   - [ ] CU-018-T2.1 `components/ChatWidget.tsx` interactive (floating button).
   - [ ] CU-018-T2.2 `api/chat.api.ts` + `chat.mutations.ts`.
3. **CU-018-T3 Test**
   - [ ] CU-018-T3.1 Unit: intent → answer.

---

## CU-019 — Mobile Experience (P0)

- **PRD ref:** §10, §53 · **Cross-cutting** · **Depends on:** seluruh customer story

1. **CU-019-T1 QA — Mobile audit**
   - [ ] CU-019-T1.1 Audit semua customer pages di mobile (responsive, touch target).
   - [ ] CU-019-T1.2 Form nyaman, image tidak overflow, navigasi berfungsi.
   - [ ] CU-019-T1.3 Critical funnel selesai di mobile (E2E).

---

## CU-020 — SEO Friendly Pages (P0)

- **PRD ref:** §52 · `non_functional_req.md` §36 · **Cross-cutting**

1. **CU-020-T1 Frontend — SEO base**
   - [ ] CU-020-T1.1 Meta title, description, canonical, Open Graph per halaman.
   - [ ] CU-020-T1.2 Semantic URL (`/mobil/{slug}`, `/promo/{slug}`).
   - [ ] CU-020-T1.3 Sitemap + robots.txt.
   - [ ] CU-020-T1.4 Structured data (car, promo) jika applicable.
2. **CU-020-T2 Test**
   - [ ] CU-020-T2.1 Verify pre-rendered HTML (SSR/static).

---

## CU-021 — Landing Page (P2) — Backlog

- **PRD ref:** §4 (P2 note), §19 · **Frontend feature:** `src/customer/landing` · **Backend feature:** `internal/campaign` (future) · **Depends on:** CU-013, CU-016

1. **CU-021-T1 Backend — Campaign landing support**
   - [ ] CU-021-T1.1 Content type/endpoint landing page.
   - [ ] CU-021-T1.2 Source `Landing Page` pada lead (mendukung source yang sudah ada).
2. **CU-021-T2 Frontend — Landing page**
   - [ ] CU-021-T2.1 `pages/Landing.astro` + route per campaign.
   - [ ] CU-021-T2.2 Banner, offer, CTA, lead form.
3. **CU-021-T3 Test**
   - [ ] CU-021-T3.1 E2E: campaign → lead source Landing Page.
