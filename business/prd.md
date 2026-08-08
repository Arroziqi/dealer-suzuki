# Product Requirements Document (PRD)

## Suzuki Car Sales Platform

**Document Type:** Product Requirements Document
**Status:** Draft / Source of Truth
**Version:** 1.0
**Primary Platform:** Responsive Web
**Architecture Direction:** Modular → Microfrontend Ready
**Backend Architecture:** Feature-Based Modular Backend
**Frontend Architecture:** Feature-Based Modular Frontend
**Primary Users:** Customer, Sales, Admin

---

# 1. Document Purpose

Dokumen ini mendefinisikan requirement produk untuk platform digital penjualan mobil Suzuki.

PRD ini menjadi acuan utama untuk:

* Product Manager.
* Business Analyst.
* UI/UX Designer.
* Frontend Developer.
* Backend Developer.
* QA/Tester.
* DevOps.
* Sales.
* Admin.

PRD menjelaskan **apa yang harus dibangun dan bagaimana behavior produk seharusnya**, sedangkan keputusan detail teknologi dan infrastructure mengikuti **Technical SOT**.

---

# 2. Product Vision

Platform ini merupakan digital sales platform yang membantu dealer/sales Suzuki mengubah traffic website menjadi calon pembeli yang dapat ditindaklanjuti oleh Sales.

Platform tidak berfokus pada full online vehicle transaction.

Fokus utamanya:

> **Discover → Interest → Simulation → Lead → Sales Follow-up → Purchase**

Website harus membuat proses tersebut sependek dan semudah mungkin, terutama pada mobile.

---

# 3. Product Goals

## 3.1 Primary Goals

1. Menampilkan katalog kendaraan Suzuki.
2. Membantu user memahami produk dan spesifikasi.
3. Menonjolkan promo yang sedang aktif.
4. Menyediakan simulation pembelian.
5. Menghasilkan Lead.
6. Menghubungkan Lead dengan Sales melalui WhatsApp.
7. Memungkinkan Admin mengelola konten tanpa developer.
8. Memberikan Sales akses terhadap Lead yang masuk.
9. Menyediakan architecture yang dapat berkembang menjadi platform yang lebih besar.

---

# 4. Product Scope

Platform dibagi menjadi tiga primary product area:

```text
Suzuki Sales Platform
│
├── Customer Experience
│   ├── Landing Page
│   ├── Car Catalog
│   ├── Car Detail
│   ├── Promo
│   ├── Simulation
│   ├── Lead Form
│   ├── News
│   └── Chat
│
├── Sales Experience
│   ├── Lead Management
│   ├── Prospect Management
│   ├── Follow-up
│   ├── Customer Information
│   └── WhatsApp
│
└── Admin Experience
    ├── Car Management
    ├── Variant Management
    ├── Stock
    ├── Promo
    ├── Voucher
    ├── Banner
    ├── News
    ├── Lead
    └── User Management
```

> **Landing Page** termasuk dalam Customer Experience, namun untuk MVP digolongkan sebagai **P2 / future**. Entry point Lead tetap menyimpan source `Landing Page` (lihat §19) agar campaign dapat diaktifkan kemudian tanpa perubahan schema.

---

# 5. User Roles

## 5.1 Customer

Customer-facing visitor yang mengakses website.

Customer dapat:

* Browse mobil.
* Melihat detail mobil.
* Melihat promo.
* Menggunakan simulation.
* Mengisi Lead Form.
* Menghubungi Sales.
* Menggunakan chatbot.
* Membaca news.

Customer tidak perlu membuat account pada MVP.

---

# 5.2 Sales

Sales bertanggung jawab menangani Lead dan Prospect.

Sales dapat:

* Melihat Lead.
* Melihat detail Lead.
* Melihat mobil yang diminati.
* Melihat promo yang diminati.
* Melihat source Lead.
* Mengubah Lead status.
* Melakukan follow-up.
* Menghubungi customer melalui WhatsApp.

---

# 5.3 Admin

Admin bertanggung jawab mengelola data dan konten platform.

Admin dapat:

* Mengelola mobil.
* Mengelola variant.
* Mengelola harga.
* Mengelola stock status.
* Mengelola promo.
* Mengelola voucher.
* Mengelola banner.
* Mengelola news.
* Melihat Lead.
* Mengelola Sales.
* Mengelola user internal.

---

# 6. Business Funnel

Core funnel:

```text
Traffic
   ↓
Visitor
   ↓
Product / Promo Interest
   ↓
Simulation / Inquiry
   ↓
Lead
   ↓
Sales Follow-up
   ↓
Prospect
   ↓
Qualified Prospect
   ↓
Quotation / Negotiation
   ↓
Customer
   ↓
Purchase
```

Setiap fitur harus memiliki hubungan yang jelas terhadap funnel tersebut.

---

# 7. Product Architecture Direction

Platform harus dirancang agar dapat berkembang dari:

```text
MVP
Monolithic Application
```

menjadi:

```text
Large Platform
│
├── Customer Application
├── Sales Application
├── Admin Application
├── CRM
├── Inventory
├── Financing
└── Other Services
```

Frontend tidak boleh dibangun sebagai satu codebase besar yang saling bergantung tanpa boundary.

---

# 8. Frontend Product Architecture

Untuk MVP, frontend tetap berada dalam satu deployment/application Astro.

Namun source code dipisahkan berdasarkan product area.

```text
frontend/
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
    ├── components/
    ├── layouts/
    ├── utilities/
    └── types/
```

Shared hanya digunakan untuk component/function yang benar-benar generic.

Jangan memasukkan business logic Customer ke shared hanya karena ingin reuse.

---

# 9. Future Microfrontend Direction

Jika platform berkembang besar, area berikut dapat dipisahkan menjadi independent frontend:

```text
customer.suzuki-domain.com
sales.suzuki-domain.com
admin.suzuki-domain.com
```

atau menggunakan domain/path berdasarkan infrastructure strategy.

Potential architecture:

```text
                    CDN / Edge
                       │
          ┌────────────┼────────────┐
          │            │            │
          ▼            ▼            ▼
      Customer       Sales        Admin
      Frontend      Frontend     Frontend
          │            │            │
          └────────────┼────────────┘
                       │
                    Go APIs
```

MVP tidak perlu langsung menggunakan microfrontend.

Prinsip:

> **Modular first, microfrontend when justified.**

---

# 10. Customer Experience

## 10.1 Homepage

Homepage merupakan primary conversion page.

### Sections

1. Hero.
2. Featured cars.
3. Featured promo.
4. Simulation CTA.
5. Why choose us.
6. Latest news.
7. Lead CTA.
8. WhatsApp CTA.
9. Footer.

### Requirements

Homepage harus:

* Mobile first.
* Fast loading.
* SEO friendly.
* Memiliki CTA yang jelas.
* Menampilkan promo aktif.
* Menampilkan produk utama.

---

# 11. Car Catalog

## 11.1 Car Listing

User dapat melihat seluruh mobil yang tersedia.

### Car Card

Minimal:

* Image.
* Model name.
* Starting price.
* Promo badge.
* Stock status jika diperlukan.
* CTA.

### Filters

MVP dapat menyediakan:

* Category.
* Price range.
* Transmission.
* Availability.

Filter tambahan dapat ditambahkan berdasarkan kebutuhan bisnis.

---

# 12. Car Detail

Car detail merupakan halaman utama product discovery.

### Content

* Vehicle gallery.
* Model name.
* Variant.
* Price.
* Description.
* Specifications.
* Features.
* Available colors.
* Promo.
* Stock status.
* Simulation CTA.
* Lead CTA.
* WhatsApp CTA.

### Primary CTA

> **Ajukan Penawaran**

Secondary:

> **Simulasi**

---

# 13. Promo

Promo merupakan conversion driver.

### Promo Listing

Menampilkan:

* Promo `ACTIVE`.
* Promo `SCHEDULED` jika diperlukan.
* Promo `EXPIRED` jika business membutuhkan archive.

### Promo Detail

Berisi:

* Banner.
* Title.
* Description.
* Benefit.
* Applicable vehicles.
* Start date.
* End date.
* Countdown.
* Voucher.
* Terms & conditions.
* CTA.

---

# 14. Countdown

Countdown hanya aktif ketika promo memiliki end date.

Promo Status mengikuti Business Context §18:

```text
DRAFT
    ↓
SCHEDULED
    ↓
ACTIVE
    ↓
EXPIRED
    ↓
INACTIVE (dapat terjadi kapan saja oleh Admin)
```

State:

```text
SCHEDULED
    ↓
Start Date
    ↓
ACTIVE
    ↓
End Date
    ↓
EXPIRED
```

Countdown berlaku pada:

* Promo `SCHEDULED`: menampilkan countdown menuju start date.
* Promo `ACTIVE`: menampilkan countdown menuju end date.
* Promo `EXPIRED`: countdown berhenti.
* Promo `DRAFT` / `INACTIVE`: tidak menampilkan countdown.

Ketika promo expired:

* Countdown berhenti.
* Promo tidak boleh dianggap active.
* CTA dapat berubah.
* Voucher dapat menjadi invalid jika mengikuti promo.

---

# 15. Voucher

Admin dapat membuat voucher.

### Voucher

Fields:

* Code.
* Promo.
* Start date.
* End date.
* Status.
* Usage limit jika diperlukan.

User dapat melihat voucher pada promo page.

MVP tidak memerlukan payment integration.

---

# 16. Simulation

Simulation membantu user memahami estimasi biaya.

### Input

* Car.
* Variant.
* Price.
* DP.
* Tenor.
* Financing parameters jika diperlukan.

### Output

* Vehicle price.
* DP.
* Estimated installment.
* Tenor.
* Disclaimer.

### Formula (MVP)

> Formula menggunakan **placeholder flat rate** (bunga tetap yang dikonfigurasi) sampai formula bisnis/leasing resmi disepakati. Detail teknis di Technical SOT §35.

### CTA

> **Ajukan Penawaran**

atau:

> **Chat dengan Sales**

---

# 17. Simulation Disclaimer

Hasil simulation harus memiliki disclaimer:

> Hasil simulasi merupakan estimasi dan bukan merupakan penawaran pembiayaan final. Harga, bunga, promo, dan persetujuan pembiayaan dapat berbeda berdasarkan hasil konfirmasi Sales dan/atau pihak pembiayaan.

Text final dapat disesuaikan oleh business/legal.

---

# 18. Lead Generation

Lead generation adalah primary business function.

### Lead Form

Minimal:

* Name.
* WhatsApp (required).
* Email (optional).
* Interested car.
* Variant.
* Promo.
* Message.

Field dapat berbeda berdasarkan entry point.

---

# 19. Lead Entry Point

Lead dapat berasal dari:

```text
Homepage
Product Detail
Promo
Simulation
Landing Page
Campaign
Chat
Other
```

Source harus disimpan.

Canonical list Lead Source mengikuti Business Context §6.

Contoh:

```text
Source = simulation
Car = XL7
Promo = Promo Agustus
```

---

# 20. Lead Submission

Flow:

```text
User
 ↓
Submit Form
 ↓
Frontend Validation
 ↓
Backend Validation
 ↓
Create Lead
 ↓
Success
 ↓
WhatsApp CTA
```

Jika backend gagal:

> Lead tidak boleh dianggap berhasil dibuat.

User harus mendapatkan error yang jelas.

---

# 21. Duplicate Lead

Sistem harus memiliki protection terhadap accidental duplicate submission.

Contoh:

User menekan Submit dua kali dengan cepat.

Sistem tidak boleh menghasilkan duplicate lead tanpa alasan.

Implementation dapat menggunakan:

* Request idempotency.
* Duplicate detection.
* Submission throttling.

Detail implementation ditentukan pada Technical Design.

---

# 22. Lead Status

Recommended status:

```text
NEW
CONTACTED
FOLLOW_UP
QUALIFIED
CONVERTED
CLOSED
```

### NEW

Lead baru masuk.

### CONTACTED

Sales sudah menghubungi Lead.

### FOLLOW_UP

Komunikasi masih berjalan.

### QUALIFIED

Lead memenuhi kriteria prospect berkualitas.

### CONVERTED

Lead berhasil menjadi customer/pembelian.

### CLOSED

Lead tidak dilanjutkan.

---

# 23. Sales Dashboard

Sales Dashboard digunakan untuk mengelola Lead.

### Dashboard

Minimal:

* New leads.
* Follow-up leads.
* Qualified prospects.
* Converted leads.

### Lead List

Columns:

* Name.
* WhatsApp.
* Interested car.
* Promo.
* Source.
* Status.
* Created date.

### Lead Detail

Menampilkan:

* Customer information.
* Car interest.
* Promo.
* Simulation.
* Source.
* Timeline/status.
* Sales notes jika diperlukan.

---

# 24. Sales Follow-up

Sales dapat:

1. Membuka Lead.
2. Melihat informasi.
3. Mengubah status.
4. Membuka WhatsApp.
5. Menambahkan note.

Contoh:

```text
NEW
 ↓
CONTACTED
 ↓
FOLLOW_UP
 ↓
QUALIFIED
 ↓
CONVERTED
```

---

# 25. Sales Assignment

MVP dapat menggunakan single sales/team.

Future architecture dapat mendukung:

```text
Lead
 ↓
Sales Assignment
 ↓
Sales A
```

atau:

```text
Lead
 ↓
Sales Team
 ↓
Auto Assignment
```

Potential assignment rules:

* Round robin.
* Branch.
* Region.
* Car model.
* Campaign.
* Availability.

Fitur ini dapat menjadi fase berikutnya.

---

# 26. Admin Dashboard

Admin Dashboard merupakan back-office content management.

### Dashboard

Minimal:

* Total cars.
* Active promos.
* New leads.
* Active vouchers.
* Stock summary.

---

# 27. Car Management

Admin dapat:

### Create

* Model.
* Description.
* Images.
* Specifications.

### Update

* Price.
* Description.
* Images.
* Specification.
* Status.

### Archive

Vehicle tidak langsung dihapus jika sudah memiliki historical references.

Recommended:

> Soft delete / archive.

---

# 28. Variant Management

Admin dapat:

* Create variant.
* Update variant.
* Set price.
* Set specifications.
* Set availability.
* Assign images.

Relationship:

```text
Car
 └── Variant
       ├── Price
       ├── Specification
       └── Availability
```

---

# 29. Stock Management

MVP stock dapat menggunakan:

```text
AVAILABLE
LIMITED
OUT_OF_STOCK
```

Jika diperlukan:

```text
stock_quantity
```

dapat ditambahkan.

Stock management tidak berarti real-time inventory kecuali terdapat integration dengan inventory system.

---

# 30. Promo Management

Admin dapat:

* Create promo.
* Edit promo.
* Publish/unpublish.
* Set start date.
* Set end date.
* Assign car/variant.
* Add benefit.
* Add terms.
* Add banner.
* Generate voucher.

---

# 31. Banner Management

Admin dapat:

* Upload banner.
* Set title.
* Set CTA.
* Set destination.
* Set active period.
* Enable/disable banner.

Banner dapat digunakan untuk:

* Homepage.
* Promo.
* Campaign.
* Announcement.

---

# 32. News Management

Admin dapat:

* Create article.
* Edit article.
* Save draft.
* Publish.
* Unpublish.
* Archive.

Article fields:

* Title.
* Slug.
* Thumbnail.
* Content.
* Author.
* Publish date.
* SEO metadata.

---

# 33. Chatbot

MVP menggunakan chatbot ringan.

### Supported Topics

* Car price.
* Promo.
* Simulation.
* Stock.
* Dealer.
* Sales contact.
* FAQ.

Jika chatbot tidak dapat menjawab:

> Redirect ke WhatsApp.

---

# 34. Customer Authentication

MVP:

> **No customer account required.**

User dapat browse dan submit lead sebagai guest.

Customer account dapat menjadi future feature.

Potential future:

* Saved cars.
* Saved simulation.
* Booking.
* Order tracking.
* Customer profile.
* Service history.

---

# 35. Admin Authentication

Admin wajib login.

Security requirements:

* Password hashing.
* Session/token.
* Authorization.
* Logout.
* Rate limiting.

---

# 36. Sales Authentication

Sales wajib login untuk mengakses Sales Dashboard.

Sales tidak boleh mengakses:

* System configuration.
* Sensitive admin configuration.
* User management.

---

# 37. Backend Product Architecture

Backend menggunakan feature-based modular architecture.

```text
internal/
│
├── auth/
├── car/
├── variant/
├── stock/
├── promo/
├── voucher/
├── lead/
├── prospect/
├── customer/
├── simulation/
├── banner/
├── news/
├── faq/
├── chatbot/
├── notification/
├── sales/
└── admin/
```

Setiap feature memiliki internal layering.

Contoh:

```text
lead/
├── domain/        business entities + business rules
├── application/   use cases
├── repository/    persistence
└── handler/       HTTP handler + dto + validation
```

DTO didefinisikan di dalam `handler/`.

Cross-cutting concern (database, storage, whatsapp, email, middleware, router) berada di `internal/platform/`.

---

# 38. Backend Feature Boundary

Feature harus memiliki ownership yang jelas.

### Car

Responsible for:

* Vehicle.
* Variant relationship.
* Product information.

### Stock

Responsible for:

* Availability.

### Promo

Responsible for:

* Promotion rules.
* Period.

### Voucher

Responsible for:

* Voucher code.
* Voucher validity.

### Lead

Responsible for:

* Lead creation.
* Lead status.

### Prospect

Responsible for:

* Qualification.

### Simulation

Responsible for:

* Calculation.

### Sales

Responsible for:

* Sales user.
* Lead assignment.
* Sales actions.

---

# 39. Backend API Boundary

Public API:

```text
/api/v1/cars
/api/v1/promos
/api/v1/news
/api/v1/simulations
/api/v1/leads
```

Sales API:

```text
/api/v1/sales/*
```

Admin API:

```text
/api/v1/admin/*
```

Authentication:

```text
/api/v1/auth/*
```

---

# 40. API Ownership

API harus mengikuti feature ownership.

Contoh:

```text
GET /cars
```

dimiliki oleh:

**Car Feature**

Bukan:

```text
Admin Feature
```

Walaupun Admin dapat menggunakan endpoint tersebut melalui Admin UI.

---

# 41. Frontend Feature Boundary

Customer:

```text
customer/
├── home
├── cars
├── promos
├── simulation
├── leads
├── news
└── chat
```

Sales:

```text
sales/
├── dashboard
├── leads
├── prospects
└── customers
```

Admin:

```text
admin/
├── dashboard
├── cars
├── variants
├── stock
├── promos
├── vouchers
├── banners
├── news
├── leads
└── users
```

---

# 42. Frontend Shared Boundary

Shared hanya boleh berisi:

### UI

* Button.
* Input.
* Modal.
* Table.
* Card.
* Badge.

### Utilities

* Date formatting.
* Currency formatting.
* Validation helper.

### Infrastructure

* Axios client.
* Query configuration.
* Environment configuration.

Shared tidak boleh berisi feature-specific business logic.

---

# 43. Server State Management

Frontend menggunakan:

### TanStack Query

Digunakan untuk:

* Car query.
* Promo query.
* News query.
* Lead mutation.
* Simulation request.
* Admin data.
* Sales data.

Flow:

```text
Component
    ↓
TanStack Query
    ↓
Axios
    ↓
REST API
```

---

# 44. Axios

Axios menjadi standard HTTP client.

Centralized configuration:

```text
shared/
└── api/
    ├── axios.ts
    ├── interceptors.ts
    └── errors.ts
```

Feature API:

```text
customer/cars/
└── api.ts

customer/promos/
└── api.ts

admin/cars/
└── api.ts

sales/leads/
└── api.ts
```

---

# 45. Query Ownership

TanStack Query key harus feature-specific.

Contoh:

```text
cars
car-detail
promos
promo-detail
admin-cars
admin-leads
sales-leads
```

Query logic tidak diletakkan langsung di UI component.

Contoh:

```text
sales/leads/
├── api.ts
├── queries.ts
├── mutations.ts
└── components/
```

---

# 46. Frontend Low-Level Feature Structure

Contoh Customer Car:

```text
customer/cars/
│
├── pages/
│   ├── CarList.astro
│   └── CarDetail.astro
│
├── components/
│   ├── CarCard.tsx
│   ├── CarGallery.tsx
│   ├── CarSpecification.tsx
│   └── CarCTA.tsx
│
├── api/
│   ├── car.api.ts
│   └── car.queries.ts
│
├── schemas/
│   └── car.schema.ts
│
├── types/
│   └── car.types.ts
│
└── utils/
    └── car.utils.ts
```

Pattern ini berlaku untuk feature lain.

---

# 47. Admin Low-Level Example

```text
admin/promos/
│
├── pages/
│   ├── PromoList.astro
│   ├── PromoCreate.astro
│   └── PromoEdit.astro
│
├── components/
│   ├── PromoTable.tsx
│   ├── PromoForm.tsx
│   └── PromoStatusBadge.tsx
│
├── api/
│   ├── promo.api.ts
│   ├── promo.queries.ts
│   └── promo.mutations.ts
│
├── schemas/
│   └── promo.schema.ts
│
├── types/
│   └── promo.types.ts
│
└── utils/
```

---

# 48. Sales Low-Level Example

```text
sales/leads/
│
├── pages/
│   ├── LeadList.astro
│   └── LeadDetail.astro
│
├── components/
│   ├── LeadTable.tsx
│   ├── LeadStatusBadge.tsx
│   ├── LeadDetail.tsx
│   └── LeadTimeline.tsx
│
├── api/
│   ├── lead.api.ts
│   ├── lead.queries.ts
│   └── lead.mutations.ts
│
├── schemas/
│   └── lead.schema.ts
│
└── types/
    └── lead.types.ts
```

---

# 49. Lead Lifecycle

```text
NEW
 │
 ▼
CONTACTED
 │
 ▼
FOLLOW_UP
 │
 ▼
QUALIFIED
 │
 ├───────────────┐
 ▼               ▼
CONVERTED       CLOSED
```

Status transition harus memiliki business rule.

Contoh:

```text
NEW → CONVERTED
```

tidak boleh dilakukan sembarangan jika proses bisnis mengharuskan follow-up terlebih dahulu.

Exact transition rules akan didefinisikan pada technical/business rule specification.

---

# 50. Notification

MVP notification:

### Customer

* Lead submission confirmation.
* WhatsApp redirect.

### Sales

* New lead notification.

### Admin

* Optional notification.

Future:

* Push notification.
* Email.
* WhatsApp Business API.
* Internal notification center.

---

# 51. Analytics

Analytics harus mengukur funnel.

> Tool pengukuran: **Plausible** (keputusan di Technical SOT §8/§61).

Minimum events:

```text
page_view
car_view
promo_view
simulation_started
simulation_completed
lead_form_started
lead_created
whatsapp_clicked
voucher_viewed
```

Important conversion:

```text
lead_created
```

Analytics tidak boleh menggantikan database Lead.

Analytics = behavioral measurement.

Database = business record.

---

# 52. SEO Requirements

Public pages harus memiliki:

* SEO title.
* Meta description.
* Canonical.
* Open Graph.
* Structured data jika applicable.
* Sitemap.
* Semantic URL.

Example:

```text
/mobil
/mobil/suzuki-xl7
/promo
/promo/promo-xl7-agustus
/news/tips-memilih-mobil
```

---

# 53. Performance Requirements

Primary target:

```text
LCP < 2.5s
INP < 200ms
CLS < 0.1
```

Prioritas:

1. Mobile.
2. Homepage.
3. Car detail.
4. Promo page.

---

# 54. Accessibility

Target:

**WCAG 2.2 AA guideline**

Minimal:

* Keyboard accessible.
* Semantic HTML.
* Proper labels.
* Focus state.
* Accessible errors.
* Alt text.
* Color contrast.

---

# 55. Security Requirements

Public:

* Rate limit lead endpoint.
* Spam protection.
* Validation.

Admin/Sales:

* Authentication.
* Authorization.
* Secure password.
* HTTPS.
* Protected API.

All input:

> Untrusted until validated by backend.

---

# 56. Error Handling

Customer harus mendapatkan error yang understandable.

Jangan menampilkan:

```text
500 Internal Server Error
```

sebagai satu-satunya message.

Contoh:

> "Maaf, data belum berhasil dikirim. Silakan coba kembali."

Developer tetap mendapatkan technical error melalui logging/monitoring.

---

# 57. Empty State

Semua listing harus memiliki empty state.

Contoh:

> "Belum ada promo yang tersedia."

atau:

> "Belum ada kendaraan yang sesuai dengan filter Anda."

Tidak boleh menampilkan blank screen.

---

# 58. Loading State

Interactive component harus memiliki loading state.

Contoh Lead:

```text
Idle
 ↓
Submitting
 ↓
Success / Error
```

Button harus disabled selama submission untuk mencegah duplicate request.

---

# 59. Admin Content Publishing

Content lifecycle berlaku untuk konten yang memiliki workflow publishing (news, banner, dan data kelolaan admin).

```text
DRAFT
  ↓
PUBLISHED
  ↓
UNPUBLISHED / ARCHIVED
```

Admin harus dapat melakukan perubahan tanpa developer.

> Catatan: lifecycle ini adalah **content publishing status**, berbeda dengan **Promo Status** (DRAFT / SCHEDULED / ACTIVE / EXPIRED / INACTIVE) pada §14. Promo memiliki kombinasi keduanya: publishing status (draft/publish) dan time-based status (scheduled/active/expired).

---

# 60. Auditability

Perubahan penting sebaiknya memiliki metadata:

* Created by.
* Created at.
* Updated by.
* Updated at.

Untuk data penting seperti:

* Promo.
* Price.
* Stock.
* Voucher.

Future enhancement dapat menyediakan full audit log.

---

# 61. Data Relationship Overview

High-level domain relationship:

```text
Car
 │
 ├── Variant
 │      │
 │      └── Stock
 │
 └── Promo
        │
        └── Voucher


Lead
 │
 ├── Car
 ├── Variant
 ├── Promo
 ├── Simulation
 └── Sales


Lead
 ↓
Prospect
 ↓
Customer
```

---

# 62. MVP Priority

## P0 — Must Have

* Homepage.
* Car catalog.
* Car detail.
* Promo.
* Lead form.
* WhatsApp.
* Simulation.
* Admin car management.
* Admin promo management.
* Admin lead management.
* Sales lead management.
* Authentication.
* Responsive design.
* SEO.
* Lead source tracking.
* Lead status management.

## P1 — Important

* Voucher.
* News.
* Banner management.
* Chatbot.
* Stock status.
* Sales notes.
* FAQ management.
* Notification (new lead ke Sales).
* Auditability metadata.
* Basic analytics.

## P2 — Future

* Customer account.
* Landing page / campaign page.
* Sales assignment.
* CRM.
* Advanced analytics.
* Real-time inventory.
* Financing integration.
* Booking.
* Test drive booking.
* WhatsApp Business API.
* Automated follow-up.
* Multi-branch.
* Multi-dealer.

---

# 63. Out of Scope — MVP

Tidak termasuk:

* Full online purchase.
* Online payment kendaraan.
* Financing approval.
* Digital contract.
* Customer account.
* Full CRM.
* Real-time inventory synchronization.
* Automated sales commission.
* Complex AI chatbot.
* Multi-dealer management.
* Native mobile app.

---

# 64. Acceptance Criteria — General

Feature dianggap selesai jika:

1. Business behavior sesuai PRD.
2. UI sesuai design.
3. Responsive.
4. Loading state tersedia.
5. Empty state tersedia.
6. Error state tersedia.
7. Backend validation tersedia.
8. Authorization sesuai role.
9. Analytics event tersedia jika required.
10. Unit/integration/E2E test tersedia sesuai criticality.
11. Tidak terdapat critical/high severity bug.
12. Performance tidak mengalami regression yang signifikan.

---

# 65. Critical E2E Journey

## Customer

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
 ↓
WhatsApp
```

## Promo

```text
Homepage
 ↓
Promo
 ↓
Promo Detail
 ↓
Voucher
 ↓
Lead Form
 ↓
WhatsApp
```

## Admin

```text
Login
 ↓
Create Car
 ↓
Publish
 ↓
Car Appears
```

## Admin Promo

```text
Login
 ↓
Create Promo
 ↓
Set Period
 ↓
Publish
 ↓
Promo Appears
 ↓
Countdown Active
```

## Sales

```text
Login
 ↓
New Lead
 ↓
Lead Detail
 ↓
Contact Customer
 ↓
Update Status
 ↓
Follow Up
```

---

# 66. Product Success Metrics

Primary metrics:

### Lead Conversion Rate

```text
Total Leads / Total Visitors
```

### WhatsApp Conversion

```text
WhatsApp Clicks / Total Visitors
```

### Simulation Conversion

```text
Leads from Simulation / Simulation Users
```

### Promo Conversion

```text
Leads from Promo / Promo Visitors
```

### Lead Quality

Dapat diukur dari:

* Contacted rate.
* Qualified rate.
* Conversion rate.
* Closed rate.

---

# 67. Future Scalability Model

Ketika traffic dan business complexity meningkat, architecture dapat berkembang:

```text
                    CDN / Edge
                        │
        ┌───────────────┼────────────────┐
        │               │                │
        ▼               ▼                ▼
   Customer FE      Sales FE          Admin FE
        │               │                │
        └───────────────┼────────────────┘
                        │
                    API Gateway
                        │
        ┌───────────────┼────────────────────┐
        │               │                    │
        ▼               ▼                    ▼
   Catalog API      Lead/CRM API       Admin API
        │               │                    │
        └───────────────┼────────────────────┘
                        │
                  Shared Database /
                  Domain Services
```

Tidak semua service harus langsung menjadi microservice.

Migration dilakukan berdasarkan kebutuhan.

---

# 68. Microfrontend Migration Strategy

Initial:

```text
Astro
└── Single Deployment
    ├── Customer
    ├── Sales
    └── Admin
```

Future:

```text
Customer
→ Independent deployment

Sales
→ Independent deployment

Admin
→ Independent deployment
```

Feature boundaries harus dibuat sejak awal agar migration tidak membutuhkan rewrite besar.

---

# 69. Architecture Rule

### Rule 1

Feature tidak boleh mengakses internal implementation feature lain secara langsung.

### Rule 2

Communication antar-feature melalui:

* Use case.
* Public interface.
* Shared contract.

### Rule 3

Shared code harus generic.

### Rule 4

Business logic tidak boleh berada di UI.

### Rule 5

Business logic tidak boleh berada di HTTP handler.

### Rule 6

Frontend tidak boleh mengimplementasikan business rule yang seharusnya menjadi source of truth di backend.

### Rule 7

Backend tetap menjadi authority untuk:

* Price.
* Promo validity.
* Voucher validity.
* Stock status.
* Lead creation.
* Simulation formula.

---

# 70. Definition of Product Architecture Done

Architecture dianggap siap untuk development apabila:

* Customer boundary jelas.
* Sales boundary jelas.
* Admin boundary jelas.
* Backend feature boundaries jelas.
* API ownership jelas.
* Shared components terdefinisi.
* Authentication boundary jelas.
* Business rules memiliki ownership.
* Future microfrontend migration path tersedia.
* Tidak terdapat circular dependency.

---

# 71. Final Product Mental Model

Platform harus dipahami sebagai tiga experience yang berbeda:

```text
                    SUZUKI SALES PLATFORM
                            │
          ┌─────────────────┼─────────────────┐
          │                 │                 │
          ▼                 ▼                 ▼
      CUSTOMER            SALES             ADMIN
          │                 │                 │
          │                 │                 │
      Discover          Follow-up          Manage
      Compare           Qualify            Content
      Simulate          Convert             Data
      Submit Lead       Customer             Promo
          │                 │                 │
          └─────────────────┼─────────────────┘
                            │
                            ▼
                         BUSINESS
                         DATABASE
```

### Customer

**"Saya ingin menemukan mobil dan mendapatkan penawaran."**

### Sales

**"Saya ingin mendapatkan Lead dan mengubahnya menjadi Customer."**

### Admin

**"Saya ingin mengontrol data dan konten platform."**

Ketiga kebutuhan tersebut harus memiliki boundary yang jelas tetapi tetap terhubung melalui backend business domain.

---

# 72. Final Product Principle

Seluruh keputusan product harus mengikuti prinsip:

> **Make it easy for customers to buy, easy for sales to sell, and easy for admins to manage.**

Secara technical:

> **Build modular from day one, but don't pay the complexity cost of microservices or microfrontends before the business needs them.**

Target architecture:

**Modular → Maintainable → Scalable → Extractable**

bukan:

**Complex → Distributed → Difficult to operate.**
