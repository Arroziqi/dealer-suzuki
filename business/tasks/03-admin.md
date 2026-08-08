# 03 — Admin Tasks (AD-001 … AD-021)

**Sprint:** Sprint 1 = P0 · Sprint 2 = P1 · Backlog = P2
**Depends on:** `00-shared.md`, auth (`SHD-T8`), feature foundations (`SHD-T9` … `SHD-T15`)

---

## AD-001 — Admin Login (P0)

- **PRD ref:** §35 · **Backend feature:** `internal/auth` · **Frontend feature:** `src/admin/auth` · **Depends on:** SHD-T8

1. **AD-001-T1 Frontend — Login page**
   - [ ] AD-001-T1.1 `pages/Login.astro` + `components/LoginForm.tsx`.
   - [ ] AD-001-T1.2 `api/auth.api.ts` + `auth.mutations.ts`.
   - [ ] AD-001-T1.3 Error invalid credential + guard route.
2. **AD-001-T2 Test**
   - [ ] AD-001-T2.1 Integration: login API.
   - [ ] AD-001-T2.2 E2E: login → dashboard.

---

## AD-002 — View Admin Dashboard (P0)

- **PRD ref:** §26 · **Backend feature:** `internal/admin` · **Frontend feature:** `src/admin/dashboard` · **Depends on:** SHD-T15

1. **AD-002-T1 Backend — Dashboard summary**
   - [ ] AD-002-T1.1 Summary: total cars, active promos, new leads, active vouchers, stock summary.
   - [ ] AD-002-T1.2 `GET /api/v1/admin/dashboard/summary`.
2. **AD-002-T2 Frontend — Dashboard page**
   - [ ] AD-002-T2.1 `pages/Dashboard.astro` + summary cards.
   - [ ] AD-002-T2.2 `api/dashboard.api.ts` + `dashboard.queries.ts`.
3. **AD-002-T3 Test**
   - [ ] AD-002-T3.1 Integration: summary API.

---

## AD-003 — Create Car (P0)

- **PRD ref:** §27 · **Backend feature:** `internal/car` · **Frontend feature:** `src/admin/cars` · **Depends on:** SHD-T9

1. **AD-003-T1 Backend — Create car**
   - [ ] AD-003-T1.1 `POST /api/v1/admin/cars` (model, description, images, specs, category, status).
   - [ ] AD-003-T1.2 Validation + upload image (object storage).
   - [ ] AD-003-T1.3 Content status DRAFT/PUBLISHED.
2. **AD-003-T2 Frontend — Car form**
   - [ ] AD-003-T2.1 `pages/CarCreate.astro` + `components/CarForm.tsx`.
   - [ ] AD-003-T2.2 `api/car.api.ts` + `car.mutations.ts` (admin).
   - [ ] AD-003-T2.3 Upload image component.
3. **AD-003-T3 Test**
   - [ ] AD-003-T3.1 Integration: create API.
   - [ ] AD-003-T3.2 Unit: schema.

---

## AD-004 — Update Car (P0)

- **PRD ref:** §27 · **Backend feature:** `internal/car` · **Frontend feature:** `src/admin/cars` · **Depends on:** AD-003

1. **AD-004-T1 Backend — Update car**
   - [ ] AD-004-T1.1 `PATCH /api/v1/admin/cars/{id}` (name, description, image, spec, category, status).
2. **AD-004-T2 Frontend — Edit page**
   - [ ] AD-004-T2.1 `pages/CarEdit.astro` + prefill data.
   - [ ] AD-004-T2.2 Update mutation + invalidasi query.
3. **AD-004-T3 Test**
   - [ ] AD-004-T3.1 Integration: update reflected di public page.

---

## AD-005 — Archive Car (P0)

- **PRD ref:** §27 · **Backend feature:** `internal/car` · **Frontend feature:** `src/admin/cars` · **Depends on:** AD-003

1. **AD-005-T1 Backend — Archive**
   - [ ] AD-005-T1.1 Soft delete/archive (tidak muncul sebagai active, historical reference tetap).
2. **AD-005-T2 Frontend — Archive action**
   - [ ] AD-005-T2.1 Archive button + konfirmasi.
3. **AD-005-T3 Test**
   - [ ] AD-005-T3.1 Integration: archived car tidak muncul di public.

---

## AD-006 — Manage Vehicle Variant (P0)

- **PRD ref:** §28 · **Backend feature:** `internal/variant` · **Frontend feature:** `src/admin/variants` · **Depends on:** SHD-T9

1. **AD-006-T1 Backend — Variant CRUD**
   - [ ] AD-006-T1.1 Create/update variant, set price, spec, availability, assign ke car.
   - [ ] AD-006-T1.2 Endpoint `POST/PATCH /api/v1/admin/variants`.
2. **AD-006-T2 Frontend — Variant management**
   - [ ] AD-006-T2.1 `pages/VariantList.astro` + `components/VariantForm.tsx`.
   - [ ] AD-006-T2.2 `api/variant.api.ts` + mutations.
3. **AD-006-T3 Test**
   - [ ] AD-006-T3.1 Integration: CRUD.

---

## AD-007 — Manage Stock Status (P1)

- **PRD ref:** §29 · **Backend feature:** `internal/stock` · **Frontend feature:** `src/admin/stock` · **Depends on:** SHD-T9

1. **AD-007-T1 Backend — Stock status**
   - [ ] AD-007-T1.1 Update `AVAILABLE`/`LIMITED`/`OUT_OF_STOCK`.
   - [ ] AD-007-T1.2 Endpoint `PATCH /api/v1/admin/stock/{id}`.
2. **AD-007-T2 Frontend — Stock management**
   - [ ] AD-007-T2.1 `pages/StockList.astro` + status selector.
   - [ ] AD-007-T2.2 `api/stock.api.ts` + mutations.
3. **AD-007-T3 Test**
   - [ ] AD-007-T3.1 Integration: status reflected di public.

---

## AD-008 — Create Promotion (P0)

- **PRD ref:** §13, §30 · **Backend feature:** `internal/promo` · **Frontend feature:** `src/admin/promos` · **Depends on:** SHD-T10

1. **AD-008-T1 Backend — Create promo**
   - [ ] AD-008-T1.1 `POST /api/v1/admin/promos` (title, description, banner, benefit, start/end, applicable vehicles, terms, CTA).
   - [ ] AD-008-T1.2 Simpan sebagai DRAFT.
2. **AD-008-T2 Frontend — Promo form**
   - [ ] AD-008-T2.1 `pages/PromoCreate.astro` + `components/PromoForm.tsx`.
   - [ ] AD-008-T2.2 `api/promo.api.ts` + `promo.mutations.ts` (admin).
3. **AD-008-T3 Test**
   - [ ] AD-008-T3.1 Integration: create + draft.

---

## AD-009 — Publish Promotion (P0)

- **PRD ref:** §30, §14 · **Backend feature:** `internal/promo` · **Frontend feature:** `src/admin/promos` · **Depends on:** AD-008

1. **AD-009-T1 Backend — Publish**
   - [ ] AD-009-T1.1 Publish/unpublish promo.
   - [ ] AD-009-T1.2 Promo sebelum start date tidak ACTIVE; setelah end date tidak ACTIVE.
2. **AD-009-T2 Frontend — Publish action**
   - [ ] AD-009-T2.1 Publish toggle + status badge.
3. **AD-009-T3 Test**
   - [ ] AD-009-T3.1 Integration: publish → tampil public.
   - [ ] AD-009-T3.2 E2E: admin create → publish → tampil.

---

## AD-010 — Unpublish Promotion (P1)

- **PRD ref:** §30 · **Backend feature:** `internal/promo` · **Frontend feature:** `src/admin/promos` · **Depends on:** AD-009

1. **AD-010-T1 Backend — Unpublish**
   - [ ] AD-010-T1.1 Unpublish → tidak tampil sebagai active; historical lead tetap reference.
2. **AD-010-T2 Test**
   - [ ] AD-010-T2.1 Integration: unpublish.

---

## AD-011 — Generate Voucher (P1)

- **PRD ref:** §15, §30 · **Backend feature:** `internal/voucher` · **Frontend feature:** `src/admin/vouchers` · **Depends on:** SHD-T10

1. **AD-011-T1 Backend — Generate voucher**
   - [ ] AD-011-T1.1 Generate code unique terkait promo.
   - [ ] AD-011-T1.2 Fields: code, promo, start/end, status, usage limit.
2. **AD-011-T2 Frontend — Voucher form**
   - [ ] AD-011-T2.1 `pages/VoucherCreate.astro` + `components/VoucherForm.tsx`.
   - [ ] AD-011-T2.2 `api/voucher.api.ts` + mutations.
3. **AD-011-T3 Test**
   - [ ] AD-011-T3.1 Unit: uniqueness.

---

## AD-012 — Manage Voucher (P1)

- **PRD ref:** §15 · **Backend feature:** `internal/voucher` · **Frontend feature:** `src/admin/vouchers` · **Depends on:** AD-011

1. **AD-012-T1 Backend — Voucher management**
   - [ ] AD-012-T1.1 View, enable/disable, update validity.
   - [ ] AD-012-T1.2 Expired voucher tidak valid.
2. **AD-012-T2 Frontend — Voucher list**
   - [ ] AD-012-T2.1 `pages/VoucherList.astro` + toggle status.
3. **AD-012-T3 Test**
   - [ ] AD-012-T3.1 Integration: expired tidak valid.

---

## AD-013 — Create Banner (P1)

- **PRD ref:** §31 · **Backend feature:** `internal/banner` · **Frontend feature:** `src/admin/banners` · **Depends on:** SHD-T13

1. **AD-013-T1 Backend — Banner CRUD**
   - [ ] AD-013-T1.1 Create banner (image, title, CTA, destination, active period, enable/disable).
   - [ ] AD-013-T1.2 Endpoint `POST/PATCH /api/v1/admin/banners`.
2. **AD-013-T2 Frontend — Banner management**
   - [ ] AD-013-T2.1 `pages/BannerList.astro` + `components/BannerForm.tsx`.
   - [ ] AD-013-T2.2 Upload image.
3. **AD-013-T3 Test**
   - [ ] AD-013-T3.1 Integration: CRUD.

---

## AD-014 — Manage News (P1)

- **PRD ref:** §32 · **Backend feature:** `internal/news` · **Frontend feature:** `src/admin/news` · **Depends on:** SHD-T13

1. **AD-014-T1 Backend — News CRUD**
   - [ ] AD-014-T1.1 Create/edit/draft/publish/unpublish/archive.
   - [ ] AD-014-T1.2 Fields: title, slug, thumbnail, content, author, publish date, SEO metadata.
   - [ ] AD-014-T1.3 Endpoint `POST/PATCH /api/v1/admin/news`.
2. **AD-014-T2 Frontend — News management**
   - [ ] AD-014-T2.1 `pages/NewsList.astro` + `components/ArticleForm.tsx`.
   - [ ] AD-014-T2.2 `api/news.api.ts` + mutations.
3. **AD-014-T3 Test**
   - [ ] AD-014-T3.1 Integration: CRUD + publish.

---

## AD-015 — View Leads (P0)

- **PRD ref:** §23, §26 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/admin/leads` · **Depends on:** SHD-T11

1. **AD-015-T1 Backend — Lead list API**
   - [ ] AD-015-T1.1 `GET /api/v1/admin/leads` (pagination).
   - [ ] AD-015-T1.2 Kolom: name, WhatsApp, email, vehicle, variant, promo, source, sales, status, created date.
2. **AD-015-T2 Frontend — Lead list page**
   - [ ] AD-015-T2.1 `pages/LeadList.astro` + `components/LeadTable.tsx`.
   - [ ] AD-015-T2.2 `api/lead.api.ts` + `lead.queries.ts` (admin context).
3. **AD-015-T3 Test**
   - [ ] AD-015-T3.1 Integration: list + auth admin only.

---

## AD-016 — Filter Leads (P1)

- **PRD ref:** §23 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/admin/leads` · **Depends on:** AD-015

1. **AD-016-T1 Backend — Filter**
   - [ ] AD-016-T1.1 Filter: status, vehicle, promo, source, sales, date range.
2. **AD-016-T2 Frontend — Filter UI**
   - [ ] AD-016-T2.1 `components/LeadFilter.tsx`.
   - [ ] AD-016-T2.2 Wire ke query.
3. **AD-016-T3 Test**
   - [ ] AD-016-T3.1 Integration: filter API.

---

## AD-017 — View Lead Detail as Admin (P0)

- **PRD ref:** §23 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/admin/leads` · **Depends on:** AD-015

1. **AD-017-T1 Backend — Lead detail API**
   - [ ] AD-017-T1.1 `GET /api/v1/admin/leads/{id}` (customer data, vehicle, promo, simulation, source, status, assigned sales, timeline, notes).
2. **AD-017-T2 Frontend — Lead detail page**
   - [ ] AD-017-T2.1 `pages/LeadDetail.astro` + `components/LeadDetail.tsx`.
3. **AD-017-T3 Test**
   - [ ] AD-017-T3.1 Integration: detail API.

---

## AD-018 — Manage Sales (P2) — Backlog

- **PRD ref:** §5.3, §25 · **Backend feature:** `internal/auth`, `internal/sales` · **Frontend feature:** `src/admin/users` · **Depends on:** AD-001, SHD-T8

1. **AD-018-T1 Backend — Sales account management**
   - [ ] AD-018-T1.1 Create/activate/deactivate Sales account.
   - [ ] AD-018-T1.2 Deactivated Sales tidak dapat login.
2. **AD-018-T2 Frontend — User management**
   - [ ] AD-018-T2.1 `pages/SalesList.astro` + `components/SalesForm.tsx`.
   - [ ] AD-018-T2.2 `api/user.api.ts` + mutations.
3. **AD-018-T3 Test**
   - [ ] AD-018-T3.1 Integration: deactivate → login gagal.

---

## AD-019 — Assign Lead to Sales (P2) — Backlog

- **PRD ref:** §25 · **Backend feature:** `internal/lead`, `internal/sales` · **Frontend feature:** `src/admin/leads` · **Depends on:** AD-017, AD-018

1. **AD-019-T1 Backend — Assignment**
   - [ ] AD-019-T1.1 Assign lead ke Sales; tersimpan; riwayat perubahan.
2. **AD-019-T2 Frontend — Assign UI**
   - [ ] AD-019-T2.1 Assign selector di lead detail.
3. **AD-019-T3 Test**
   - [ ] AD-019-T3.1 Integration: assigned sales melihat lead.

---

## AD-020 — Manage Customer-facing Content (P0)

- **PRD ref:** §59 · **Cross-cutting (CMS)** · **Depends on:** AD-003, AD-008, AD-013, AD-014

1. **AD-020-T1 QA — CMS acceptance**
   - [ ] AD-020-T1.1 Semua perubahan content (cars, variants, promos, vouchers, banners, news) tidak butuh code deployment.
   - [ ] AD-020-T1.2 Perubahan tampil di public setelah publish/update sesuai workflow.

---

## AD-021 — Manage FAQ (P1)

- **PRD ref:** §33 · **Backend feature:** `internal/faq` · **Frontend feature:** `src/admin/faqs`, `src/customer/faq` · **Depends on:** SHD-T14

1. **AD-021-T1 Backend — FAQ CRUD**
   - [ ] AD-021-T1.1 Create/edit/draft/publish/unpublish/archive FAQ.
   - [ ] AD-021-T1.2 Fields: question, answer, category, order, publish status.
   - [ ] AD-021-T1.3 Endpoint `POST/PATCH /api/v1/admin/faqs` + `GET /api/v1/faqs` (public).
2. **AD-021-T2 Frontend — FAQ management + public page**
   - [ ] AD-021-T2.1 `pages/FaqList.astro` + `components/FaqForm.tsx`.
   - [ ] AD-021-T2.2 Public `pages/Faq.astro`.
3. **AD-021-T3 Test**
   - [ ] AD-021-T3.1 Integration: published FAQ tampil public.
