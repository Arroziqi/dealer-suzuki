# Database Schema — Suzuki Sales Platform

**Document Type:** Technical Spec (Source of Truth untuk implementasi DB)
**Related Documents:** `business/non_functional_req.md` §14-16 (pgx/sqlc/migration), `business/prd.md` §61, `tasks/00-shared.md` SHD-T6

---

# 1. Konvensi

* Database: **PostgreSQL**.
* Access: **pgx + sqlc** — migration via **golang-migrate**.
* Nama tabel: **plural snake_case** (`leads`, `lead_notes`).
* Kolom: snake_case; `created_at`/`updated_at` bertipe `timestamptz` dengan default `now()`.
* Semua `id` = `BIGSERIAL PRIMARY KEY`.
* Soft delete: status `ARCHIVED`/`is_active=false` — tidak ada hard delete untuk data dengan historical reference.
* Migration ada di `specs/migrations/`, format `NNNNNN_create_<area>.up.sql` / `.down.sql`.
* Enum PostgreSQL; referensi canonical di `business/business_context.md`.

---

# 2. Enums

| Enum                | Values                                                               | Keterangan                          |
| ------------------- | -------------------------------------------------------------------- | ----------------------------------- |
| `user_role`         | `ADMIN`, `SALES`                                                     | role auth                           |
| `car_status`        | `DRAFT`, `PUBLISHED`, `ARCHIVED`                                     | content lifecycle car               |
| `content_status`    | `DRAFT`, `PUBLISHED`, `UNPUBLISHED`, `ARCHIVED`                       | news, faqs                          |
| `promo_status`      | `DRAFT`, `PUBLISHED`, `UNPUBLISHED`                                  | publishing; SCHEDULED/ACTIVE/EXPIRED dihitung dari tanggal |
| `availability_status` | `AVAILABLE`, `LIMITED`, `OUT_OF_STOCK`                             | stock                               |
| `lead_source`       | `homepage`, `product_detail`, `promo`, `simulation`, `landing_page`, `campaign`, `chat`, `other` | canonical source |
| `lead_status`       | `NEW`, `CONTACTED`, `FOLLOW_UP`, `QUALIFIED`, `CONVERTED`, `CLOSED`   | lifecycle lead                      |
| `voucher_status`    | `ACTIVE`, `INACTIVE`                                                  |                                     |
| `notification_type` | `new_lead`                                                            | extensible                          |
| `timeline_event`    | `created`, `status_changed`, `note_added`, `contacted`, `converted`, `closed` | lead timeline |

> **Promo status**: kolom `status` menyimpan publishing state (`DRAFT`/`PUBLISHED`/`UNPUBLISHED`). State time-based `SCHEDULED`/`ACTIVE`/`EXPIRED` dihitung di domain layer dari `start_date`/`end_date` (PRD §14, SY-006). Tidak disimpan di kolom.

---

# 3. Tables

## 3.1 `users`

| Column        | Type          | Constraint            |
| ------------- | ------------- | --------------------- |
| id            | BIGSERIAL     | PK                    |
| role          | user_role     | NOT NULL DEFAULT 'ADMIN' |
| name          | VARCHAR(120)  | NOT NULL              |
| email         | VARCHAR(255)  | NOT NULL UNIQUE       |
| password_hash | TEXT          | NOT NULL              |
| is_active     | BOOLEAN       | NOT NULL DEFAULT true |
| created_at    | timestamptz   | DEFAULT now()         |
| updated_at    | timestamptz   | DEFAULT now()         |

## 3.2 `cars`

| Column            | Type          | Constraint             |
| ----------------- | ------------- | ---------------------- |
| id                | BIGSERIAL     | PK                     |
| slug              | VARCHAR(160)  | NOT NULL UNIQUE        |
| name              | VARCHAR(160)  | NOT NULL               |
| category          | VARCHAR(80)   |                        |
| short_description | TEXT          |                        |
| description       | TEXT          |                        |
| status            | car_status    | NOT NULL DEFAULT 'DRAFT' |
| created_by        | BIGINT        | FK → users.id (SET NULL) |
| updated_by        | BIGINT        | FK → users.id (SET NULL) |
| created_at        | timestamptz   | DEFAULT now()          |
| updated_at        | timestamptz   | DEFAULT now()          |

Index: UNIQUE(slug) · idx_cars_status

## 3.3 `car_images`

| Column   | Type        | Constraint                       |
| -------- | ----------- | -------------------------------- |
| id       | BIGSERIAL   | PK                               |
| car_id   | BIGINT      | NOT NULL FK → cars.id CASCADE    |
| url      | TEXT        | NOT NULL                         |
| position | INT         | NOT NULL DEFAULT 0               |
| created_at | timestamptz | DEFAULT now()                  |

Index: idx_car_images_car_id

## 3.4 `variants`

| Column       | Type          | Constraint                        |
| ------------ | ------------- | --------------------------------- |
| id           | BIGSERIAL     | PK                                |
| car_id       | BIGINT        | NOT NULL FK → cars.id CASCADE     |
| name         | VARCHAR(160)  | NOT NULL                          |
| price        | NUMERIC(14,2) | NOT NULL                          |
| transmission | VARCHAR(40)   |                                   |
| color        | VARCHAR(80)   |                                   |
| specs        | JSONB         | NOT NULL DEFAULT '{}'             |
| is_active    | BOOLEAN       | NOT NULL DEFAULT true             |
| created_at   | timestamptz   | DEFAULT now()                     |
| updated_at   | timestamptz   | DEFAULT now()                     |

Index: idx_variants_car_id · UNIQUE(car_id, name)

## 3.5 `stocks`

| Column     | Type                 | Constraint                          |
| ---------- | -------------------- | ----------------------------------- |
| id         | BIGSERIAL            | PK                                  |
| variant_id | BIGINT               | NOT NULL UNIQUE FK → variants.id CASCADE |
| status     | availability_status  | NOT NULL DEFAULT 'AVAILABLE'        |
| quantity   | INT                  | nullable                            |
| updated_by | BIGINT               | FK → users.id (SET NULL)            |
| updated_at | timestamptz          | DEFAULT now()                       |

## 3.6 `promos`

| Column       | Type          | Constraint              |
| ------------ | ------------- | ----------------------- |
| id           | BIGSERIAL     | PK                      |
| title        | VARCHAR(200)  | NOT NULL                |
| slug         | VARCHAR(160)  | NOT NULL UNIQUE         |
| description  | TEXT          |                         |
| banner_url   | TEXT          |                         |
| benefit      | TEXT          |                         |
| terms        | TEXT          |                         |
| start_date   | timestamptz   |                         |
| end_date     | timestamptz   |                         |
| status       | promo_status  | NOT NULL DEFAULT 'DRAFT' |
| cta_label    | VARCHAR(80)   |                         |
| cta_url      | TEXT          |                         |
| created_by   | BIGINT        | FK → users.id (SET NULL) |
| updated_by   | BIGINT        | FK → users.id (SET NULL) |
| created_at   | timestamptz   | DEFAULT now()           |
| updated_at   | timestamptz   | DEFAULT now()           |

Index: idx_promos_status_dates (status, start_date, end_date)

## 3.7 `promo_cars`

| Column     | Type      | Constraint                                  |
| ---------- | --------- | ------------------------------------------- |
| id         | BIGSERIAL | PK                                          |
| promo_id   | BIGINT    | NOT NULL FK → promos.id CASCADE             |
| car_id     | BIGINT    | NOT NULL FK → cars.id CASCADE               |
| variant_id | BIGINT    | NULL FK → variants.id CASCADE               |

Index: UNIQUE(promo_id, car_id, variant_id)

## 3.8 `vouchers`

| Column       | Type          | Constraint                         |
| ------------ | ------------- | ---------------------------------- |
| id           | BIGSERIAL     | PK                                 |
| code         | VARCHAR(60)   | NOT NULL UNIQUE                    |
| promo_id     | BIGINT        | NOT NULL FK → promos.id CASCADE    |
| start_date   | timestamptz   |                                    |
| end_date     | timestamptz   |                                    |
| status       | voucher_status| NOT NULL DEFAULT 'ACTIVE'          |
| usage_limit  | INT           | nullable                           |
| used_count   | INT           | NOT NULL DEFAULT 0                 |
| created_by   | BIGINT        | FK → users.id (SET NULL)           |
| created_at   | timestamptz   | DEFAULT now()                      |
| updated_at   | timestamptz   | DEFAULT now()                      |

## 3.9 `banners`

| Column      | Type        | Constraint           |
| ----------- | ----------- | -------------------- |
| id          | BIGSERIAL   | PK                   |
| title       | VARCHAR(200)|                      |
| image_url   | TEXT        | NOT NULL             |
| cta_label   | VARCHAR(80) |                      |
| cta_url     | TEXT        |                      |
| destination | VARCHAR(200)|                      |
| start_date  | timestamptz |                      |
| end_date    | timestamptz |                      |
| is_active   | BOOLEAN     | NOT NULL DEFAULT true |
| position    | INT         | NOT NULL DEFAULT 0   |
| created_at  | timestamptz | DEFAULT now()        |
| updated_at  | timestamptz | DEFAULT now()        |

## 3.10 `news`

| Column           | Type           | Constraint                    |
| ---------------- | -------------- | ----------------------------- |
| id               | BIGSERIAL      | PK                            |
| title            | VARCHAR(200)   | NOT NULL                      |
| slug             | VARCHAR(160)   | NOT NULL UNIQUE               |
| thumbnail_url    | TEXT           |                               |
| content          | TEXT           | NOT NULL                      |
| author           | VARCHAR(120)   |                               |
| status           | content_status | NOT NULL DEFAULT 'DRAFT'      |
| published_at     | timestamptz    |                               |
| seo_title        | VARCHAR(200)   |                               |
| seo_description  | TEXT           |                               |
| created_by       | BIGINT         | FK → users.id (SET NULL)      |
| updated_by       | BIGINT         | FK → users.id (SET NULL)      |
| created_at       | timestamptz    | DEFAULT now()                 |
| updated_at       | timestamptz    | DEFAULT now()                 |

Index: idx_news_status_published (status, published_at)

## 3.11 `faqs`

| Column       | Type           | Constraint                |
| ------------ | -------------- | ------------------------- |
| id           | BIGSERIAL      | PK                        |
| question     | TEXT           | NOT NULL                  |
| answer       | TEXT           | NOT NULL                  |
| category     | VARCHAR(80)    |                           |
| sort_order   | INT            | NOT NULL DEFAULT 0        |
| status       | content_status | NOT NULL DEFAULT 'DRAFT'  |
| created_by   | BIGINT         | FK → users.id (SET NULL)  |
| updated_by   | BIGINT         | FK → users.id (SET NULL)  |
| created_at   | timestamptz    | DEFAULT now()             |
| updated_at   | timestamptz    | DEFAULT now()             |

## 3.12 `simulations`

| Column        | Type          | Constraint                  |
| ------------- | ------------- | --------------------------- |
| id            | BIGSERIAL     | PK                          |
| car_id        | BIGINT        | FK → cars.id (SET NULL)     |
| variant_id    | BIGINT        | FK → variants.id (SET NULL) |
| price         | NUMERIC(14,2) |                             |
| dp            | NUMERIC(14,2) |                             |
| tenor         | INT           |                             |
| interest_rate | NUMERIC(5,2)  |                             |
| installment   | NUMERIC(14,2) |                             |
| created_at    | timestamptz   | DEFAULT now()               |

## 3.13 `leads`

| Column           | Type         | Constraint                        |
| ---------------- | ------------ | --------------------------------- |
| id               | BIGSERIAL    | PK                                |
| name             | VARCHAR(120) | NOT NULL                          |
| whatsapp         | VARCHAR(20)  | NOT NULL                          |
| email            | VARCHAR(255) | NULL (optional)                   |
| source           | lead_source  | NOT NULL                          |
| car_id           | BIGINT       | FK → cars.id (SET NULL)           |
| variant_id       | BIGINT       | FK → variants.id (SET NULL)       |
| promo_id         | BIGINT       | FK → promos.id (SET NULL)         |
| simulation_id    | BIGINT       | FK → simulations.id (SET NULL)    |
| message          | TEXT         |                                   |
| status           | lead_status  | NOT NULL DEFAULT 'NEW'            |
| assigned_sales_id| BIGINT       | FK → users.id (SET NULL)          |
| idempotency_key  | VARCHAR(100) | UNIQUE (nullable)                 |
| created_at       | timestamptz  | DEFAULT now()                     |
| updated_at       | timestamptz  | DEFAULT now()                     |

Index: idx_leads_status_created (status, created_at) · idx_leads_source · idx_leads_assigned (assigned_sales_id)

## 3.14 `lead_notes`

| Column    | Type       | Constraint                      |
| --------- | ---------- | ------------------------------- |
| id        | BIGSERIAL  | PK                              |
| lead_id   | BIGINT     | NOT NULL FK → leads.id CASCADE  |
| note      | TEXT       | NOT NULL                        |
| author_id | BIGINT     | FK → users.id (SET NULL)        |
| created_at| timestamptz | DEFAULT now()                  |

Index: idx_lead_notes_lead_id

## 3.15 `lead_timeline`

| Column      | Type           | Constraint                      |
| ----------- | -------------- | ------------------------------- |
| id          | BIGSERIAL      | PK                              |
| lead_id     | BIGINT         | NOT NULL FK → leads.id CASCADE  |
| event       | timeline_event | NOT NULL                        |
| description | TEXT           |                                 |
| data        | JSONB          | NOT NULL DEFAULT '{}'           |
| created_by  | BIGINT         | FK → users.id (SET NULL)        |
| created_at  | timestamptz    | DEFAULT now()                   |

Index: idx_lead_timeline_lead (lead_id, created_at)

## 3.16 `notifications`

| Column     | Type             | Constraint                       |
| ---------- | ---------------- | -------------------------------- |
| id         | BIGSERIAL        | PK                               |
| user_id    | BIGINT           | NOT NULL FK → users.id CASCADE   |
| type       | notification_type| NOT NULL DEFAULT 'new_lead'      |
| title      | VARCHAR(200)     | NOT NULL                         |
| message    | TEXT             |                                  |
| data       | JSONB            | NOT NULL DEFAULT '{}'            |
| read_at    | timestamptz      | NULL                             |
| created_at | timestamptz      | DEFAULT now()                    |

Index: idx_notifications_user (user_id, read_at, created_at)

---

# 4. Relasi Overview

```text
users ──< cars.created_by / updated_by
users ──< leads.assigned_sales_id
users ──< lead_notes.author_id
users ──< notifications.user_id

cars 1─< car_images
cars 1─< variants 1─1 stocks
promos 1─< promo_cars >─ cars / variants
promos 1─< vouchers

cars 1─< leads.car_id
variants 1─< leads.variant_id
promos 1─< leads.promo_id
simulations 1─< leads.simulation_id

leads 1─< lead_notes
leads 1─< lead_timeline
```

---

# 5. Catatan Implementasi

* `simulations` disimpan agar lead bisa direferensikan ke hasil simulasi (PRD §61).
* `idempotency_key` di `leads` untuk proteksi duplicate submission (PRD §21, SY-003).
* Soft delete: `cars.status = ARCHIVED`, `is_active=false` pada users/variants/banners — historical lead tetap valid.
* Timestamp waktu: selalu `timestamptz`, countdown & promo state dihitung dari server time (SY-006).
