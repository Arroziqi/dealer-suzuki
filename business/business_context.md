# Business Context & Terminology Guide

## Suzuki Car Sales Website

**Document Type:** Business Context / Domain Glossary
**Status:** Source of Truth
**Audience:** Product Manager, Business Analyst, Developer, QA/Tester, UI/UX Designer, Sales, Admin
**Related Document:** Product Brief & Product Requirements Document (PRD)

---

# 1. Purpose of This Document

Dokumen ini dibuat untuk menyamakan pemahaman seluruh tim mengenai bisnis, proses penjualan, istilah, dan konsep yang digunakan dalam platform penjualan mobil Suzuki.

Dokumen ini menjadi referensi sebelum membaca atau mengimplementasikan PRD.

Tujuan utamanya adalah memastikan bahwa:

* Product memahami proses bisnis yang akan diterjemahkan menjadi fitur.
* Developer memahami arti setiap data dan status yang harus diproses.
* QA/Tester memahami kondisi bisnis yang harus diuji.
* Designer memahami konteks pengguna dan tujuan setiap halaman.
* Sales memahami bagaimana data yang dihasilkan website digunakan dalam proses follow-up.
* Stakeholder menggunakan istilah yang konsisten ketika berdiskusi mengenai produk.

---

# 2. Business Context

Website ini merupakan **digital sales channel** untuk membantu penjualan mobil Suzuki.

Website bukan marketplace dan bukan sistem pembayaran kendaraan secara penuh.

Fungsi utama website adalah:

> **Mendatangkan calon pembeli → membantu calon pembeli menemukan mobil → memberikan informasi dan promo → membantu melakukan simulasi → mengumpulkan data calon pembeli → meneruskan calon pembeli kepada sales → sales melakukan follow-up hingga terjadi penjualan.**

Dengan demikian, keberhasilan website tidak hanya diukur dari jumlah pengunjung, tetapi terutama dari jumlah dan kualitas **lead** yang dihasilkan.

---

# 3. Simplified Business Flow

Secara sederhana, proses bisnis dapat digambarkan sebagai berikut:

```text
Visitor
   ↓
Interested Visitor
   ↓
Lead
   ↓
Prospect
   ↓
Sales Follow-up
   ↓
Qualified Prospect
   ↓
Negotiation
   ↓
Customer
   ↓
Purchase
```

Tidak semua visitor akan menjadi lead.

Tidak semua lead akan menjadi prospect.

Tidak semua prospect akan menjadi customer.

Hal tersebut merupakan konsep penting dalam sistem.

---

# 4. Business Actors

## 4.1 Visitor

**Visitor** adalah siapa pun yang mengakses website.

Visitor belum memberikan data pribadi dan belum tentu memiliki minat membeli.

Contoh:

> Seseorang membuka website untuk melihat harga Suzuki XL7.

Pada tahap ini sistem hanya mengetahui aktivitas website, bukan identitas orang tersebut.

---

## 4.2 Customer / Calon Pembeli

Dalam konteks bisnis, istilah "calon pembeli" digunakan secara umum untuk orang yang memiliki kemungkinan membeli kendaraan.

Namun dalam sistem, sebaiknya calon pembeli dibedakan berdasarkan tahap prosesnya:

**Visitor → Lead → Prospect → Customer**

Hal ini penting karena status tersebut menunjukkan tingkat hubungan user dengan proses penjualan.

---

# 5. Lead

## Definition

**Lead adalah calon pembeli yang telah memberikan informasi kontak kepada bisnis sehingga sales dapat melakukan follow-up.**

Contoh data yang dapat membuat seseorang menjadi Lead:

```text
Nama       : Ahmad
WhatsApp   : 0812xxxx
Mobil      : Suzuki XL7
Promo      : Promo Agustus
Source     : Product Detail
```

Jika seseorang hanya melihat halaman Suzuki XL7 tanpa mengisi data, orang tersebut **belum menjadi Lead**.

Jika orang tersebut mengisi form:

> Nama + WhatsApp + Mobil yang diminati

maka sistem dapat mencatatnya sebagai Lead.

---

## Lead Creation

Lead dapat dibuat melalui beberapa channel.

Canonical Lead Source ada di **§6 Lead Source**:

```text
Homepage · Product Detail · Promo · Simulation · Landing Page · Campaign · Chat · Other
```

> Referensi tunggal: daftar lengkap + arti tiap source lihat §6. Jangan menambahkan source lain tanpa mengupdate §6.

---

## Lead Information

Minimal informasi Lead:

* Name.
* WhatsApp number.
* Email jika tersedia.
* Interested car.
* Interested variant jika tersedia.
* Interested promo jika tersedia.
* Source.
* Created date/time.
* Additional message.

---

# 6. Lead Source

**Lead Source** adalah tempat atau aktivitas yang menyebabkan Lead masuk ke sistem.

Canonical list (lihat juga "Lead Creation"):

| Source         | Meaning                                                     |
| -------------- | ----------------------------------------------------------- |
| Homepage       | Lead berasal dari form homepage                             |
| Product Detail | Lead berasal dari halaman detail mobil                      |
| Promo          | Lead berasal dari halaman promo                             |
| Simulation     | Lead berasal setelah menggunakan simulasi                   |
| Landing Page   | Lead berasal dari halaman campaign/landing page             |
| Campaign       | Lead berasal dari campaign tertentu                         |
| Chat           | Lead berasal dari chat/chatbot                              |
| Other          | Sumber lain                                                 |

Contoh:

> Ahmad mengisi form setelah melihat Suzuki XL7.

Maka:

```text
Lead Source = Product Detail
Interested Car = Suzuki XL7
```

Lead source penting untuk mengetahui channel mana yang menghasilkan calon pembeli.

---

# 7. Prospect

**Prospect adalah Lead yang telah memiliki indikasi minat pembelian dan sedang ditindaklanjuti oleh sales.**

Perbedaan sederhananya:

> **Lead = data calon pembeli yang berhasil dikumpulkan.**

> **Prospect = Lead yang sedang memiliki potensi pembelian dan masuk proses follow-up.**

Contoh:

### Lead

Ahmad mengisi form:

> "Saya tertarik Suzuki XL7."

Sales belum menghubungi Ahmad.

Status:

**Lead / NEW**

### Prospect

Sales sudah menghubungi Ahmad dan Ahmad mengatakan:

> "Saya memang sedang mencari XL7 dan rencana membeli bulan ini."

Ahmad dapat dikategorikan sebagai:

**Prospect**

---

# 8. Qualified Prospect

**Qualified Prospect** adalah Prospect yang telah memenuhi kriteria tertentu sehingga dianggap memiliki kemungkinan pembelian yang cukup tinggi.

Contoh informasi:

* Mobil yang diminati sudah jelas.
* Budget sudah sesuai.
* Timeline pembelian jelas.
* User aktif berkomunikasi dengan sales.
* User meminta quotation/penawaran.
* User meminta simulasi pembiayaan.
* User ingin melakukan test drive.

Contoh:

> Ahmad ingin membeli Suzuki XL7 bulan ini dengan DP Rp50 juta dan meminta sales memberikan simulasi cicilan.

Ahmad dapat dianggap sebagai **Qualified Prospect**.

---

# 9. Customer

**Customer adalah Prospect yang telah melakukan pembelian kendaraan.**

Secara sederhana:

```text
Lead
 ↓
Prospect
 ↓
Qualified Prospect
 ↓
Customer
```

Customer bukan sekadar orang yang pernah mengisi form.

Customer adalah orang yang sudah berhasil melakukan transaksi/pembelian berdasarkan proses bisnis yang disepakati.

---

# 10. Sales

**Sales adalah pihak yang bertanggung jawab melakukan follow-up terhadap Lead/Prospect hingga proses penjualan.**

Website membantu sales dengan:

* Menghasilkan Lead.
* Menyediakan informasi Lead.
* Menyediakan source Lead.
* Menyediakan mobil yang diminati.
* Menyediakan promo yang diminati.
* Menyediakan hasil simulasi jika tersedia.
* Mengarahkan komunikasi ke WhatsApp.

Website **bukan pengganti Sales**.

Website berfungsi sebagai alat untuk membantu Sales memperoleh dan mengelola calon pembeli.

---

# 11. Admin

**Admin adalah user internal yang bertanggung jawab mengelola konten dan data operasional website.**

Admin dapat mengelola:

* Mobil.
* Varian.
* Harga.
* Foto.
* Spesifikasi.
* Stok/status ketersediaan.
* Promo.
* Voucher.
* Banner.
* Berita.
* Lead.
* FAQ.
* Konten website.

Admin tidak selalu sama dengan Sales.

Contoh:

```text
Admin
→ Mengatur promo website

Sales
→ Menghubungi Lead
```

---

# 12. Car / Vehicle

**Car/Vehicle adalah model kendaraan Suzuki yang ditampilkan pada website.**

Contoh:

* Suzuki XL7
* Suzuki Ertiga
* Suzuki Jimny

Satu Car dapat memiliki beberapa **Variant**.

---

# 13. Variant

**Variant adalah konfigurasi atau tipe tertentu dari sebuah model kendaraan.**

Contoh konseptual:

```text
Suzuki XL7
 ├── Variant A
 ├── Variant B
 └── Variant C
```

Variant dapat memiliki perbedaan:

* Harga.
* Transmisi.
* Fitur.
* Warna.
* Spesifikasi tertentu.

Jika sistem membutuhkan detail variant, informasi tersebut harus disimpan secara terpisah dari model kendaraan.

---

# 14. Product

Dalam konteks website, **Product** digunakan sebagai istilah umum untuk kendaraan yang dijual.

Product dapat merujuk pada:

```text
Car / Model
    +
Variant
```

Contoh:

> Suzuki XL7 Variant tertentu

dapat dianggap sebagai product yang ditawarkan kepada calon pembeli.

---

# 15. Price

**Price adalah harga kendaraan yang ditampilkan pada website.**

Harga dapat berubah berdasarkan:

* Model.
* Variant.
* Periode.
* Promo.
* Kebijakan bisnis.

Harga pada website harus memiliki informasi waktu/validity jika bisnis membutuhkan histori perubahan harga.

---

# 16. Stock

**Stock adalah informasi mengenai ketersediaan unit kendaraan.**

Dalam MVP, stock tidak harus selalu berarti jumlah unit fisik secara real-time.

Stock dapat direpresentasikan sebagai status:

```text
AVAILABLE
LIMITED
OUT_OF_STOCK
```

Jika bisnis membutuhkan jumlah unit, sistem dapat menyimpan:

```text
Stock Quantity
```

Namun harus dibedakan antara:

> **Stock di website**

dan

> **Actual physical stock**

karena data website belum tentu merupakan inventory real-time kecuali terintegrasi dengan sistem inventory.

---

# 17. Promo

**Promo adalah program penawaran khusus yang memberikan benefit tertentu kepada calon pembeli dalam periode tertentu.**

Contoh:

> Promo Agustus
> Bonus tertentu untuk pembelian Suzuki XL7.

Promo biasanya memiliki:

* Name.
* Description.
* Period.
* Applicable car/variant.
* Benefit.
* Terms & conditions.
* CTA.
* Banner.
* Optional voucher.

Promo memiliki periode berlaku.

```text
Start Date
      ↓
   ACTIVE
      ↓
End Date
      ↓
  EXPIRED
```

---

# 18. Promo Status

Promo dapat memiliki status:

### Draft

Promo belum dipublikasikan.

### Scheduled

Promo sudah dibuat tetapi belum masuk periode aktif.

### Active

Promo sedang berlaku.

### Expired

Promo sudah melewati periode berlaku.

### Inactive

Promo sengaja dinonaktifkan oleh Admin.

---

# 19. Voucher

**Voucher adalah kode yang berkaitan dengan promo tertentu dan dapat digunakan sebagai identifikasi/benefit dalam proses penjualan.**

Contoh:

```text
Voucher Code:
SUZUKIAGUSTUS
```

Voucher dapat memiliki:

* Code.
* Promo.
* Start date.
* End date.
* Status.
* Usage limit jika dibutuhkan.

Pada MVP, voucher **tidak harus menjadi sistem pembayaran atau potongan harga otomatis**.

Voucher dapat digunakan untuk:

> Mengidentifikasi promo yang digunakan oleh calon pembeli ketika menghubungi sales.

---

# 20. Voucher vs Promo

Keduanya tidak sama.

### Promo

Menjelaskan **program penawaran**.

Contoh:

> "Bonus cashback untuk pembelian Suzuki XL7."

### Voucher

Menjelaskan **kode yang digunakan untuk mengidentifikasi atau mendapatkan promo**.

Contoh:

> `XL7AGUSTUS`

Relationship:

```text
Promo
  │
  └── Voucher Code
```

Satu promo dapat memiliki satu atau beberapa voucher, tergantung kebutuhan bisnis.

---

# 21. Simulation

**Simulation adalah fitur untuk memberikan estimasi biaya pembelian kendaraan berdasarkan parameter yang dimasukkan user.**

Contoh parameter:

* Vehicle.
* Price.
* Down Payment / DP.
* Tenor.
* Interest/financing parameter jika digunakan.

Output dapat berupa:

* Estimasi DP.
* Estimasi cicilan.
* Estimasi total pembayaran.
* Informasi tenor.

Simulation **bukan quotation resmi**.

Hasilnya harus dianggap sebagai:

> **Estimate / Simulasi**

bukan:

> **Final Price / Final Financing Approval**

---

# 22. DP — Down Payment

**DP (Down Payment)** adalah uang muka yang dibayarkan dalam skema pembelian kendaraan.

Contoh:

```text
Harga kendaraan : Rp300.000.000
DP              : Rp50.000.000
```

Maka estimasi pembiayaan akan dihitung berdasarkan parameter yang digunakan sistem.

Formula final harus mengikuti formula bisnis/leasing yang disepakati.

---

# 23. Tenor

**Tenor adalah jangka waktu pembiayaan kendaraan.**

Contoh:

* 12 bulan.
* 24 bulan.
* 36 bulan.
* 48 bulan.
* 60 bulan.

Tenor biasanya digunakan sebagai input dalam simulation.

---

# 24. Quotation / Penawaran

**Quotation adalah penawaran harga yang diberikan kepada calon pembeli oleh sales.**

Quotation berbeda dengan harga yang ditampilkan di website.

Website dapat memberikan:

> "Harga mulai dari RpXXX"

Sedangkan sales dapat memberikan:

> "Penawaran untuk Anda berdasarkan variant, promo, DP, dan skema pembiayaan."

Karena itu:

**Website Price ≠ Final Sales Quotation**

---

# 25. CTA — Call to Action

**CTA adalah tombol atau elemen yang mengarahkan user melakukan tindakan tertentu.**

Contoh CTA:

* Ajukan Penawaran.
* Simulasi Sekarang.
* Hubungi Sales.
* Chat WhatsApp.
* Lihat Detail.
* Dapatkan Promo.

CTA utama website adalah:

> **Ajukan Penawaran / Hubungi Sales**

---

# 26. Lead Form

**Lead Form adalah form yang digunakan untuk mengumpulkan informasi calon pembeli.**

Tujuannya bukan membuat user membuat akun.

Tujuannya adalah:

> Mengumpulkan informasi yang cukup agar Sales dapat melakukan follow-up.

Karena itu form harus sesingkat mungkin.

---

# 27. Conversion

**Conversion adalah ketika user melakukan tindakan yang dianggap bernilai bagi bisnis.**

Dalam website ini, conversion utama adalah:

> User berhasil mengirimkan Lead.

Contoh conversion:

```text
Visitor
   ↓
Submit Lead Form
   ↓
Lead Created
```

Conversion sekunder:

* Klik WhatsApp.
* Menggunakan simulation.
* Menggunakan voucher.
* Mengajukan penawaran.

---

# 28. Conversion Rate

**Conversion Rate adalah persentase visitor yang melakukan conversion.**

Contoh:

```text
1.000 visitors
        ↓
50 lead
```

Conversion Rate:

**5%**

Metric ini dapat digunakan untuk mengevaluasi efektivitas website.

---

# 29. Campaign

**Campaign adalah aktivitas marketing yang digunakan untuk mendatangkan traffic atau leads.**

Contoh:

> Campaign Promo Agustus 2026.

Campaign dapat berasal dari:

* Instagram.
* TikTok.
* Facebook.
* Google Ads.
* WhatsApp.
* Landing page.
* Offline campaign.

Campaign berbeda dengan Promo.

### Promo

Apa yang ditawarkan kepada customer.

### Campaign

Bagaimana bisnis mempromosikan penawaran tersebut.

---

# 30. Landing Page

**Landing Page adalah halaman yang dibuat khusus untuk campaign atau tujuan conversion tertentu.**

Contoh:

```text
Instagram Ads
      ↓
Landing Page Promo XL7
      ↓
Lead Form
      ↓
WhatsApp
```

Landing page biasanya memiliki fokus conversion yang lebih spesifik dibanding homepage.

---

# 31. Banner

**Banner adalah visual/content block yang digunakan untuk menarik perhatian user terhadap informasi tertentu.**

Contoh:

* Promo.
* Campaign.
* Launching model baru.
* Event.
* Announcement.

Banner dapat memiliki:

* Image.
* Title.
* Description.
* CTA.
* Destination.

---

# 32. News / Article

**News/Article adalah konten informasi yang dipublikasikan melalui website.**

Contoh:

* Tips memilih mobil.
* Informasi produk.
* Berita dealer.
* Event.
* Informasi otomotif.

News berbeda dengan Promo.

### Promo

Berorientasi pada penawaran dan conversion.

### News

Berorientasi pada informasi dan content/SEO.

---

# 33. WhatsApp Lead Handoff

**WhatsApp Lead Handoff adalah proses ketika user yang sudah mengisi data diarahkan untuk melanjutkan komunikasi dengan Sales melalui WhatsApp.**

Flow:

```text
User
 ↓
Lead Form
 ↓
Lead Created
 ↓
Confirmation
 ↓
Open WhatsApp
 ↓
Sales
```

Website bertugas memastikan informasi yang relevan tetap terbawa ke komunikasi.

Contoh:

```text
Saya tertarik dengan Suzuki XL7.
Saya mendapatkan promo Agustus.
Saya ingin mendapatkan simulasi.
```

---

# 34. Chatbot

**Chatbot adalah fitur komunikasi otomatis yang menjawab pertanyaan umum user.**

Pada MVP chatbot bersifat ringan.

Contoh:

```text
User:
Berapa harga XL7?

Bot:
Harga XL7 mulai dari ...
Apakah Anda ingin mendapatkan penawaran?

[Ajukan Penawaran]
[Chat Sales]
```

Jika chatbot tidak dapat membantu:

```text
Hubungi Sales
```

Chatbot bukan pengganti Sales.

---

# 35. Stock Status vs Sales Status

Kedua istilah ini tidak boleh dianggap sama.

### Stock Status

Menunjukkan kondisi ketersediaan kendaraan.

Contoh:

```text
AVAILABLE
LIMITED
OUT_OF_STOCK
```

### Sales/Lead Status

Menunjukkan tahap calon pembeli.

Contoh:

```text
NEW
CONTACTED
FOLLOW_UP
QUALIFIED
CONVERTED
CLOSED
```

Contoh:

> XL7 = AVAILABLE
> Ahmad = CONTACTED

Keduanya merupakan informasi yang berbeda.

---

# 36. Lead Status

Status Lead menggambarkan posisi Lead dalam proses follow-up.

Rekomendasi MVP:

```text
NEW → CONTACTED → FOLLOW_UP → QUALIFIED → CONVERTED / CLOSED
```

### NEW

Lead baru masuk dan belum ditindaklanjuti.

### CONTACTED

Sales sudah menghubungi Lead.

### FOLLOW_UP

Lead sedang dalam proses komunikasi/follow-up.

### QUALIFIED

Lead memenuhi kriteria prospect berkualitas.

### CONVERTED

Lead berhasil menjadi customer/pembelian.

### CLOSED

Lead ditutup dan tidak dilanjutkan.

---

# 37. Important Business Distinctions

Tim wajib memahami perbedaan berikut.

| Term A     | Term B      | Perbedaan                                                                    |
| ---------- | ----------- | ---------------------------------------------------------------------------- |
| Visitor    | Lead        | Visitor belum memberikan data; Lead sudah memberikan data                    |
| Lead       | Prospect    | Prospect sudah menunjukkan minat pembelian dan masuk proses follow-up        |
| Prospect   | Customer    | Customer sudah melakukan pembelian                                           |
| Promo      | Voucher     | Promo adalah program; voucher adalah kode                                    |
| Price      | Quotation   | Price adalah informasi harga; quotation adalah penawaran sales               |
| Stock      | Lead Status | Stock berkaitan dengan kendaraan; Lead Status berkaitan dengan calon pembeli |
| News       | Promo       | News bersifat informasi; Promo berorientasi penawaran                        |
| Campaign   | Promo       | Campaign adalah aktivitas marketing; Promo adalah penawaran                  |
| Simulation | Quotation   | Simulation adalah estimasi; Quotation adalah penawaran resmi                 |
| Admin      | Sales       | Admin mengelola sistem/konten; Sales menangani calon pembeli                 |

---

# 38. Example: One Complete Business Scenario

Untuk menyamakan pemahaman tim, berikut contoh end-to-end.

### Step 1 — Visitor

Budi melihat Instagram dan menemukan campaign:

> "Promo Suzuki XL7 Agustus."

Budi membuka landing page.

Budi masih merupakan:

**Visitor**

---

### Step 2 — Product Interest

Budi membuka:

> Suzuki XL7

dan melihat:

* Foto.
* Spesifikasi.
* Harga.
* Promo.

Budi masih merupakan Visitor karena belum memberikan data.

---

### Step 3 — Simulation

Budi melakukan simulation:

```text
Car       : Suzuki XL7
DP        : Rp50.000.000
Tenor     : 36 bulan
```

Website memberikan estimasi cicilan.

Budi masih dapat dianggap sebagai Visitor karena simulation sendiri belum membuat Lead.

---

### Step 4 — Lead Creation

Budi menekan:

> **Ajukan Penawaran**

dan mengisi:

```text
Nama       : Budi
WhatsApp   : 08xxxxxxxxxx
Mobil      : Suzuki XL7
Promo      : Promo Agustus
```

Sistem membuat:

**Lead**

---

### Step 5 — Sales Follow-up

Sales menerima:

```text
Lead:
Budi

Interested Car:
Suzuki XL7

Promo:
Promo Agustus

Source:
Simulation
```

Sales menghubungi Budi melalui WhatsApp.

Budi mengatakan:

> "Saya memang sedang mencari XL7 dan rencana beli bulan ini."

Budi sekarang dapat dikategorikan sebagai:

**Prospect**

---

### Step 6 — Qualified Prospect

Sales mengetahui:

* Mobil sudah dipilih.
* Budget sesuai.
* Rencana pembelian bulan ini.
* Meminta quotation.

Budi menjadi:

**Qualified Prospect**

---

### Step 7 — Customer

Budi menyelesaikan pembelian kendaraan.

Status:

**Customer / Converted**

---

# 39. What The Website Knows vs What Sales Knows

Hal penting lainnya adalah membedakan informasi yang tersedia di website dan informasi yang diketahui Sales.

### Website Knows

* Mobil yang dilihat.
* Promo yang dibuka.
* Simulation yang dilakukan jika disimpan/terhubung dengan Lead.
* Nama.
* WhatsApp.
* Email.
* Source.
* Lead timestamp.

### Sales May Know Later

* Budget sebenarnya.
* Kebutuhan kendaraan.
* Timeline pembelian.
* Preferensi warna.
* Kondisi kendaraan lama.
* Negotiation.
* Financing preference.
* Final purchase decision.

Website tidak harus menyimpan seluruh informasi Sales pada MVP.

---

# 40. Data Ownership

Secara sederhana:

### Product Data

Dikelola Admin:

* Car.
* Variant.
* Price.
* Specification.
* Image.

### Marketing Data

Dikelola Admin/Marketing:

* Promo.
* Voucher.
* Banner.
* Campaign content.
* News.

### Lead Data

Dihasilkan oleh website dan digunakan oleh Sales:

* Name.
* Contact.
* Interested car.
* Promo.
* Source.
* Lead status.

---

# 41. Business Rules Principles

Beberapa prinsip yang harus menjadi dasar implementasi:

### Rule 1 — Lead membutuhkan contact information

User yang hanya browsing tidak otomatis menjadi Lead.

### Rule 2 — Simulation bukan quotation

Hasil simulation selalu dianggap estimasi kecuali ada proses bisnis lain yang secara eksplisit menyatakan sebaliknya.

### Rule 3 — Promo memiliki validity period

Promo tidak boleh dianggap aktif di luar periode yang ditentukan.

### Rule 4 — Voucher mengikuti promo

Voucher harus memiliki hubungan yang jelas dengan promo yang bersangkutan.

### Rule 5 — Stock bukan jaminan booking

Status "Available" pada website tidak otomatis berarti unit sudah di-reserve untuk user.

### Rule 6 — Sales tetap menjadi pihak yang memberikan penawaran final

Website membantu proses discovery dan lead generation.

### Rule 7 — Mobile conversion is priority

Semua fitur utama harus tetap dapat digunakan dengan nyaman pada mobile.

---

# 42. Terminology Rule for Product & Engineering

Dalam PRD, ticket, API, database, UI, dan test case, gunakan istilah berikut secara konsisten:

| Business Concept                          | Recommended Term   |
| ----------------------------------------- | ------------------ |
| Calon pengunjung                          | Visitor            |
| Data calon pembeli                        | Lead               |
| Calon pembeli yang sedang ditindaklanjuti | Prospect           |
| Calon pembeli yang memenuhi kriteria      | Qualified Prospect |
| Pembeli                                   | Customer           |
| Mobil/model                               | Car / Vehicle      |
| Tipe mobil                                | Variant            |
| Penawaran                                 | Promo              |
| Kode promo                                | Voucher            |
| Harga                                     | Price              |
| Penawaran dari sales                      | Quotation          |
| Simulasi                                  | Simulation         |
| Uang muka                                 | Down Payment / DP  |
| Jangka waktu                              | Tenor              |
| Sumber Lead                               | Lead Source        |
| Tahap Lead                                | Lead Status        |
| Tombol tindakan                           | CTA                |
| Sales                                     | Sales              |
| Pengelola website                         | Admin              |

---

# 43. Final Mental Model

Seluruh tim cukup mengingat model berikut:

```text
                MARKETING
                    │
          Campaign / Promo / Ads
                    │
                    ▼
                 VISITOR
                    │
        Browse / Product / Promo
                    │
                    ▼
               INTEREST
                    │
         Simulation / Inquiry
                    │
                    ▼
                  LEAD
                    │
             Sales Follow-up
                    │
                    ▼
                PROSPECT
                    │
          Qualification / Offer
                    │
                    ▼
           QUALIFIED PROSPECT
                    │
               Negotiation
                    │
                    ▼
                CUSTOMER
                    │
                 PURCHASE
```

### Inti dari bisnis ini:

> **Website bukan tempat utama untuk menyelesaikan seluruh transaksi kendaraan. Website adalah digital sales funnel yang bertugas mengubah traffic menjadi Lead berkualitas, kemudian membantu Sales mengubah Lead tersebut menjadi Prospect dan akhirnya Customer.**

Semua fitur yang masuk ke PRD harus dapat dijelaskan kontribusinya terhadap funnel tersebut:

**Traffic → Interest → Lead → Prospect → Customer**

Jika sebuah fitur tidak memberikan kontribusi yang jelas terhadap user experience, lead generation, sales process, content management, atau business operation, fitur tersebut perlu dipertimbangkan kembali sebelum masuk scope MVP.
