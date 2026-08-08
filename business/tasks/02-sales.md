# 02 — Sales Tasks (SA-001 … SA-010)

**Sprint:** Sprint 1 = P0 · Sprint 2 = P1
**Depends on:** `00-shared.md`, auth (`SHD-T8`), lead (`SHD-T11`), sales/admin (`SHD-T15`)

---

## SA-001 — Sales Login (P0)

- **PRD ref:** §36 · **Backend feature:** `internal/auth` · **Frontend feature:** `src/sales/auth` · **Depends on:** SHD-T8

1. **SA-001-T1 Frontend — Login page**
   - [ ] SA-001-T1.1 `pages/Login.astro` + `components/LoginForm.tsx`.
   - [ ] SA-001-T1.2 `api/auth.api.ts` + `auth.mutations.ts`.
   - [ ] SA-001-T1.3 Error state credential invalid.
   - [ ] SA-001-T1.4 Guard route: tanpa auth tidak bisa akses dashboard.
2. **SA-001-T2 Test**
   - [ ] SA-001-T2.1 Integration: login API.
   - [ ] SA-001-T2.2 E2E: login → dashboard.

---

## SA-002 — View Sales Dashboard (P0)

- **PRD ref:** §23 · **Backend feature:** `internal/sales`, `internal/lead` · **Frontend feature:** `src/sales/dashboard` · **Depends on:** SHD-T15, SHD-T11

1. **SA-002-T1 Backend — Dashboard summary**
   - [ ] SA-002-T1.1 Summary: new, contacted, follow-up, qualified, converted leads.
   - [ ] SA-002-T1.2 `GET /api/v1/sales/dashboard/summary`.
2. **SA-002-T2 Frontend — Dashboard page**
   - [ ] SA-002-T2.1 `pages/Dashboard.astro` + summary cards.
   - [ ] SA-002-T2.2 `api/dashboard.api.ts` + `dashboard.queries.ts`.
3. **SA-002-T3 Test**
   - [ ] SA-002-T3.1 Integration: summary API.

---

## SA-003 — View Lead List (P0)

- **PRD ref:** §23 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/sales/leads` · **Depends on:** SHD-T11

1. **SA-003-T1 Backend — Lead list API**
   - [ ] SA-003-T1.1 `GET /api/v1/sales/leads` (pagination + filter status).
   - [ ] SA-003-T1.2 Kolom: name, WhatsApp, vehicle, promo, source, status, created date.
2. **SA-003-T2 Frontend — Lead list page**
   - [ ] SA-003-T2.1 `pages/LeadList.astro` + `components/LeadTable.tsx`.
   - [ ] SA-003-T2.2 `api/lead.api.ts` + `lead.queries.ts` (sales context).
   - [ ] SA-003-T2.3 Loading + empty state.
3. **SA-003-T3 Test**
   - [ ] SA-003-T3.1 Integration: list API + auth.

---

## SA-004 — View Lead Detail (P0)

- **PRD ref:** §23 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/sales/leads` · **Depends on:** SA-003

1. **SA-004-T1 Backend — Lead detail API**
   - [ ] SA-004-T1.1 `GET /api/v1/sales/leads/{id}` (customer info, vehicle, promo, simulation, source, status, notes).
2. **SA-004-T2 Frontend — Lead detail page**
   - [ ] SA-004-T2.1 `pages/LeadDetail.astro`.
   - [ ] SA-004-T2.2 `components/LeadDetail.tsx`.
3. **SA-004-T3 Test**
   - [ ] SA-004-T3.1 Integration: detail API.

---

## SA-005 — Contact Lead via WhatsApp (P0)

- **PRD ref:** §23, §24 · `non_functional_req.md` §34 · **Frontend feature:** `src/sales/leads` · **Depends on:** SA-004

1. **SA-005-T1 Frontend — WhatsApp CTA sales**
   - [ ] SA-005-T1.1 CTA WhatsApp di lead detail (nomor customer sebagai destination).
   - [ ] SA-005-T1.2 Message template dengan context lead.
2. **SA-005-T2 Test**
   - [ ] SA-005-T2.1 Unit: deep link message.

---

## SA-006 — Update Lead Status (P0)

- **PRD ref:** §22, §24, §49 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/sales/leads` · **Depends on:** SHD-T11

1. **SA-006-T1 Backend — Status update**
   - [ ] SA-006-T1.1 `PATCH /api/v1/sales/leads/{id}/status`.
   - [ ] SA-006-T1.2 Validasi allowed transition (NEW/CONTACTED/FOLLOW_UP/QUALIFIED/CONVERTED/CLOSED).
   - [ ] SA-006-T1.3 Reject invalid transition.
2. **SA-006-T2 Frontend — Status control**
   - [ ] SA-006-T2.1 `components/LeadStatusBadge.tsx`.
   - [ ] SA-006-T2.2 Status dropdown + update mutation + invalidasi query.
3. **SA-006-T3 Test**
   - [ ] SA-006-T3.1 Unit: transition rules.
   - [ ] SA-006-T3.2 Integration: invalid transition 4xx.

---

## SA-007 — Add Sales Note (P1)

- **PRD ref:** §23, §24 · **Backend feature:** `internal/lead` (notes) · **Frontend feature:** `src/sales/leads` · **Depends on:** SA-004

1. **SA-007-T1 Backend — Note CRUD**
   - [ ] SA-007-T1.1 `POST /api/v1/sales/leads/{id}/notes`.
   - [ ] SA-007-T1.2 Note: author + timestamp; unauthorized tidak bisa ubah.
2. **SA-007-T2 Frontend — Note UI**
   - [ ] SA-007-T2.1 `components/LeadNotes.tsx` (list + add).
3. **SA-007-T3 Test**
   - [ ] SA-007-T3.1 Integration: note create + auth check.

---

## SA-008 — Track Lead Timeline (P1)

- **PRD ref:** §23 · **Backend feature:** `internal/lead` · **Frontend feature:** `src/sales/leads` · **Depends on:** SA-004, SA-006

1. **SA-008-T1 Backend — Timeline events**
   - [ ] SA-008-T1.1 Catat event: created, status changed, note added, contacted, converted, closed.
   - [ ] SA-008-T1.2 `GET /api/v1/sales/leads/{id}/timeline`.
2. **SA-008-T2 Frontend — Timeline UI**
   - [ ] SA-008-T2.1 `components/LeadTimeline.tsx`.
3. **SA-008-T3 Test**
   - [ ] SA-008-T3.1 Integration: event order.

---

## SA-009 — View Qualified Prospects (P1)

- **PRD ref:** §22, §23 · **Backend feature:** `internal/prospect` · **Frontend feature:** `src/sales/prospects` · **Depends on:** SA-003

1. **SA-009-T1 Backend — Prospect list**
   - [ ] SA-009-T1.1 List lead status `QUALIFIED`.
   - [ ] SA-009-T1.2 `GET /api/v1/sales/prospects`.
2. **SA-009-T2 Frontend — Prospect page**
   - [ ] SA-009-T2.1 `pages/ProspectList.astro` + filter.
3. **SA-009-T3 Test**
   - [ ] SA-009-T3.1 Integration: hanya QUALIFIED yang muncul.

---

## SA-010 — View Converted Customers (P1)

- **PRD ref:** §22, §23 · **Backend feature:** `internal/customer` · **Frontend feature:** `src/sales/customers` · **Depends on:** SA-003

1. **SA-010-T1 Backend — Converted list**
   - [ ] SA-010-T1.1 List lead status `CONVERTED` + conversion timestamp + sales owner.
   - [ ] SA-010-T1.2 `GET /api/v1/sales/customers`.
2. **SA-010-T2 Frontend — Customer page**
   - [ ] SA-010-T2.1 `pages/CustomerList.astro`.
3. **SA-010-T3 Test**
   - [ ] SA-010-T3.1 Integration: hanya CONVERTED yang muncul.
