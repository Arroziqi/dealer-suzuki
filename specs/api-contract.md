# API Contract — Suzuki Sales Platform

**Document Type:** Technical Spec (Source of Truth untuk komunikasi frontend-backend)
**Status:** Source of Truth
**Related Documents:** `openapi.yaml` (canonical contract), `business/non_functional_req.md` §19-21, `business/prd.md` §39-40, `business/engineering_constitution.md` §5

---

# 1. Standar Umum

* Base URL: **`/api/v1`**
* Format: JSON.
* **Response envelope** (wajib, kecuali ditentukan lain):

```json
{ "data": {}, "meta": {} }
```

Error:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "Invalid request", "details": {} } }
```

* HTTP status sesuai semantik:

```text
200 OK · 201 Created · 204 No Content
400 Bad Request · 401 Unauthorized · 403 Forbidden · 404 Not Found · 409 Conflict · 422 Unprocessable Entity · 429 Too Many Requests · 500 Internal Server Error
```

* **Pagination**: list memakai `?page=1&limit=20` (default 20, max 100). Respons `meta`:

```json
"meta": { "page": 1, "limit": 20, "total": 57, "total_pages": 3 }
```

* **Field filtering**: respons hanya field yang dibutuhkan (dto). Dilarang kirim entity/record DB mentah (konstitusi §5.2).
* **Auth**: public endpoint tanpa auth. Admin/Sales pakai `Authorization: Bearer <access_token>`.
* **Idempotency**: `POST /leads` wajib idempotent (header `Idempotency-Key`).
* **Rate limit**: `POST /leads`, `POST /simulations`, `POST /auth/login`, `POST /chat` → `429` + header `X-RateLimit-*`.
* Kontrak canonical: `openapi.yaml`. Perubahan API wajib update `api-contract.md` + `openapi.yaml` sebelum merge.

---

# 2. Enum Values (Response)

```text
car.status       : DRAFT | PUBLISHED | ARCHIVED
variant          : (fields di bawah)
stock.status     : AVAILABLE | LIMITED | OUT_OF_STOCK
promo.status     : DRAFT | PUBLISHED | UNPUBLISHED   (content)
promo.state      : SCHEDULED | ACTIVE | EXPIRED | DRAFT | INACTIVE  (dihitung server, SY-006)
lead.source      : homepage | product_detail | promo | simulation | landing_page | campaign | chat | other
lead.status      : NEW | CONTACTED | FOLLOW_UP | QUALIFIED | CONVERTED | CLOSED
voucher.status   : ACTIVE | INACTIVE
user.role        : ADMIN | SALES
notification.type: new_lead
```

---

# 3. Public API

## 3.1 `GET /cars`

List katalog.

Query: `page`, `limit`, `category`, `min_price`, `max_price`, `transmission`, `availability`.

```json
{
  "data": [
    {
      "id": 1,
      "slug": "suzuki-xl7",
      "name": "Suzuki XL7",
      "category": "SUV",
      "short_description": "7-seater SUV",
      "starting_price": 265000000,
      "image": "https://cdn.example.com/cars/xl7-main.webp",
      "status": "PUBLISHED",
      "availability": "AVAILABLE",
      "has_promo": true
    }
  ],
  "meta": { "page": 1, "limit": 20, "total": 12, "total_pages": 1 }
}
```

## 3.2 `GET /cars/{slug}`

```json
{
  "data": {
    "id": 1,
    "slug": "suzuki-xl7",
    "name": "Suzuki XL7",
    "category": "SUV",
    "short_description": "...",
    "description": "...",
    "images": [{ "url": "...", "position": 0 }],
    "variants": [
      {
        "id": 10,
        "name": "XL7 Zeta AT",
        "price": 265000000,
        "transmission": "Automatic",
        "color": "Pearl White",
        "specs": { "engine": "1.5L", "seats": 7 },
        "availability": "AVAILABLE"
      }
    ],
    "promos": [
      { "id": 3, "title": "Promo Agustus", "slug": "promo-agustus", "state": "ACTIVE" }
    ]
  }
}
```

## 3.3 `GET /promos`

Query: `page`, `limit`, `state` (`active`|`scheduled`|`expired`).

```json
{
  "data": [
    {
      "id": 3,
      "slug": "promo-agustus",
      "title": "Promo Agustus",
      "banner_url": "...",
      "description": "...",
      "state": "ACTIVE",
      "start_date": "2026-08-01T00:00:00Z",
      "end_date": "2026-08-31T23:59:59Z",
      "cta_label": "Ajukan Penawaran",
      "cta_url": null
    }
  ],
  "meta": { "page": 1, "limit": 20, "total": 5, "total_pages": 1 }
}
```

## 3.4 `GET /promos/{slug}`

```json
{
  "data": {
    "id": 3,
    "slug": "promo-agustus",
    "title": "Promo Agustus",
    "banner_url": "...",
    "description": "...",
    "benefit": "...",
    "terms": "...",
    "state": "ACTIVE",
    "start_date": "...",
    "end_date": "...",
    "applicable_vehicles": [ { "id": 1, "name": "Suzuki XL7", "slug": "suzuki-xl7" } ],
    "voucher": {
      "code": "SUZUKI2026",
      "status": "ACTIVE",
      "valid": true
    },
    "cta_label": "Ajukan Penawaran",
    "cta_url": null
  }
}
```

## 3.5 `GET /news`

Query: `page`, `limit`. Hanya `PUBLISHED`.

```json
{
  "data": [
    { "id": 1, "slug": "tips-memilih-mobil", "title": "Tips Memilih Mobil", "thumbnail_url": "...", "published_at": "...", "author": "Suzuki Dealer" }
  ],
  "meta": { "page": 1, "limit": 20, "total": 8, "total_pages": 1 }
}
```

## 3.6 `GET /news/{slug}`

```json
{ "data": { "id": 1, "slug": "tips-memilih-mobil", "title": "...", "content": "...", "thumbnail_url": "...", "published_at": "...", "author": "..." } }
```

## 3.7 `GET /faqs`

```json
{ "data": [ { "id": 1, "question": "Berapa harga XL7?", "answer": "Mulai dari Rp265.000.000", "category": "Harga" } ] }
```

## 3.8 `POST /simulations`

Idempoten tidak wajib. Body:

```json
{ "car_id": 1, "variant_id": 10, "price": 265000000, "dp": 50000000, "tenor": 36 }
```

Response `201`:

```json
{
  "data": {
    "id": 5,
    "car_id": 1,
    "variant_id": 10,
    "price": 265000000,
    "dp": 50000000,
    "tenor": 36,
    "interest_rate": 7.00,
    "installment": 6930000,
    "disclaimer": "Hasil simulasi merupakan estimasi..."
  }
}
```

> Formula: placeholder flat rate (Technical SOT §35). `interest_rate` dari config.

## 3.9 `POST /leads`

**Wajib idempotent** — client kirim header `Idempotency-Key`. Body:

```json
{
  "name": "Ahmad",
  "whatsapp": "081234567890",
  "email": null,
  "source": "product_detail",
  "car_id": 1,
  "variant_id": 10,
  "promo_id": 3,
  "simulation_id": 5,
  "message": "Saya tertarik Suzuki XL7."
}
```

Validasi: `name` required, `whatsapp` required + format valid, `email` valid jika ada, `source` valid (canonical), `car_id`/`promo_id` harus exist (promo harus aktif).

Response `201`:

```json
{
  "data": {
    "id": 101,
    "name": "Ahmad",
    "source": "product_detail",
    "status": "NEW",
    "created_at": "2026-08-08T10:00:00Z",
    "whatsapp_url": "https://wa.me/081234567890?text=..."
  }
}
```

Duplicate dengan `Idempotency-Key` sama → `200` dengan data lead yang sama (bukan duplicate).

## 3.10 `POST /chat`

```json
{ "message": "Berapa harga XL7?" }
```

```json
{ "data": { "answer": "Harga XL7 mulai dari ...", "fallback_to_whatsapp": false } }
```

Jika tidak terjawab: `fallback_to_whatsapp: true`.

---

# 4. Auth API

## 4.1 `POST /auth/login`

```json
{ "email": "admin@suzuki.co.id", "password": "secret" }
```

```json
{
  "data": {
    "access_token": "jwt...",
    "expires_in": 900,
    "refresh_token": "jwt...",
    "user": { "id": 1, "name": "Admin", "role": "ADMIN" }
  }
}
```

Error: `401` invalid credential.

## 4.2 `POST /auth/refresh`

```json
{ "refresh_token": "jwt..." }
```

```json
{ "data": { "access_token": "jwt...", "expires_in": 900, "refresh_token": "jwt..." } }
```

## 4.3 `POST /auth/logout`

Body `{ "refresh_token": "..." }`. → `204`.

---

# 5. Sales API (Bearer, role SALES/ADMIN)

## 5.1 `GET /sales/dashboard/summary`

```json
{
  "data": {
    "new": 12,
    "contacted": 8,
    "follow_up": 5,
    "qualified": 3,
    "converted": 2,
    "total": 30
  }
}
```

## 5.2 `GET /sales/leads`

Query: `page`, `limit`, `status`, `source`.

```json
{
  "data": [
    { "id": 101, "name": "Ahmad", "whatsapp": "0812...", "vehicle": "Suzuki XL7", "promo": "Promo Agustus", "source": "product_detail", "status": "NEW", "created_at": "..." }
  ],
  "meta": { "page": 1, "limit": 20, "total": 30, "total_pages": 2 }
}
```

## 5.3 `GET /sales/leads/{id}`

```json
{
  "data": {
    "id": 101,
    "name": "Ahmad",
    "whatsapp": "081234567890",
    "email": null,
    "source": "product_detail",
    "vehicle": { "id": 1, "name": "Suzuki XL7", "slug": "suzuki-xl7" },
    "variant": { "id": 10, "name": "XL7 Zeta AT" },
    "promo": { "id": 3, "title": "Promo Agustus" },
    "simulation": { "id": 5, "installment": 6930000, "tenor": 36 },
    "message": "...",
    "status": "NEW",
    "created_at": "...",
    "notes": [{ "id": 1, "note": "...", "author": "Sales A", "created_at": "..." }],
    "timeline": [{ "event": "created", "description": "...", "created_at": "..." }]
  }
}
```

## 5.4 `PATCH /sales/leads/{id}/status`

```json
{ "status": "CONTACTED" }
```

Allowed transitions (SY-006):

```text
NEW → CONTACTED
CONTACTED → FOLLOW_UP | CLOSED
FOLLOW_UP → QUALIFIED | CLOSED
QUALIFIED → CONVERTED | CLOSED
```

Invalid → `422`. Response `200`:

```json
{ "data": { "id": 101, "status": "CONTACTED", "updated_at": "..." } }
```

## 5.5 `POST /sales/leads/{id}/notes`

```json
{ "note": "Customer minta simulasi cicilan" }
```

→ `201` `{ "data": { "id": 1, "note": "...", "author": "Sales A", "created_at": "..." } }`

## 5.6 `GET /sales/leads/{id}/timeline`

```json
{ "data": [ { "event": "created", "description": "...", "created_at": "..." } ] }
```

## 5.7 `GET /sales/prospects`

List lead status `QUALIFIED`. Query `page`,`limit`.

## 5.8 `GET /sales/customers`

List lead status `CONVERTED`. Query `page`,`limit`.

## 5.9 `GET /sales/notifications`

```json
{
  "data": [
    { "id": 1, "type": "new_lead", "title": "Lead baru dari Ahmad", "message": "Suzuki XL7 · product_detail", "data": { "lead_id": 101 }, "read_at": null, "created_at": "..." }
  ],
  "meta": { "page": 1, "limit": 20, "total": 3, "total_pages": 1 }
}
```

## 5.10 `PATCH /sales/notifications/{id}/read`

→ `200` `{ "data": { "id": 1, "read_at": "..." } }`

---

# 6. Admin API (Bearer, role ADMIN)

## 6.1 `GET /admin/dashboard/summary`

```json
{
  "data": {
    "total_cars": 12,
    "active_promos": 5,
    "new_leads": 12,
    "active_vouchers": 4,
    "stock_summary": { "available": 8, "limited": 3, "out_of_stock": 1 }
  }
}
```

## 6.2 `POST /admin/cars`

Body:

```json
{
  "name": "Suzuki XL7",
  "category": "SUV",
  "short_description": "...",
  "description": "...",
  "images": [{ "url": "https://cdn.example.com/xl7.webp", "position": 0 }],
  "status": "DRAFT"
}
```

`slug` di-generate server dari name. → `201` `{ "data": { "id": 1, "slug": "suzuki-xl7", "status": "DRAFT" } }`

## 6.3 `PATCH /admin/cars/{id}`

Body partial (name, category, description, images, status). → `200`.

## 6.4 `DELETE /admin/cars/{id}`

Soft delete / archive (status → `ARCHIVED`). → `204`.

## 6.5 `POST /admin/variants`

```json
{ "car_id": 1, "name": "XL7 Zeta AT", "price": 265000000, "transmission": "Automatic", "color": "Pearl White", "specs": { "engine": "1.5L" } }
```

→ `201`. `stock` default `AVAILABLE` dibuat otomatis.

## 6.6 `PATCH /admin/variants/{id}`

Body partial. → `200`.

## 6.7 `PATCH /admin/stock/{id}`

```json
{ "status": "LIMITED", "quantity": 3 }
```

→ `200`.

## 6.8 `POST /admin/promos`

Body:

```json
{
  "title": "Promo Agustus",
  "description": "...",
  "banner_url": "...",
  "benefit": "...",
  "terms": "...",
  "start_date": "2026-08-01T00:00:00Z",
  "end_date": "2026-08-31T23:59:59Z",
  "status": "DRAFT",
  "cta_label": "Ajukan Penawaran",
  "applicable_car_ids": [1]
}
```

→ `201`.

## 6.9 `PATCH /admin/promos/{id}`

Body partial termasuk publish/unpublish via `status` (`PUBLISHED`/`UNPUBLISHED`). → `200`.

## 6.10 `POST /admin/vouchers`

```json
{ "code": "SUZUKI2026", "promo_id": 3, "start_date": "...", "end_date": "...", "status": "ACTIVE", "usage_limit": 100 }
```

Code harus unique → `409` jika duplikat. → `201`.

## 6.11 `PATCH /admin/vouchers/{id}`

Enable/disable, validity. → `200`.

## 6.12 `GET /admin/banners` · `POST /admin/banners` · `PATCH /admin/banners/{id}`

Banner list (admin, semua status) + CRUD. Body create:

```json
{ "title": "Promo XL7", "image_url": "...", "cta_label": "Lihat", "cta_url": "/promo/promo-agustus", "start_date": "...", "end_date": "...", "is_active": true, "position": 1 }
```

## 6.13 `GET /admin/news` · `POST /admin/news` · `PATCH /admin/news/{id}`

News CRUD (admin, semua status). Body:

```json
{ "title": "...", "content": "...", "thumbnail_url": "...", "status": "DRAFT", "seo_title": "...", "seo_description": "..." }
```

Publish → `status: "PUBLISHED"` + `published_at` di-set server.

## 6.14 `GET /admin/leads`

Query: `page`, `limit`, `status`, `source`, `car_id`, `promo_id`, `date_from`, `date_to`. Kolom: name, whatsapp, email, vehicle, variant, promo, source, assigned_sales, status, created_at.

## 6.15 `GET /admin/leads/{id}`

Sama seperti sales detail (`/sales/leads/{id}`), plus `assigned_sales`.

## 6.16 `GET /admin/faqs` · `POST /admin/faqs` · `PATCH /admin/faqs/{id}`

FAQ CRUD. Body:

```json
{ "question": "...", "answer": "...", "category": "Harga", "sort_order": 1, "status": "DRAFT" }
```

---

# 7. P2 (Backlog) — contract cadangan

| Endpoint | Keterangan |
| -------- | ---------- |
| `POST /admin/users` · `PATCH /admin/users/{id}` | Manage Sales account (AD-018) |
| `PATCH /admin/leads/{id}/assign` | Assign lead ke sales (AD-019) |
| `GET/POST /admin/landing-pages` · `GET /landing/{slug}` | Landing page (CU-021) |

> Kontrak resmi untuk endpoint di atas dibuat saat masuk sprint (Backlog P2).

---

# 8. Error Codes

| code                    | HTTP | Keterangan                      |
| ----------------------- | ---- | ------------------------------- |
| `VALIDATION_ERROR`      | 422  | field invalid                   |
| `INVALID_CREDENTIALS`   | 401  | login salah                     |
| `UNAUTHORIZED`          | 401  | token invalid/expired           |
| `FORBIDDEN`             | 403  | role tidak berhak               |
| `NOT_FOUND`             | 404  | resource tidak ada              |
| `CONFLICT`              | 409  | duplikat (voucher code dll)     |
| `INVALID_TRANSITION`    | 422  | lead status transition invalid |
| `RATE_LIMITED`          | 429  | kecepatan berlebih              |
| `INTERNAL`              | 500  | error internal (tanpa detail)   |
