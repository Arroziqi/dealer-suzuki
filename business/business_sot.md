# Product Brief — Suzuki Car Sales Website

**Document Status:** Draft / Source of Truth
**Product Type:** Responsive Car Sales & Lead Generation Website
**Primary Platform:** Web — Mobile First
**Target Brand:** Suzuki
**Primary Goal:** Meningkatkan penjualan mobil Suzuki melalui website yang berfokus pada katalog produk, promo, simulasi pembelian, dan konversi pengunjung menjadi prospek yang dapat langsung ditindaklanjuti oleh sales.

---

## 1. Product Overview

Website ini merupakan platform penjualan mobil Suzuki yang memungkinkan calon pelanggan untuk melihat katalog mobil, membandingkan informasi kendaraan, melihat promo yang sedang berjalan, melakukan simulasi pembelian, kemudian mengajukan penawaran atau menghubungi sales melalui WhatsApp.

Website tidak difokuskan pada proses transaksi online penuh. Fokus utama produk adalah **lead generation dan conversion**, yaitu membuat pengunjung dari tahap melihat mobil hingga menghubungi sales menjadi sesingkat dan semudah mungkin.

### Target User Flow

> **Lihat Mobil → Lihat Promo → Simulasi → Isi Data → Data Masuk ke Sales → Follow Up via WhatsApp**

Website harus meminimalkan langkah yang tidak diperlukan agar pengunjung mobile dapat melakukan inquiry dalam waktu singkat.

---

# 2. Product Goals

### Primary Goals

1. Menampilkan seluruh model mobil Suzuki yang tersedia secara informatif.
2. Meningkatkan jumlah calon pelanggan yang menghubungi sales.
3. Menampilkan promo secara prominent agar meningkatkan conversion rate.
4. Mengumpulkan data calon pelanggan sebagai leads.
5. Memungkinkan calon pelanggan melakukan simulasi pembelian sebelum menghubungi sales.
6. Mempermudah sales menerima dan menindaklanjuti leads melalui WhatsApp.
7. Memungkinkan admin mengelola konten website tanpa bantuan developer.

### Secondary Goals

- Meningkatkan kredibilitas dealer/sales melalui website profesional.
- Meningkatkan organic traffic melalui halaman produk dan berita/promo.
- Memudahkan update harga, stok, promo, dan informasi kendaraan.
- Menyediakan data dasar mengenai performa leads dan promo.

---

# 3. Target Audience

### Primary Audience

Calon pembeli mobil Suzuki yang:

- Sedang mencari mobil baru.
- Membandingkan beberapa model Suzuki.
- Mencari promo atau harga terbaik.
- Ingin mengetahui estimasi cicilan atau pembelian.
- Ingin mendapatkan penawaran dari sales.
- Lebih banyak mengakses website melalui smartphone.

### User Intent

Pengunjung website umumnya datang dengan salah satu tujuan:

1. Mencari mobil Suzuki tertentu.
2. Mencari promo mobil.
3. Membandingkan beberapa mobil.
4. Mengetahui estimasi harga/cicilan.
5. Bertanya kepada sales.
6. Mengajukan penawaran.

---

# 4. Core User Journey

## Journey A — Product to WhatsApp

1. User membuka website.
2. User melihat model mobil atau promo.
3. User membuka detail mobil.
4. User melihat foto, spesifikasi, harga, dan promo.
5. User menekan **"Ajukan Penawaran"**.
6. User mengisi data singkat atau langsung diarahkan ke WhatsApp.
7. Data lead diterima oleh sales.
8. Sales melakukan follow-up melalui WhatsApp.

---

## Journey B — Promo to Lead

1. User melihat promo pada homepage.
2. User membuka detail promo.
3. User melihat benefit, periode promo, dan countdown.
4. User mendapatkan/menggunakan kode voucher jika tersedia.
5. User mengisi form lead.
6. Data masuk ke dashboard admin/sales.
7. User mendapatkan opsi untuk melanjutkan komunikasi melalui WhatsApp.

---

## Journey C — Simulation to Lead

1. User memilih mobil.
2. User membuka fitur **Simulasi**.
3. User memasukkan parameter pembelian, seperti:
   - Harga kendaraan.
   - Uang muka/DP.
   - Tenor.
   - Parameter lain yang diperlukan.

4. Website menghitung estimasi pembayaran.
5. User melihat hasil simulasi.
6. User memilih **"Konsultasikan dengan Sales"** / **"Ajukan Penawaran"**.
7. User mengisi data kontak.
8. Data diteruskan ke sales.
9. User dapat melanjutkan komunikasi melalui WhatsApp.

> Hasil simulasi bersifat **estimasi** dan bukan merupakan harga atau penawaran kredit final.

---

# 5. Website Structure

## 5.1 Homepage

Homepage menjadi halaman utama untuk conversion.

### Required Sections

- Hero/banner utama.
- Highlight promo terbaru.
- Katalog model mobil.
- CTA "Ajukan Penawaran".
- CTA "Simulasi".
- Promo/penawaran khusus.
- Keunggulan layanan/dealer.
- Berita atau artikel terbaru.
- CTA WhatsApp.
- Form lead.
- Live chat/chatbot ringan.

### Primary CTA

CTA utama harus selalu mudah ditemukan pada perangkat mobile.

Contoh:

**"Ajukan Penawaran"**
**"Simulasi Sekarang"**
**"Chat dengan Sales"**

---

# 6. Car Catalog

Website harus menyediakan katalog seluruh model Suzuki yang dijual.

### Car Listing

Setiap kartu kendaraan minimal menampilkan:

- Foto mobil.
- Nama/model.
- Harga mulai.
- Short description.
- Badge promo jika tersedia.
- Status ketersediaan jika diperlukan.
- CTA "Lihat Detail".

### Car Detail

Halaman detail kendaraan minimal berisi:

- Gallery foto.
- Nama kendaraan.
- Harga.
- Varian.
- Spesifikasi teknis.
- Informasi fitur utama.
- Promo yang sedang berlaku.
- Estimasi simulasi.
- CTA "Ajukan Penawaran".
- CTA "Simulasi".
- CTA WhatsApp.

### Conversion Principle

Informasi produk harus membantu user mengambil keputusan tanpa membuat user harus berpindah halaman terlalu banyak.

---

# 7. Promo & Special Offers

Promo merupakan salah satu area conversion utama website.

### Promo Content

Setiap promo dapat memiliki:

- Judul promo.
- Banner/gambar.
- Deskripsi.
- Benefit promo.
- Periode promo.
- Syarat & ketentuan.
- Mobil/varian yang berlaku.
- Kode voucher.
- CTA.
- Countdown timer.

### Countdown

Promo dapat memiliki countdown berdasarkan tanggal dan waktu berakhir.

Contoh:

> Promo berakhir dalam
> **02 Hari : 14 Jam : 32 Menit**

Countdown hanya bersifat sebagai informasi dan urgency indicator.

---

# 8. Voucher System

Admin dapat membuat dan mengatur kode voucher dari dashboard.

### Voucher Data

Minimal terdiri dari:

- Voucher code.
- Nama promo.
- Jenis benefit.
- Nilai benefit.
- Periode berlaku.
- Status aktif/nonaktif.
- Kuota penggunaan jika diperlukan.
- Produk/varian yang berlaku.

Website dapat menampilkan kode voucher secara dinamis pada halaman promo.

Contoh:

> **Kode Voucher: SUZUKI2026**

User dapat menggunakan informasi voucher tersebut saat menghubungi sales.

> Pada MVP, voucher tidak harus menjadi sistem pembayaran otomatis. Voucher berfungsi sebagai **promotion/lead attribution mechanism** yang dapat diverifikasi oleh sales.

---

# 9. Lead Generation

Lead generation merupakan fungsi utama website.

### Lead Form

Form harus dibuat sesingkat mungkin.

Minimal:

- Nama.
- Nomor WhatsApp (required).
- Email (optional).
- Mobil yang diminati.
- Promo yang diminati jika ada.
- Catatan/pertanyaan (opsional).

### Setelah Submit

Setelah user mengirim form:

1. Data disimpan ke database.
2. Lead tercatat di dashboard admin.
3. User mendapatkan confirmation.
4. User mendapatkan opsi untuk langsung menghubungi sales melalui WhatsApp.

### Lead Source

Sistem sebaiknya menyimpan sumber lead, misalnya:

- Homepage.
- Product detail.
- Promo.
- Simulation.
- WhatsApp CTA.
- Campaign/banner.

Tujuannya agar tim dapat mengetahui halaman atau promo mana yang menghasilkan leads.

---

# 10. WhatsApp Integration

WhatsApp menjadi channel komunikasi utama antara calon pelanggan dan sales.

CTA WhatsApp harus tersedia pada titik-titik conversion utama:

- Homepage.
- Product detail.
- Promo detail.
- Simulation result.
- Lead confirmation.
- Floating WhatsApp button.

### Recommended Flow

User mengisi data → Lead tersimpan → User klik WhatsApp → WhatsApp terbuka dengan pesan yang sudah dipersiapkan.

Contoh pesan:

> Halo, saya tertarik dengan Suzuki [Model]. Saya mendapatkan informasi dari website dan ingin mendapatkan penawaran lebih lanjut.

Pesan dapat dibuat dinamis berdasarkan mobil/promo yang dipilih.

---

# 11. Simulation Module

Website menyediakan simulasi pembelian untuk membantu user mendapatkan gambaran biaya.

### Basic Simulation

Input:

- Model/varian mobil.
- Harga kendaraan.
- DP.
- Tenor.
- Parameter tambahan jika dibutuhkan.

Output:

- Estimasi harga kendaraan.
- Estimasi DP.
- Estimasi cicilan.
- Estimasi tenor.
- CTA "Konsultasikan dengan Sales".

### Important Note

Perhitungan hanya merupakan simulasi/estimasi.

Harga final, program promo, bunga, persetujuan kredit, dan ketentuan pembiayaan tetap mengikuti hasil konfirmasi dari sales/leasing.

---

# 12. News & Promotional Content

Admin harus dapat membuat dan mengubah konten tanpa developer.

Content type minimal:

### News

- Judul.
- Thumbnail.
- Isi artikel.
- Publish date.
- Status publish/draft.

### Banner

- Image.
- Title.
- Description.
- CTA.
- Destination URL/page.
- Start date.
- End date.
- Status active/inactive.

### Promo

- Judul.
- Banner.
- Description.
- Period.
- Countdown.
- Voucher.
- Applicable products.
- CTA.

---

# 13. Live Chat / Chatbot

Website menyediakan fitur komunikasi ringan untuk menjawab pertanyaan umum secara real-time.

### MVP Recommendation

Gunakan chatbot sederhana dengan predefined questions/answers.

Contoh:

- Harga mobil.
- Promo terbaru.
- Simulasi kredit.
- Ketersediaan unit.
- Lokasi dealer.
- Cara menghubungi sales.

Jika pertanyaan tidak dapat dijawab chatbot:

> **"Hubungi Sales melalui WhatsApp"**

Chatbot tidak perlu menjadi AI customer service kompleks pada tahap MVP.

---

# 14. Admin Dashboard

Admin dashboard digunakan untuk mengelola seluruh konten utama website.

### Dashboard

Admin dapat melihat ringkasan:

- Total leads.
- Leads terbaru.
- Promo aktif.
- Jumlah model.
- Status stok.

### Car Management

Admin dapat:

- Add car.
- Edit car.
- Delete/archive car.
- Add variant.
- Update price.
- Update specification.
- Upload photos.
- Update stock status.
- Mark promo.

### Promo Management

Admin dapat:

- Create promo.
- Edit promo.
- Set promo period.
- Set countdown.
- Generate/manage voucher.
- Assign promo ke kendaraan.
- Publish/unpublish promo.

### Lead Management

Admin dapat:

- Melihat leads.
- Melihat detail lead.
- Melihat mobil yang diminati.
- Melihat promo/source lead.
- Melihat waktu submission.
- Mengubah status lead.

Contoh status:

**NEW → CONTACTED → FOLLOW_UP → QUALIFIED → CONVERTED → CLOSED**

### Content Management

Admin dapat mengelola:

- Banner.
- News.
- Promotional content.
- FAQ.
- Informasi website.

---

# 15. Responsive & Mobile First

Website harus dirancang dengan pendekatan **mobile first** karena mayoritas traffic diperkirakan berasal dari smartphone.

### Mobile Requirements

- Fast loading.
- CTA mudah dijangkau dengan satu tangan.
- WhatsApp button selalu mudah ditemukan.
- Form pendek.
- Image optimized.
- Tidak menggunakan animasi berat yang mengganggu performance.
- Navigation sederhana.
- Tidak memerlukan zoom.
- Button memiliki touch target yang nyaman.

Desktop tetap harus memiliki layout yang optimal, tetapi mobile menjadi prioritas utama.

---

# 16. Performance Requirements

Website harus mengutamakan kecepatan.

### Target

- Optimized image delivery.
- Lazy loading untuk gambar.
- Minifikasi asset.
- Caching.
- CDN jika diperlukan.
- Optimized database query.
- Tidak menggunakan plugin/library yang tidak diperlukan.

Target awal:

> **LCP < 2.5s pada koneksi dan perangkat yang wajar**

Performance harus tetap diperhatikan terutama pada halaman homepage, katalog, dan detail kendaraan.

---

# 17. SEO Basic

Website harus memiliki SEO foundation agar halaman kendaraan dan promo dapat ditemukan melalui search engine.

Minimal:

- SEO-friendly URL.
- Meta title.
- Meta description.
- Open Graph image.
- Sitemap.
- Robots.txt.
- Structured data jika relevan.
- Optimized heading structure.
- Image alt text.

Contoh URL:

`/mobil/suzuki-ertiga`

`/mobil/suzuki-xl7`

`/promo/suzuki-promo-agustus-2026`

---

# 18. Chosen Technology Stack

Keputusan technology final mengikuti **Technical SOT** (`non_functional_req.md`).

### Frontend

- **Astro** sebagai framework utama.
- **TypeScript** sebagai bahasa.
- **TanStack Query** untuk server state.
- **Axios** sebagai standard HTTP client.
- Static-first: halaman publik di-pre-render, JavaScript hanya dikirim saat dibutuhkan.

### Backend

- **Go** sebagai backend service (REST API).
- **PostgreSQL** sebagai database utama.
- **pgx + sqlc** untuk database access.
- **Chi** sebagai HTTP router.
- Feature-based modular architecture, dengan layered architecture di dalam setiap feature.

### Architecture

```text
Astro Frontend
      │
      ▼
  Go API
      │
      ├── PostgreSQL
      └── Object Storage (Cloudflare R2)
```

Detail technology stack, struktur code, dan engineering standard sepenuhnya diatur pada **Technical SOT**. Dokumen ini hanya mendefinisikan requirement bisnis dan product.

---

# 19. MVP Scope

### Included

- Responsive homepage.
- Car catalog.
- Car detail.
- Product gallery.
- Product specification.
- Promo section.
- Promo detail.
- Countdown.
- Voucher management.
- Lead form.
- Email lead collection.
- WhatsApp integration.
- Basic simulation.
- News/banner management.
- FAQ management.
- Basic chatbot/live chat.
- Admin dashboard.
- Car management.
- Stock status management.
- Promo management.
- Lead management.
- Sales dashboard / sales lead management.
- Basic SEO.
- Mobile optimization.

### Not Included in MVP

Untuk menjaga scope tetap terkontrol, fitur berikut dapat masuk fase berikutnya:

- Full online payment.
- Online vehicle booking.
- Full CRM.
- Automatic financing approval.
- Complex AI chatbot.
- Real-time inventory synchronization dengan sistem eksternal.
- Customer account/member system.
- Multi-dealer architecture.
- Advanced analytics/BI.
- Automated WhatsApp campaign.

---

# 20. Definition of Success

Website dianggap berhasil apabila:

1. User dapat menemukan mobil yang dicari dengan cepat.
2. User dapat melihat informasi utama kendaraan tanpa kesulitan.
3. User dapat menemukan promo aktif dengan mudah.
4. User dapat melakukan simulasi pembelian.
5. User dapat mengirim inquiry dalam beberapa langkah.
6. Lead tersimpan dengan informasi yang lengkap.
7. Sales dapat menerima dan menindaklanjuti lead melalui WhatsApp.
8. Admin dapat mengubah mobil, stok, promo, voucher, banner, dan berita tanpa bantuan developer.
9. Website nyaman digunakan pada smartphone.
10. Website memiliki performance yang baik.

---

# 21. Proposed Conversion Funnel

```text
TRAFFIC
   ↓
Homepage / Landing Page
   ↓
Car Catalog / Promo
   ↓
Car Detail
   ↓
Simulation / Promotion
   ↓
Lead Form
   ↓
Lead Stored
   ↓
WhatsApp
   ↓
Sales Follow-up
   ↓
Purchase
```

Fokus utama produk adalah mengoptimalkan setiap tahap dari **traffic → lead → WhatsApp → sales conversion**.

---

# 22. Estimated Development Timeline

Estimasi awal untuk MVP:

| Phase                            |         Estimasi |
| -------------------------------- | ---------------: |
| Requirement & Technical Planning |         2–3 hari |
| UI/UX Design                     |         5–7 hari |
| Frontend / Website Development   |        7–10 hari |
| Admin Dashboard                  |         5–7 hari |
| Integration & Simulation         |         3–5 hari |
| Testing & Bug Fixing             |         3–5 hari |
| Deployment & Final QA            |         1–2 hari |
| **Total**                        | **± 4–6 minggu** |

Timeline dapat berubah tergantung kesiapan asset, data kendaraan, pricing, promo, copywriting, dan requirement integrasi pihak ketiga.

---

# 23. Required Business Inputs

Sebelum development dimulai, tim perlu menyediakan:

- Daftar seluruh model Suzuki.
- Data varian.
- Harga kendaraan.
- Spesifikasi kendaraan.
- Foto kendaraan.
- Data stok.
- Data promo.
- Ketentuan promo.
- Voucher/promotion rules.
- Nomor WhatsApp sales.
- Formula simulasi.
- Informasi dealer.
- Logo dan brand guideline.
- Copywriting website.
- FAQ produk.
- Informasi legal/disclaimer.

---

# 24. Reference & Benchmark

Untuk tahap berikutnya, tim dapat melakukan benchmark terhadap website resmi Suzuki dan website dealer mobil yang memiliki fokus pada **product discovery, promo, lead generation, simulation, dan WhatsApp conversion**.

Benchmark bukan untuk menyalin desain, tetapi untuk menentukan:

- Struktur informasi.
- UX katalog.
- Product detail.
- Placement CTA.
- Promo presentation.
- Simulation flow.
- Lead form.
- Mobile experience.

Contoh situs benchmark akan ditentukan pada fase **UX Research / Competitor Benchmarking**.

---

# 25. Product Principle

Semua keputusan product dan design harus mengikuti prinsip berikut:

> **"Don't make users search for what they need. Make it easy for them to choose a car, understand the offer, and contact a sales person."**

Prioritas utama:

**Simple → Fast → Mobile First → Promotion Driven → Lead Focused**

Website bukan sekadar katalog mobil, tetapi merupakan **digital sales funnel** yang mengubah pengunjung menjadi leads yang siap ditindaklanjuti oleh sales.
