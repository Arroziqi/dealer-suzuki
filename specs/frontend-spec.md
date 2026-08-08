# Frontend Spec — Suzuki Sales Platform

**Document Type:** Technical Spec (Source of Truth untuk implementasi frontend)
**Related Documents:** `openapi.yaml` + `api-contract.md` (kontrak API), `business/prd.md` §8, §41-48, `business/non_functional_req.md` §5-9.1, `business/engineering_constitution.md` §4, `tasks/`

---

# 1. Stack & Struktur

* Framework: **Astro** + TypeScript strict + Tailwind CSS.
* Server state: **TanStack Query**; HTTP: **Axios** (via `shared/api/axios.ts`).
* Global state: **Zustand** — hanya jika dipakai >3 halaman atau >3 level komponen.
* Component docs: **Storybook**. Form validation: **Zod**.
* Struktur:

```text
frontend/src/
├── customer/   (home, cars, promos, simulation, leads, news, faq, chat)
├── sales/      (dashboard, leads, prospects, customers, auth)
├── admin/      (dashboard, cars, variants, stock, promos, vouchers, banners, news, leads, faqs, auth)
└── shared/
    ├── components/  atoms/ molecules/ organisms/
    ├── api/          axios.ts, interceptors.ts, errors.ts, endpoints.ts
    ├── lib/          queryClient.ts, queryKeys.ts, format.ts
    └── types/        generated from openapi.yaml
```

> Prinsip konstitusi: logic di hook, komponen hanya render; LOC < 200; Axios + TanStack wajib; fetch dilarang untuk API state.

---

# 2. Route Map

## 2.1 Customer (public)

| URL                 | Page (`.astro`)                | Feature        | SPA island |
| ------------------- | ------------------------------ | -------------- | ---------- |
| `/`                 | `customer/home/HomePage.astro` | home           | —          |
| `/mobil`            | `customer/cars/CarList.astro`  | cars           | CarFilter  |
| `/mobil/{slug}`     | `customer/cars/CarDetail.astro`| cars           | CarCTA     |
| `/promo`            | `customer/promos/PromoList.astro` | promos      | —          |
| `/promo/{slug}`     | `customer/promos/PromoDetail.astro` | promos    | Countdown  |
| `/simulasi`         | `customer/simulation/SimulationPage.astro` | simulation | SimulationForm |
| `/news`             | `customer/news/NewsList.astro` | news           | —          |
| `/news/{slug}`      | `customer/news/ArticleDetail.astro` | news      | —          |
| `/faq`              | `customer/faq/FaqPage.astro`   | faq            | —          |
| — (floating)        | —                              | chat           | ChatWidget |

## 2.2 Sales (auth)

| URL                 | Page                               | Feature    |
| ------------------- | ---------------------------------- | ---------- |
| `/sales/login`      | `sales/auth/LoginPage.astro`       | auth       |
| `/sales`            | `sales/dashboard/Dashboard.astro`  | dashboard  |
| `/sales/leads`      | `sales/leads/LeadList.astro`       | leads      |
| `/sales/leads/{id}` | `sales/leads/LeadDetail.astro`     | leads      |
| `/sales/prospects`  | `sales/prospects/ProspectList.astro` | prospects |
| `/sales/customers`  | `sales/customers/CustomerList.astro` | customers |

## 2.3 Admin (auth)

| URL                           | Page                                  | Feature     |
| ----------------------------- | ------------------------------------- | ----------- |
| `/admin/login`                | `admin/auth/LoginPage.astro`          | auth        |
| `/admin`                      | `admin/dashboard/Dashboard.astro`     | dashboard   |
| `/admin/cars`                 | `admin/cars/CarList.astro`            | cars        |
| `/admin/cars/new`             | `admin/cars/CarCreate.astro`          | cars        |
| `/admin/cars/{id}/edit`       | `admin/cars/CarEdit.astro`            | cars        |
| `/admin/variants`             | `admin/variants/VariantList.astro`    | variants    |
| `/admin/stock`                | `admin/stock/StockList.astro`         | stock       |
| `/admin/promos`               | `admin/promos/PromoList.astro`        | promos      |
| `/admin/promos/new`           | `admin/promos/PromoCreate.astro`      | promos      |
| `/admin/promos/{id}/edit`     | `admin/promos/PromoEdit.astro`        | promos      |
| `/admin/vouchers`             | `admin/vouchers/VoucherList.astro`    | vouchers    |
| `/admin/banners`              | `admin/banners/BannerList.astro`      | banners     |
| `/admin/news`                 | `admin/news/NewsList.astro`           | news        |
| `/admin/leads`                | `admin/leads/LeadList.astro`          | leads       |
| `/admin/leads/{id}`           | `admin/leads/LeadDetail.astro`        | leads       |
| `/admin/faqs`                 | `admin/faqs/FaqList.astro`            | faqs        |

> P2: `/admin/users`, landing page `/landing/{slug}` (backlog).

---

# 3. Shared Components (Atomic Design)

## 3.1 Atoms (`shared/components/atoms`)

| Component      | Notes                          |
| -------------- | ------------------------------ |
| `Button.tsx`   | variant, loading, disabled     |
| `Input.tsx`    | label, error, required         |
| `Textarea.tsx` |                                |
| `Select.tsx`   |                                |
| `Badge.tsx`    | status colors                  |
| `Icon.tsx`     | icon set                       |
| `Spinner.tsx`  | loading                        |
| `Countdown.tsx`| display-only (CU-008) / interaktif (CU-009) |

## 3.2 Molecules (`shared/components/molecules`)

| Component           | Notes                          |
| ------------------- | ------------------------------ |
| `FormField.tsx`     | label + input + error          |
| `SearchBar.tsx`     |                                |
| `Card.tsx`          | base card                      |
| `WhatsAppCTA.tsx`   | deep link `wa.me`, context message |
| `PromoBadge.tsx`    |                                |
| `EmptyState.tsx`    | empty + action                 |
| `Pagination.tsx`    |                                |
| `Modal.tsx`         |                                |
| `StatusBadge.tsx`   | lead/promo/stock status        |

## 3.3 Organisms (`shared/components/organisms`)

| Component        | Notes                             |
| ---------------- | --------------------------------- |
| `Header.tsx`     | nav + WhatsApp CTA                |
| `Footer.tsx`     |                                   |
| `CarCard.tsx`    | listing card (CU-002)             |
| `PromoCard.tsx`  | listing card (CU-007)             |
| `NewsCard.tsx`   | listing card (CU-017)             |
| `LeadTable.tsx`  | sales + admin lead list           |
| `LeadDetail.tsx` | sales + admin lead detail         |
| `LeadForm.tsx`   | customer lead form (CU-013)       |
| `SimulationForm.tsx` | customer simulation (CU-011)  |
| `ChatWidget.tsx` | chatbot (CU-018)                  |

> Semua shared component wajib punya Storybook story.

---

# 4. Hooks Inventory (Logic terpisah dari UI)

## 4.1 Customer

| Hook                     | Feature        | Data (query/mutation)                      |
| ------------------------ | -------------- | ------------------------------------------ |
| `useCars(filter?)`       | cars           | GET `/cars` · key `['cars', filter]`       |
| `useCarDetail(slug)`     | cars           | GET `/cars/{slug}` · key `['car-detail', slug]` |
| `usePromos(state?)`      | promos         | GET `/promos` · key `['promos', state]`    |
| `usePromoDetail(slug)`   | promos         | GET `/promos/{slug}` · key `['promo-detail', slug]` |
| `useSimulation()`        | simulation     | POST `/simulations` (mutation)             |
| `useSubmitLead()`        | leads          | POST `/leads` (mutation, Idempotency-Key)  |
| `useNewsList()`          | news           | GET `/news` · key `['news']`               |
| `useNewsDetail(slug)`    | news           | GET `/news/{slug}`                         |
| `useFaqs()`              | faq            | GET `/faqs` · key `['faqs']`               |
| `useChat()`              | chat           | POST `/chat` (mutation)                    |

## 4.2 Sales

| Hook                       | Data                                   |
| -------------------------- | -------------------------------------- |
| `useSalesDashboard()`      | GET `/sales/dashboard/summary`         |
| `useSalesLeads(params?)`   | GET `/sales/leads`                     |
| `useSalesLeadDetail(id)`   | GET `/sales/leads/{id}`                |
| `useUpdateLeadStatus()`    | PATCH `/sales/leads/{id}/status` + invalidate `['sales-leads']` |
| `useAddLeadNote()`         | POST `/sales/leads/{id}/notes` + invalidate detail |
| `useLeadTimeline(id)`      | GET `/sales/leads/{id}/timeline`       |
| `useProspects()`           | GET `/sales/prospects`                 |
| `useCustomers()`           | GET `/sales/customers`                 |
| `useNotifications()`       | GET `/sales/notifications`             |
| `useMarkNotificationRead()`| PATCH `/sales/notifications/{id}/read` |
| `useLogin()`               | POST `/auth/login` → simpan session    |

## 4.3 Admin

| Hook                  | Data                                    |
| --------------------- | --------------------------------------- |
| `useAdminDashboard()` | GET `/admin/dashboard/summary`          |
| `useAdminCars(params?)` | GET `/admin/cars`                     |
| `useCreateCar()`      | POST `/admin/cars`                      |
| `useUpdateCar()`      | PATCH `/admin/cars/{id}`                |
| `useArchiveCar()`     | DELETE `/admin/cars/{id}`               |
| `useCreateVariant()` / `useUpdateVariant()` | POST/PATCH `/admin/variants...` |
| `useUpdateStock()`    | PATCH `/admin/stock/{id}`               |
| `useCreatePromo()` / `useUpdatePromo()` | POST/PATCH `/admin/promos...` |
| `useCreateVoucher()` / `useUpdateVoucher()` | POST/PATCH `/admin/vouchers...` |
| `useAdminBanners()` / create/update | GET/POST/PATCH `/admin/banners` |
| `useAdminNews()` / create/update | GET/POST/PATCH `/admin/news`   |
| `useAdminLeads(params?)` | GET `/admin/leads`                   |
| `useAdminLeadDetail(id)` | GET `/admin/leads/{id}`             |
| `useAdminFaqs()` / create/update | GET/POST/PATCH `/admin/faqs`   |
| `useAdminLogin()`     | POST `/auth/login`                      |

---

# 5. Data Layer

## 5.1 Axios (`shared/api/axios.ts`)

* Base URL dari env `PUBLIC_API_BASE_URL`.
* Interceptor request: attach `Authorization: Bearer` jika ada session.
* Interceptor response: unwrap envelope (`data`/`meta`), handle error → `ApiError { code, message, details }`.
* Timeout: 10s.

## 5.2 Endpoints (`shared/api/endpoints.ts`)

* Semua path didefinisikan sekali, mirip `openapi.yaml`. Dilarang hardcode path di komponen/hook.

## 5.3 Query Keys (`shared/lib/queryKeys.ts`)

* Factory function, feature-scoped (konstitusi §4.3).

## 5.4 Types

* Type dihasilkan dari `openapi.yaml` (openapi-typescript / orval) → `shared/types/`.
* Zod schema per form di feature (`schemas/`), tipe diinfer.

---

# 6. State Management

* **TanStack Query** = server state (semua data API).
* **Zustand** hanya jika >3 halaman atau >3 level — saat ini kandidat: **session/auth** (dipakai sales + admin).
* State lokal (`useState`) untuk UI ephemeral; Context hanya untuk scope terbatas.
* Dilarang simpan data API di Zustand.

---

# 7. Layout & Auth Guard

* `Layouts`: `CustomerLayout`, `SalesLayout`, `AdminLayout` (di `shared/components/organisms` atau per-area).
* Sales/Admin route dilindungi guard: tanpa token → redirect `/sales/login` / `/admin/login`.
* Role check: menu Sales hanya untuk SALES/ADMIN; menu Admin hanya untuk ADMIN.
