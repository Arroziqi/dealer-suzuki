# User Story Document

## Suzuki Car Sales Platform

**Document Type:** User Story & Acceptance Criteria
**Version:** 1.0
**Status:** Draft / Source of Truth
**Related Document:** Product Requirements Document (PRD)

---

# 1. Purpose

Dokumen ini menerjemahkan requirement pada PRD menjadi user stories yang dapat digunakan sebagai dasar:

* Product backlog.
* Sprint planning.
* Development.
* QA test case.
* Acceptance testing.
* Release planning.

Setiap user story harus menjawab:

> **Siapa yang melakukan apa, untuk tujuan apa, dan bagaimana sistem dianggap berhasil.**

---

# 2. User Story Format

Format standar:

> **As a [role], I want to [action], so that [benefit].**

Setiap story memiliki:

* Story ID.
* Feature.
* User Story.
* Priority.
* Acceptance Criteria.
* Notes/Business Rules jika diperlukan.

---

# 3. Priority Definition

| Priority | Meaning                             |
| -------- | ----------------------------------- |
| P0       | Must have untuk MVP                 |
| P1       | Important untuk MVP / early release |
| P2       | Future enhancement                  |

---

# 4. CUSTOMER USER STORIES

---

# CU-001 — View Homepage

**Priority:** P0

### User Story

> As a Customer, I want to see the main Suzuki vehicle offerings and active promotions on the homepage, so that I can quickly find a vehicle that interests me.

### Acceptance Criteria

* Homepage dapat diakses tanpa login.
* Homepage menampilkan featured vehicle.
* Homepage menampilkan active promotion.
* Homepage memiliki CTA untuk melihat katalog.
* Homepage memiliki CTA untuk simulation.
* Homepage memiliki CTA untuk menghubungi Sales.
* Homepage responsive pada mobile dan desktop.
* Content yang ditampilkan berasal dari data yang tersedia pada backend.

---

# CU-002 — View Car Catalog

**Priority:** P0

### User Story

> As a Customer, I want to browse available Suzuki vehicles, so that I can compare the available products.

### Acceptance Criteria

* Customer dapat melihat daftar kendaraan.
* Setiap kendaraan minimal menampilkan:

  * Image.
  * Model name.
  * Starting price.
  * Availability/promo indicator jika tersedia.
* Customer dapat membuka detail kendaraan.
* Halaman dapat digunakan pada mobile.
* Jika tidak ada kendaraan, sistem menampilkan empty state.

---

# CU-003 — Filter Car Catalog

**Priority:** P1

### User Story

> As a Customer, I want to filter vehicles based on relevant criteria, so that I can find a suitable vehicle faster.

### Acceptance Criteria

Customer dapat melakukan filter berdasarkan filter yang tersedia, minimal:

* Category.
* Price range.
* Transmission.
* Availability.

Hasil daftar berubah berdasarkan filter.

Jika tidak ada hasil, sistem menampilkan empty state.

---

# CU-004 — View Car Detail

**Priority:** P0

### User Story

> As a Customer, I want to view detailed information about a vehicle, so that I can understand the vehicle before contacting Sales.

### Acceptance Criteria

Halaman detail menampilkan:

* Vehicle image/gallery.
* Model.
* Variant.
* Price.
* Description.
* Technical specifications.
* Features.
* Available colors.
* Promo jika tersedia.
* Availability.
* Simulation CTA.
* Ajukan Penawaran CTA.
* WhatsApp CTA.

Customer tidak perlu login.

---

# CU-005 — View Vehicle Specification

**Priority:** P0

### User Story

> As a Customer, I want to view technical specifications of a vehicle, so that I can evaluate whether the vehicle matches my needs.

### Acceptance Criteria

* Specification ditampilkan berdasarkan vehicle/variant.
* Data specification berasal dari backend.
* Specification dapat dibaca dengan nyaman pada mobile.
* Jika specification tidak tersedia, sistem menampilkan fallback yang sesuai.

---

# CU-006 — View Vehicle Promotion

**Priority:** P0

### User Story

> As a Customer, I want to see promotions applicable to a vehicle, so that I can understand the current offer before submitting an inquiry.

### Acceptance Criteria

* Vehicle detail menampilkan promo aktif jika tersedia.
* Customer dapat membuka detail promo.
* Promo yang sudah expired tidak ditampilkan sebagai active promo.
* Promo menampilkan applicable vehicle/variant jika tersedia.

---

# CU-007 — View Promotion List

**Priority:** P0

### User Story

> As a Customer, I want to browse current promotions, so that I can find attractive offers.

### Acceptance Criteria

* Customer dapat membuka halaman promo.
* Active promotions ditampilkan.
* Setiap promo memiliki:

  * Banner/image.
  * Title.
  * Short description.
  * Period.
  * CTA.
* Expired promo tidak dianggap active.

---

# CU-008 — View Promotion Detail

**Priority:** P0

### User Story

> As a Customer, I want to view detailed promotion information, so that I understand the benefits and requirements of the promotion.

### Acceptance Criteria

Promo detail menampilkan:

* Title.
* Banner.
* Description.
* Benefit.
* Applicable vehicle.
* Start date.
* End date.
* Countdown jika active.
* Voucher jika tersedia.
* Terms & conditions.
* CTA.

---

# CU-009 — View Promotion Countdown

**Priority:** P1

### User Story

> As a Customer, I want to see how much time remains on a promotion, so that I know when the offer expires.

### Acceptance Criteria

* Countdown muncul untuk promo dengan end date.
* Promo `ACTIVE` menampilkan countdown menuju end date.
* Promo `SCHEDULED` menampilkan countdown menuju start date.
* Countdown menunjukkan remaining time.
* Countdown berhenti ketika promo `EXPIRED`.
* Promo `EXPIRED` tidak menampilkan countdown sebagai active.
* Waktu dihitung berdasarkan server/business-defined time source.

---

# CU-010 — View Voucher

**Priority:** P1

### User Story

> As a Customer, I want to see a voucher associated with a promotion, so that I can use the available promotional benefit when contacting Sales.

### Acceptance Criteria

* Voucher ditampilkan jika promo memiliki voucher.
* Voucher hanya ditampilkan ketika valid.
* Expired voucher tidak ditampilkan sebagai valid.
* Customer dapat menyalin voucher code jika UI menyediakan copy action.

---

# CU-011 — Start Vehicle Simulation

**Priority:** P0

### User Story

> As a Customer, I want to simulate my vehicle purchase, so that I can estimate the required down payment and installment.

### Acceptance Criteria

Customer dapat memasukkan:

* Vehicle.
* Variant.
* DP.
* Tenor.
* Parameter financing yang tersedia.

System menampilkan:

* Vehicle price.
* DP.
* Estimated installment.
* Tenor.
* Disclaimer.

---

# CU-012 — Submit Simulation

**Priority:** P0

### User Story

> As a Customer, I want to submit my simulation result, so that I can continue discussing the vehicle with Sales.

### Acceptance Criteria

* Customer dapat melanjutkan dari simulation ke Lead Form.
* Vehicle dan simulation information dapat diteruskan ke Lead Form.
* Customer tidak perlu menginput ulang data vehicle.
* Simulation result dapat dikaitkan dengan Lead.
* Customer dapat melanjutkan ke WhatsApp.

---

# CU-013 — Submit Lead

**Priority:** P0

### User Story

> As a Customer, I want to submit my contact information and vehicle interest, so that Sales can contact me.

### Acceptance Criteria

Lead form minimal memiliki:

* Name.
* WhatsApp (required).
* Email (optional).
* Interested vehicle.
* Variant jika tersedia.
* Promo jika berasal dari promo.
* Message.

Ketika submission berhasil:

* Lead tersimpan di backend.
* Customer mendapatkan success state.
* Customer dapat melanjutkan ke WhatsApp.
* Lead memiliki source.

---

# CU-014 — Validate Lead Form

**Priority:** P0

### User Story

> As a Customer, I want to know when my input is invalid, so that I can correct it before submitting the form.

### Acceptance Criteria

* Required fields divalidasi.
* Format email divalidasi.
* Format WhatsApp divalidasi.
* Error ditampilkan dekat dengan field terkait.
* Submit tidak dapat dilakukan jika validation gagal.
* Backend tetap melakukan validation.

---

# CU-015 — Prevent Duplicate Lead Submission

**Priority:** P0

### User Story

> As a Customer, I want the system to prevent accidental duplicate submission, so that my inquiry is not submitted multiple times.

### Acceptance Criteria

* Submit button disabled selama request berjalan.
* Multiple rapid clicks tidak menghasilkan duplicate lead yang tidak semestinya.
* Request yang sama dapat ditangani secara idempotent jika diperlukan.

---

# CU-016 — Contact Sales via WhatsApp

**Priority:** P0

### User Story

> As a Customer, I want to contact Sales through WhatsApp, so that I can quickly continue my purchase discussion.

### Acceptance Criteria

WhatsApp CTA tersedia dari:

* Car detail.
* Promo detail.
* Simulation.
* Lead success.

Jika context tersedia, WhatsApp message dapat membawa informasi seperti:

* Vehicle.
* Variant.
* Promo.
* Simulation.

---

# CU-017 — View News

**Priority:** P1

### User Story

> As a Customer, I want to read vehicle and promotional news, so that I can get additional information before making a purchase decision.

### Acceptance Criteria

* Customer dapat melihat news list.
* Customer dapat membuka article.
* Article memiliki title.
* Article memiliki thumbnail.
* Article memiliki content.
* Article memiliki publication information.

---

# CU-018 — Use Chatbot

**Priority:** P1

### User Story

> As a Customer, I want to ask common vehicle questions through chat, so that I can get quick answers without waiting for Sales.

### Acceptance Criteria

Chatbot dapat menjawab FAQ yang didukung.

Minimal topic:

* Vehicle.
* Price.
* Promo.
* Simulation.
* Stock.
* Dealer/Sales.

Jika chatbot tidak dapat menjawab:

* Customer diberikan fallback.
* Customer diarahkan ke WhatsApp/Sales.

---

# CU-019 — Mobile Experience

**Priority:** P0

### User Story

> As a Customer using a mobile phone, I want the website to be easy to navigate and use, so that I can submit an inquiry comfortably.

### Acceptance Criteria

* Semua customer pages responsive.
* CTA mudah ditekan.
* Form nyaman digunakan.
* Text dapat dibaca.
* Image tidak menyebabkan layout overflow.
* Navigation dapat digunakan pada mobile.
* Critical funnel dapat diselesaikan melalui mobile.

---

# CU-020 — SEO Friendly Pages

**Priority:** P0

### User Story

> As a Customer coming from search engines, I want vehicle and promotion pages to be discoverable, so that I can directly access relevant information.

### Acceptance Criteria

Public pages memiliki:

* SEO title.
* Meta description.
* Canonical.
* Open Graph.
* Semantic URL.
* Sitemap support.

---

# CU-021 — Landing Page

**Priority:** P2

### User Story

> As a Customer, I want to access a dedicated landing page from a campaign, so that I can directly see the promoted offer and take action.

### Acceptance Criteria

* Landing page dapat diakses dari campaign/ads.
* Landing page memiliki fokus conversion tunggal (promo atau lead).
* Landing page menampilkan:

  * Banner/campaign image.
  * Offer/promo yang dipromosikan.
  * CTA utama (Ajukan Penawaran / WhatsApp).
  * Lead form atau redirect ke Lead Form.
* Source lead `Landing Page` tercatat pada Lead.
* Landing page responsive dan SEO-friendly.
* Landing page dapat dikelola melalui content management jika membutuhkan perubahan tanpa developer.

---

# 5. SALES USER STORIES

---

# SA-001 — Sales Login

**Priority:** P0

### User Story

> As a Sales, I want to securely log in to the Sales Dashboard, so that I can access my Leads.

### Acceptance Criteria

* Sales dapat login dengan credential valid.
* Credential invalid menghasilkan error.
* Sales tidak dapat mengakses dashboard tanpa authentication.
* Session/token ditangani secara secure.
* Sales dapat logout.

---

# SA-002 — View Sales Dashboard

**Priority:** P0

### User Story

> As a Sales, I want to see my Lead summary, so that I know which customers require follow-up.

### Acceptance Criteria

Dashboard minimal menampilkan:

* New leads.
* Contacted leads.
* Follow-up leads.
* Qualified leads.
* Converted leads.

---

# SA-003 — View Lead List

**Priority:** P0

### User Story

> As a Sales, I want to see Leads assigned to me, so that I can prioritize customer follow-ups.

### Acceptance Criteria

Lead list menampilkan:

* Customer name.
* WhatsApp.
* Interested vehicle.
* Promo.
* Source.
* Status.
* Created date.

> Catatan MVP: single sales/team, sehingga Sales melihat seluruh Lead. Filter "assigned to me" baru relevan ketika Sales Assignment (AD-019, P2) dikerjakan.

---

# SA-004 — View Lead Detail

**Priority:** P0

### User Story

> As a Sales, I want to view Lead details, so that I have enough context before contacting the customer.

### Acceptance Criteria

Detail menampilkan:

* Customer information.
* Vehicle interest.
* Variant.
* Promo.
* Simulation.
* Lead source.
* Created time.
* Current status.
* Notes jika tersedia.

---

# SA-005 — Contact Lead via WhatsApp

**Priority:** P0

### User Story

> As a Sales, I want to contact a Lead through WhatsApp, so that I can quickly follow up with the customer.

### Acceptance Criteria

* WhatsApp CTA tersedia.
* Nomor customer digunakan sebagai destination.
* Sales dapat membuka WhatsApp.
* Context Lead dapat digunakan sebagai message template jika tersedia.

---

# SA-006 — Update Lead Status

**Priority:** P0

### User Story

> As a Sales, I want to update Lead status, so that I can track the progress of each customer.

### Acceptance Criteria

Sales dapat mengubah status berdasarkan allowed transition.

Status:

```text
NEW
CONTACTED
FOLLOW_UP
QUALIFIED
CONVERTED
CLOSED
```

System tidak boleh menerima invalid status transition.

---

# SA-007 — Add Sales Note

**Priority:** P1

### User Story

> As a Sales, I want to add notes to a Lead, so that I can record important follow-up information.

### Acceptance Criteria

* Sales dapat membuat note.
* Note memiliki timestamp.
* Note memiliki author.
* Note dapat dilihat pada Lead detail.
* Note tidak dapat diubah oleh unauthorized user.

---

# SA-008 — Track Lead Timeline

**Priority:** P1

### User Story

> As a Sales, I want to see the history of Lead activities, so that I can understand what has happened with the customer.

### Acceptance Criteria

Timeline dapat menampilkan event seperti:

* Lead created.
* Status changed.
* Note added.
* Sales contacted.
* Lead converted.
* Lead closed.

---

# SA-009 — View Qualified Prospects

**Priority:** P1

### User Story

> As a Sales, I want to identify qualified prospects, so that I can prioritize customers with higher purchase intent.

### Acceptance Criteria

* Lead dengan status QUALIFIED dapat diidentifikasi.
* Sales dapat memfilter qualified Lead.
* Detail prospect tetap menyimpan informasi Lead sebelumnya.

---

# SA-010 — View Converted Customers

**Priority:** P1

### User Story

> As a Sales, I want to see converted customers, so that I can track successful sales generated from the platform.

### Acceptance Criteria

* Converted Lead dapat diidentifikasi.
* Data Lead tetap dapat ditelusuri.
* Conversion memiliki timestamp.
* Sales yang menangani Lead dapat diketahui.

---

# 6. ADMIN USER STORIES

---

# AD-001 — Admin Login

**Priority:** P0

### User Story

> As an Admin, I want to securely log in to the Admin Dashboard, so that I can manage platform data.

### Acceptance Criteria

* Admin dapat login.
* Invalid credential ditolak.
* Unauthorized user tidak dapat mengakses Admin Dashboard.
* Admin dapat logout.

---

# AD-002 — View Admin Dashboard

**Priority:** P0

### User Story

> As an Admin, I want to see an overview of platform data, so that I can monitor the current business state.

### Acceptance Criteria

Dashboard menampilkan minimal:

* Total cars.
* Active promos.
* New Leads.
* Active vouchers.
* Stock summary.

---

# AD-003 — Create Car

**Priority:** P0

### User Story

> As an Admin, I want to add a new vehicle, so that the vehicle can be displayed on the website.

### Acceptance Criteria

Admin dapat mengisi:

* Model name.
* Description.
* Images.
* Specifications.
* Category.
* Status.

Setelah berhasil:

* Car tersimpan.
* Car dapat dikelola.
* Car belum otomatis public jika publishing workflow membutuhkan approval/status.

---

# AD-004 — Update Car

**Priority:** P0

### User Story

> As an Admin, I want to update vehicle information, so that customer-facing information remains accurate.

### Acceptance Criteria

Admin dapat mengubah:

* Name.
* Description.
* Image.
* Specification.
* Category.
* Status.

Perubahan ditampilkan pada customer-facing page setelah publish/update sesuai workflow.

---

# AD-005 — Archive Car

**Priority:** P0

### User Story

> As an Admin, I want to archive an unavailable vehicle, so that it no longer appears as an active product while preserving historical data.

### Acceptance Criteria

* Admin dapat archive vehicle.
* Archived vehicle tidak muncul sebagai active vehicle.
* Historical Lead tetap dapat mempertahankan reference terhadap vehicle tersebut.
* Data tidak dihapus secara destructive jika masih memiliki reference.

---

# AD-006 — Manage Vehicle Variant

**Priority:** P0

### User Story

> As an Admin, I want to manage vehicle variants, so that customers can see the correct configuration and pricing.

### Acceptance Criteria

Admin dapat:

* Create variant.
* Update variant.
* Set price.
* Set specification.
* Set availability.
* Assign variant ke vehicle.

---

# AD-007 — Manage Stock Status

**Priority:** P1

### User Story

> As an Admin, I want to update vehicle availability, so that customers receive accurate availability information.

### Acceptance Criteria

Admin dapat mengatur:

* AVAILABLE.
* LIMITED.
* OUT_OF_STOCK.

Customer-facing page menampilkan status yang sesuai.

---

# AD-008 — Create Promotion

**Priority:** P0

### User Story

> As an Admin, I want to create a promotion, so that I can publish current offers without developer assistance.

### Acceptance Criteria

Admin dapat mengisi:

* Title.
* Description.
* Banner.
* Benefit.
* Start date.
* End date.
* Applicable vehicle.
* Terms & conditions.
* CTA.

Promo dapat disimpan sebagai draft.

---

# AD-009 — Publish Promotion

**Priority:** P0

### User Story

> As an Admin, I want to publish a promotion, so that customers can see the current offer.

### Acceptance Criteria

* Admin dapat publish promo.
* Published promo tampil pada customer website.
* Promo sebelum start date tidak dianggap active.
* Promo setelah end date tidak dianggap active.
* Active promo dapat ditampilkan pada homepage/promo page sesuai configuration.

---

# AD-010 — Unpublish Promotion

**Priority:** P1

### User Story

> As an Admin, I want to unpublish a promotion, so that I can remove an offer from the website when necessary.

### Acceptance Criteria

* Admin dapat unpublish promo.
* Promo tidak muncul sebagai active customer-facing content.
* Historical Lead tetap menyimpan reference terhadap promo.

---

# AD-011 — Generate Voucher

**Priority:** P1

### User Story

> As an Admin, I want to generate a voucher code for a promotion, so that I can provide customers with a promotional code.

### Acceptance Criteria

Voucher memiliki:

* Code.
* Promo.
* Start date.
* End date.
* Status.
* Usage limit jika digunakan.

Code harus unique.

---

# AD-012 — Manage Voucher

**Priority:** P1

### User Story

> As an Admin, I want to manage voucher status and validity, so that invalid offers cannot be used or displayed.

### Acceptance Criteria

Admin dapat:

* View voucher.
* Enable/disable voucher.
* Update validity jika allowed.
* View associated promo.

Expired voucher tidak dianggap valid.

---

# AD-013 — Create Banner

**Priority:** P1

### User Story

> As an Admin, I want to create a promotional banner, so that I can update campaign messaging without developer assistance.

### Acceptance Criteria

Admin dapat:

* Upload image.
* Set title.
* Set CTA.
* Set destination.
* Set active period.
* Enable/disable banner.

---

# AD-014 — Manage News

**Priority:** P1

### User Story

> As an Admin, I want to create and publish news articles, so that I can continuously update website content.

### Acceptance Criteria

Admin dapat:

* Create article.
* Save draft.
* Edit article.
* Publish.
* Unpublish.
* Archive.

Article memiliki:

* Title.
* Slug.
* Thumbnail.
* Content.
* Publication information.

---

# AD-015 — View Leads

**Priority:** P0

### User Story

> As an Admin, I want to view all Leads generated by the website, so that I can monitor sales opportunities.

### Acceptance Criteria

Admin dapat melihat:

* Name.
* WhatsApp.
* Email.
* Vehicle.
* Variant.
* Promo.
* Source.
* Sales.
* Status.
* Created date.

---

# AD-016 — Filter Leads

**Priority:** P1

### User Story

> As an Admin, I want to filter Leads, so that I can analyze specific groups of opportunities.

### Acceptance Criteria

Filter minimal dapat berdasarkan:

* Status.
* Vehicle.
* Promo.
* Source.
* Sales.
* Date range.

---

# AD-017 — View Lead Detail as Admin

**Priority:** P0

### User Story

> As an Admin, I want to view complete Lead details, so that I can monitor customer opportunities.

### Acceptance Criteria

Admin dapat melihat:

* Customer data.
* Vehicle interest.
* Promo.
* Simulation.
* Source.
* Status.
* Assigned Sales.
* Timeline.
* Notes.

---

# AD-018 — Manage Sales

**Priority:** P2

### User Story

> As an Admin, I want to manage Sales accounts, so that authorized Sales can access the platform.

### Acceptance Criteria

Admin dapat:

* Create Sales account.
* Activate account.
* Deactivate account.
* View Sales.
* Manage basic Sales information.

Deactivated Sales tidak dapat login.

---

# AD-019 — Assign Lead to Sales

**Priority:** P2

### User Story

> As an Admin, I want to assign a Lead to a Sales, so that each opportunity has a responsible person.

### Acceptance Criteria

* Admin dapat assign Lead.
* Assigned Sales dapat melihat Lead.
* Assignment tersimpan.
* Assignment change dapat dilacak jika audit trail tersedia.

---

# AD-020 — Manage Customer-facing Content

**Priority:** P0

### User Story

> As an Admin, I want to update customer-facing content without developer assistance, so that the website can remain up to date.

### Acceptance Criteria

Admin dapat mengelola content yang memang termasuk dalam CMS scope:

* Cars.
* Variants.
* Promotions.
* Vouchers.
* Banners.
* News.

Perubahan tidak membutuhkan code deployment.

---

# AD-021 — Manage FAQ

**Priority:** P1

### User Story

> As an Admin, I want to create and manage FAQ content, so that customers can find answers to common questions.

### Acceptance Criteria

Admin dapat:

* Create FAQ.
* Edit FAQ.
* Save draft.
* Publish/unpublish.
* Archive.

FAQ memiliki:

* Question.
* Answer.
* Category jika diperlukan.
* Order/priority.
* Publish status.

FAQ yang published tampil pada halaman FAQ publik dan dapat digunakan sebagai sumber jawaban chatbot.

---

# 7. SYSTEM USER STORIES

---

# SY-001 — Validate Backend Input

**Priority:** P0

### User Story

> As a System, I want to validate all incoming requests on the backend, so that invalid or malicious data cannot be stored.

### Acceptance Criteria

* Backend melakukan validation.
* Invalid request menghasilkan structured error.
* Frontend validation tidak dianggap sebagai security boundary.

---

# SY-002 — Enforce Authorization

**Priority:** P0

### User Story

> As a System, I want to enforce role-based authorization, so that users can only access resources permitted to them.

### Acceptance Criteria

Roles minimal:

```text
SALES
ADMIN
```

Customer tidak memiliki account pada MVP, sehingga tidak ada role `CUSTOMER` di sisi authentication.

Unauthorized request ditolak.

---

# SY-003 — Handle Lead Idempotency

**Priority:** P0

### User Story

> As a System, I want to prevent accidental duplicate Lead creation, so that one customer action does not generate multiple business records.

### Acceptance Criteria

Repeated identical requests dalam kondisi yang sama tidak menghasilkan duplicate Lead yang tidak diinginkan.

---

# SY-004 — Track Lead Source

**Priority:** P0

### User Story

> As a System, I want to record where a Lead originated, so that the business can measure which channel generates Leads.

### Acceptance Criteria

Lead source dapat berasal dari:

* Homepage.
* Product detail.
* Promo.
* Simulation.
* Landing page.
* Campaign.
* Chat.
* Other.

List ini mengikuti canonical Lead Source pada Business Context §6.

Source tersimpan bersama Lead.

---

# SY-005 — Track Analytics Events

**Priority:** P1

### User Story

> As a System, I want to record important customer events, so that the business can measure the conversion funnel.

### Acceptance Criteria

System dapat track minimal:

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

> Tool pengukuran: **Plausible** (Technical SOT §8/§61). Event dikirim dari frontend; `lead_created` tetap bersumber dari DB Lead, bukan analytics.

---

# SY-006 — Handle Expired Promotion

**Priority:** P0

### User Story

> As a System, I want to automatically determine whether a promotion is active based on its validity period, so that expired promotions are not treated as active.

### Acceptance Criteria

Promotion state ditentukan berdasarkan:

```text
current time
start date
end date
```

Expired promotion tidak dapat dianggap active oleh backend.

---

# SY-007 — Handle Expired Voucher

**Priority:** P1

### User Story

> As a System, I want to validate voucher validity, so that expired or disabled voucher codes are not treated as valid.

### Acceptance Criteria

Voucher invalid jika:

* Disabled.
* Before start date.
* After end date.
* Exceeded usage limit jika usage limit diterapkan.

---

# SY-008 — Notify Sales of New Lead

**Priority:** P1

### User Story

> As a System, I want to notify Sales when a new Lead is created, so that follow-up can begin promptly.

### Acceptance Criteria

* Notifikasi dibuat ketika Lead baru berhasil tersimpan.
* Notifikasi menampilkan informasi dasar:

  * Customer name.
  * Interested vehicle.
  * Source.
  * Waktu submission.
* Notifikasi terlihat oleh Sales pada Sales Dashboard.
* Notifikasi dapat ditandai sudah dilihat/dibaca jika diperlukan.
* Kegagalan notifikasi tidak boleh menghambat proses penyimpanan Lead.

---

# SY-009 — Track Audit Metadata

**Priority:** P1

### User Story

> As a System, I want to record audit metadata for important data changes, so that changes can be traced.

### Acceptance Criteria

Perubahan penting menyimpan metadata:

* Created by.
* Created at.
* Updated by.
* Updated at.

Metadata wajib untuk data:

* Promo.
* Price.
* Stock.
* Voucher.

Metadata tersimpan pada data terkait atau audit record.

---

# 8. CROSS-FUNCTIONAL ACCEPTANCE CRITERIA

Setiap feature yang masuk release harus memenuhi:

### Functional

* Happy path berjalan.
* Validation berjalan.
* Error state tersedia.
* Empty state tersedia.
* Loading state tersedia.

### Responsive

* Mobile.
* Tablet.
* Desktop.

### Security

* Authentication jika diperlukan.
* Authorization.
* Backend validation.

### Performance

* Tidak menyebabkan unnecessary API request.
* Image dioptimalkan.
* Public page tetap performant.

### Accessibility

* Keyboard navigation.
* Semantic HTML.
* Label.
* Focus state.

### Testing

Feature critical harus memiliki:

* Unit test jika terdapat business logic.
* Integration test untuk API/business flow.
* E2E test untuk critical user journey.

---

# 9. MVP USER STORY MAP

## Customer

```text
DISCOVER
├── CU-001 Homepage
├── CU-002 Car Catalog
├── CU-003 Filter
└── CU-017 News

EVALUATE
├── CU-004 Car Detail
├── CU-005 Specification
├── CU-006 Vehicle Promotion
├── CU-007 Promo List
├── CU-008 Promo Detail
└── CU-010 Voucher

CALCULATE
├── CU-011 Simulation
└── CU-012 Submit Simulation

CONVERT
├── CU-013 Lead
├── CU-014 Validation
├── CU-015 Duplicate Protection
└── CU-016 WhatsApp

CAMPAIGN (P2)
└── CU-021 Landing Page
```

---

# 10. Sales User Story Map

```text
ACCESS
└── SA-001 Login

MONITOR
├── SA-002 Dashboard
└── SA-003 Lead List

UNDERSTAND
└── SA-004 Lead Detail

FOLLOW UP
├── SA-005 WhatsApp
├── SA-006 Status
├── SA-007 Notes
└── SA-008 Timeline

CONVERT
├── SA-009 Qualified Prospect
└── SA-010 Converted Customer
```

---

# 11. Admin User Story Map

```text
ACCESS
└── AD-001 Login

MONITOR
└── AD-002 Dashboard

PRODUCT
├── AD-003 Create Car
├── AD-004 Update Car
├── AD-005 Archive Car
├── AD-006 Variant
└── AD-007 Stock

CAMPAIGN
├── AD-008 Create Promo
├── AD-009 Publish Promo
├── AD-010 Unpublish Promo
├── AD-011 Voucher
├── AD-012 Manage Voucher
└── AD-013 Banner

CONTENT
├── AD-014 News
└── AD-021 FAQ

LEADS
├── AD-015 View Leads
├── AD-016 Filter Leads
└── AD-017 Lead Detail

SALES
├── AD-018 Manage Sales
└── AD-019 Assign Lead

CMS
└── AD-020 Manage Customer Content
```

---

# 12. MVP Release Boundary

## Release 1 — Core Sales Funnel

Must have:

```text
Homepage
Car Catalog
Car Detail
Promo
Simulation
Lead Form
WhatsApp
Admin Car
Admin Promo
Admin Lead
Sales Lead
Authentication
```

## Release 2 — Content & Conversion Enhancement

```text
Voucher
Banner
News
Stock Status
Chatbot
FAQ
Sales Notes
Lead Timeline
Notification
Audit Metadata
Analytics
```

## Release 3 — Scale

```text
Landing Page
Sales Assignment
CRM
Customer Account
Multi-branch
Financing Integration
Inventory Integration
Test Drive
Advanced Analytics
WhatsApp Business API
```

---

# 13. Critical Business Journey

User Story implementation harus memastikan journey berikut dapat berjalan end-to-end.

> Label journey di bawah (A–F) adalah padanan dari E2E Journey pada PRD §65: Journey A/C = Customer, Journey B = Promo, Journey D = Admin, Journey E = Admin Promo, Journey F = Sales.

## Journey A — Vehicle to Lead

```text
Customer
 ↓
Homepage
 ↓
Car Catalog
 ↓
Car Detail
 ↓
Ajukan Penawaran
 ↓
Lead Form
 ↓
Submit
 ↓
Lead Created
 ↓
WhatsApp
 ↓
Sales
```

---

## Journey B — Promo to Lead

```text
Customer
 ↓
Promo
 ↓
Promo Detail
 ↓
Countdown
 ↓
Voucher
 ↓
Ajukan Penawaran
 ↓
Lead
 ↓
WhatsApp
 ↓
Sales
```

---

## Journey C — Simulation to Lead

```text
Customer
 ↓
Car Detail
 ↓
Simulation
 ↓
Input DP + Tenor
 ↓
Simulation Result
 ↓
Ajukan Penawaran
 ↓
Lead
 ↓
Sales
```

---

## Journey D — Admin to Customer

```text
Admin
 ↓
Create Car
 ↓
Publish
 ↓
Backend
 ↓
Customer Website
 ↓
Car Appears
```

---

## Journey E — Admin Promo to Customer

```text
Admin
 ↓
Create Promo
 ↓
Set Start/End
 ↓
Publish
 ↓
Customer
 ↓
Promo Appears
 ↓
Countdown
```

---

## Journey F — Lead to Sales

```text
Customer
 ↓
Submit Lead
 ↓
Backend
 ↓
Lead Created
 ↓
Sales Dashboard
 ↓
Sales Opens Lead
 ↓
WhatsApp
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

# 14. Definition of Done

User story dianggap **Done** apabila:

1. Acceptance criteria terpenuhi.
2. UI telah diimplementasikan.
3. API/business logic telah diimplementasikan.
4. Validation tersedia.
5. Loading state tersedia.
6. Error state tersedia.
7. Empty state tersedia jika applicable.
8. Responsive.
9. Authorization sesuai role.
10. Unit/integration test tersedia sesuai kebutuhan.
11. Critical E2E flow berjalan.
12. Tidak ada critical/high bug.
13. Product/QA telah melakukan acceptance.
14. Documentation/API contract diperbarui jika terjadi perubahan.

---

# 15. Backlog Ownership

### Product

Responsible for:

* Requirement.
* Priority.
* Acceptance criteria.
* Business rule.
* Product acceptance.

### Frontend

Responsible for:

* Customer UI.
* Sales UI.
* Admin UI.
* API integration.
* Client-side validation.
* Frontend testing.

### Backend

Responsible for:

* API.
* Business logic.
* Data validation.
* Authorization.
* Persistence.
* Backend testing.

### QA

Responsible for:

* Test case.
* Functional testing.
* Regression.
* E2E testing.
* Acceptance validation.

---

# 16. Final Backlog Principle

User stories harus tetap berorientasi pada **business outcome**, bukan implementation detail.

Contoh:

**Good:**

> As a Customer, I want to submit my vehicle interest so that Sales can contact me.

**Not recommended:**

> As a Customer, I want the frontend to call POST `/api/v1/leads`.

Endpoint adalah implementation detail dan seharusnya didefinisikan dalam API/Technical SOT, bukan menjadi user story.

---

# 17. Product North Star

Seluruh backlog pada platform ini pada akhirnya harus mendukung:

> **Membawa customer dari melihat mobil sampai menjadi Lead yang dapat langsung ditindaklanjuti oleh Sales dengan friction seminimal mungkin.**

Primary funnel:

```text
TRAFFIC
   ↓
VEHICLE / PROMO
   ↓
INTEREST
   ↓
SIMULATION
   ↓
LEAD
   ↓
WHATSAPP
   ↓
SALES FOLLOW-UP
   ↓
PROSPECT
   ↓
CUSTOMER
```

User stories di luar funnel tersebut tetap diperbolehkan selama mendukung **customer experience, sales effectiveness, content management, operational efficiency, atau scalability**.
