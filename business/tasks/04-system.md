# 04 — System Tasks (SY-001 … SY-009)

**Sprint:** Sprint 1 = P0 · Sprint 2 = P1
**Depends on:** `00-shared.md`, khususnya SHD-T5 (middleware), SHD-T6 (database), SHD-T11 (lead), SHD-T10 (promo/voucher)

---

## SY-001 — Validate Backend Input (P0)

- **PRD ref:** §55, §20 · **Backend feature:** semua feature · **Depends on:** SHD-T5

1. **SY-001-T1 Backend — Validation standard**
   - [ ] SY-001-T1.1 Structured error standard (`error.code`, `error.message`, `error.details`).
   - [ ] SY-001-T1.2 Backend validation semua input (tidak bergantung frontend).
   - [ ] SY-001-T1.3 HTTP status sesuai semantic (400/401/403/404/409/422/429).
2. **SY-001-T2 Test**
   - [ ] SY-001-T2.1 Integration: invalid request → structured error.

---

## SY-002 — Enforce Authorization (P0)

- **PRD ref:** §35, §36, §55 · `non_functional_req.md` §23 · **Backend feature:** `internal/auth`, semua admin/sales endpoint · **Depends on:** SHD-T8

1. **SY-002-T1 Backend — Role-based auth**
   - [ ] SY-002-T1.1 Middleware role check (ADMIN/SALES).
   - [ ] SY-002-T1.2 Public endpoint tanpa auth (cars, promos, news, faqs, leads POST).
   - [ ] SY-002-T1.3 Admin/Sales endpoint protected; role salah ditolak.
2. **SY-002-T2 Test**
   - [ ] SY-002-T2.1 Integration: unauthorized ditolak; role salah ditolak.

---

## SY-003 — Handle Lead Idempotency (P0)

- **PRD ref:** §21 · **Backend feature:** `internal/lead` · **Depends on:** SHD-T11

1. **SY-003-T1 Backend — Idempotency**
   - [ ] SY-003-T1.1 Implementasi idempotency key (request id/client-generated).
   - [ ] SY-003-T1.2 Repeated identical request tidak menghasilkan duplicate lead.
2. **SY-003-T2 Test**
   - [ ] SY-003-T2.1 Unit: idempotency logic.
   - [ ] SY-003-T2.2 Integration: double submit → satu lead.

---

## SY-004 — Track Lead Source (P0)

- **PRD ref:** §19 · `business_context.md` §6 · **Backend feature:** `internal/lead` · **Depends on:** SHD-T11

1. **SY-004-T1 Backend — Source tracking**
   - [ ] SY-004-T1.1 Source tersimpan bersama Lead (canonical list: Homepage, Product Detail, Promo, Simulation, Landing Page, Campaign, Chat, Other).
   - [ ] SY-004-T1.2 Source divalidasi terhadap canonical list.
2. **SY-004-T2 Test**
   - [ ] SY-004-T2.1 Unit: source validation.
   - [ ] SY-004-T2.2 Integration: lead menyimpan source benar.

---

## SY-005 — Track Analytics Events (P1)

- **PRD ref:** §51 · **Cross-cutting** · **Depends on:** SHD-T1

1. **SY-005-T1 Frontend — Analytics events**
   - [ ] SY-005-T1.1 Integrasi **Plausible** (script + `PLAUSIBLE_DOMAIN`).
   - [ ] SY-005-T1.2 Events: `page_view`, `car_view`, `promo_view`, `simulation_started`, `simulation_completed`, `lead_form_started`, `lead_created`, `whatsapp_clicked`, `voucher_viewed`.
   - [ ] SY-005-T1.3 Event `lead_created` sebagai conversion utama.
   - [ ] SY-005-T1.4 Analytics tidak menggantikan database Lead.
2. **SY-005-T2 Test**
   - [ ] SY-005-T2.1 E2E: journey mengirim event benar.

---

## SY-006 — Handle Expired Promotion (P0)

- **PRD ref:** §14 · `business_context.md` §18 · **Backend feature:** `internal/promo` · **Depends on:** SHD-T10

1. **SY-006-T1 Backend — Promo state**
   - [ ] SY-006-T1.1 State ditentukan dari current time vs start/end date.
   - [ ] SY-006-T1.2 DRAFT/SCHEDULED/ACTIVE/EXPIRED/INACTIVE tidak bisa salah dianggap ACTIVE.
2. **SY-006-T2 Test**
   - [ ] SY-006-T2.1 Unit: boundary date (start/end).
   - [ ] SY-006-T2.2 Integration: expired promo tidak active.

---

## SY-007 — Handle Expired Voucher (P1)

- **PRD ref:** §15 · `business_context.md` §19 · **Backend feature:** `internal/voucher` · **Depends on:** SHD-T10

1. **SY-007-T1 Backend — Voucher validity**
   - [ ] SY-007-T1.1 Voucher invalid jika: disabled, sebelum start, setelah end, melebihi usage limit.
2. **SY-007-T2 Test**
   - [ ] SY-007-T2.1 Unit: semua kondisi invalid.

---

## SY-008 — Notify Sales of New Lead (P1)

- **PRD ref:** §50 · **Backend feature:** `internal/notification`, `internal/lead` · **Frontend feature:** `src/sales/dashboard` · **Depends on:** SHD-T11, SA-002

1. **SY-008-T1 Backend — Notification**
   - [ ] SY-008-T1.1 Buat notification ketika Lead baru tersimpan (name, vehicle, source, waktu).
   - [ ] SY-008-T1.2 Notification tampil di Sales Dashboard.
   - [ ] SY-008-T1.3 Read/unread state.
   - [ ] SY-008-T1.4 Kegagalan notification tidak menghalangi penyimpanan Lead (non-blocking).
2. **SY-008-T2 Frontend — Notification UI**
   - [ ] SY-008-T2.1 Notification bell/list di Sales Dashboard.
   - [ ] SY-008-T2.2 Mark as read.
3. **SY-008-T3 Test**
   - [ ] SY-008-T3.1 Integration: create lead → notification muncul.

---

## SY-009 — Track Audit Metadata (P1)

- **PRD ref:** §60 · **Backend feature:** semua feature data penting · **Depends on:** SHD-T6

1. **SY-009-T1 Backend — Audit metadata**
   - [ ] SY-009-T1.1 Metadata `created_by`, `created_at`, `updated_by`, `updated_at` pada promo, price, stock, voucher.
   - [ ] SY-009-T1.2 Tersimpan pada data terkait atau audit record.
2. **SY-009-T2 Test**
   - [ ] SY-009-T2.1 Integration: perubahan menyimpan metadata.
