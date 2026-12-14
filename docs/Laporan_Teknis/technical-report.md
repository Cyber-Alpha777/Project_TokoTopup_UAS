# Laporan Teknis Vouch Store

Dokumen ini merangkum arsitektur, skema database, API, pengujian, deployment, dan keterbatasan Vouch Store. Isinya disusun dari kode di repositori. Bagian bertanda **[ISI]** adalah data yang hanya bisa diambil dari lingkungan tim (hasil perintah, tangkapan layar, nama layanan) dan harus dilengkapi sebelum dikumpulkan.

## 1. Ringkasan

Vouch Store adalah toko top-up game. Pembeli memilih game dan nominal, membayar (disimulasikan), lalu admin menyelesaikan pesanan. Pesanan yang selesai menggerakkan misi yang memberi poin, dan poin dapat ditukar menjadi voucher diskon.

| Lapisan | Teknologi |
|---|---|
| Frontend | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS 4 |
| Backend | Go 1.26, router chi, pgx, sqlc, go-playground/validator, JWT (golang-jwt), bcrypt, httprate |
| Database | PostgreSQL, migrasi dengan goose |
| Hosting | Frontend di Vercel, API di Fly.io (Docker), PostgreSQL terkelola **[ISI: nama penyedia]** |

## 2. Arsitektur

```mermaid
flowchart LR
    B[Browser] -->|HTTPS| FE[Next.js di Vercel]
    FE -->|fetch + cookie session| API[Go API di Fly.io]
    subgraph API_internal [Go API]
        R[router + middleware] --> H[internal/api: handler tipis]
        H --> S[internal/syncs: alur lintas concept]
        H --> A[internal/auth]
        S --> C1[concepts/admincatalog]
        S --> C2[concepts/order]
        S --> C3[concepts/payment]
        S --> C4[concepts/voucher]
        S --> C5[concepts/quest]
        S --> C6[concepts/questreward]
        S --> C7[concepts/pointexchange]
    end
    API --> DB[(PostgreSQL)]
```

### 2.1 Prinsip yang diterapkan

- **Tiap concept = satu package** (`internal/concepts/<nama>`) berisi tipe, query sqlc sendiri, aksi, dan tes. Aksi di kode memakai nama dan syarat (`requires`) yang sama dengan spesifikasi concept (lihat komentar di tiap fungsi).
- **Concept tidak saling mengimpor.** Referensi ke data concept lain disimpan sebagai ID tanpa foreign key (contoh `orders.buyer_id`, `payments.order_id`).
- **Syncs** (`internal/syncs`) satu-satunya tempat concept digabung. Satu sync ditulis sebagai satu fungsi; operasi yang butuh atomisitas dijalankan dalam satu transaksi lewat `Service.tx` (commit bila sukses, rollback bila error).
- **Handler tipis** (`internal/api`): decode dan validasi input, cek role, panggil sync atau concept, petakan error domain ke kode HTTP (`writeDomainError`). Tidak ada logika bisnis atau query di handler.
- **Frontend hanya berbicara dengan API** lewat `lib/api.ts` (cookie sesi `credentials: "include"`). Validasi klien hanya untuk kenyamanan; aturan sebenarnya ada di server.

### 2.2 Daftar sync

| Sync | Pemicu | Akibat |
|---|---|---|
| RejectOrderWithInvalidProduct | `Order.create` | Produk nonaktif atau harga berbeda: order dibatalkan, error 409 |
| CancelledOrderFailsWaitingPayment | `Order.cancel` | Pembayaran `waiting` order itu digagalkan |
| ReleaseVoucherOnCancel | `Order.cancel` | Bila ada redemption: voucher dilepas, kuota kembali |
| FailedPaymentCancelsOrder | `Payment.fail` | Order `pending` dibatalkan |
| RejectPaymentForClosedOrder | `Payment.initiate` | Order bukan `pending`: pembayaran `failed`, 409 |
| RejectWrongPaymentAmount | `Payment.initiate` | Jumlah tidak sama dengan harga order: pembayaran `failed`, 409 |
| PaymentSuccessStartsDelivery | `Payment.confirm` | `Order.markSending` |
| DeactivatedProductCancelsPendingOrders | `AdminCatalog.deactivate` | Semua order `pending` produk itu dibatalkan |
| ApplyVoucherDiscount | `Voucher.redeem` | `Order.applyDiscount` (atomik, rollback bila gagal) |
| CompletedOrderAdvancesQuests | `Order.markCompleted` | `Quest.addProgress(1)` untuk misi yang masih terbuka |
| CompletedQuestGrantsReward | `Quest.addProgress` | Bila selesai: `QuestReward.claim` |
| ExchangeSpendsPoints | `PointExchange.exchange` | `QuestReward.spend` (saldo kurang: seluruh transaksi rollback) |
| ExchangeIssuesVoucher | `PointExchange.exchange` | `Voucher.create` (kuota 1, pemilik = user, berlaku 30 hari) |

Total 13 sync. Rekursi dicegah karena `cancelOrder` mengubah status sebelum memicu `Payment.fail`, sehingga sync `FailedPaymentCancelsOrder` melihat order sudah bukan `pending`.

### 2.3 Konkurensi dan integritas

- Penguncian baris: `Order.GetForUpdate` dipakai saat memulai pembayaran dan memasang voucher, supaya tidak berbarengan dengan cancel atau pembayaran.
- Update atomik bersyarat (`WHERE stock > 0`, `WHERE quota > 0`, `WHERE points >= n`, `WHERE completed = FALSE`) mencegah stok, kuota, atau saldo negatif dan reward ganda saat dua permintaan berbarengan. Constraint `CHECK` di tabel menjadi lapisan kedua.
- `UNIQUE (voucher_id, user_id)` menjamin satu user hanya memakai satu voucher sekali.

## 3. Database

12 tabel, dibuat oleh 12 migrasi (`Backend/migrations/00001` sampai `00012`). Tiap tabel dimiliki satu concept.

| Concept | Tabel | Keterangan |
|---|---|---|
| Autentikasi | `users` | Akun, hash password, role (`member` atau `admin`) |
| AdminCatalog | `games`, `products` | Katalog; `products.game_id` FK ke `games` |
| Order | `orders` | Pesanan; status `pending`, `sending`, `completed`, `cancelled` |
| Payment | `payments` | Pembayaran; status `waiting`, `success`, `failed` |
| Voucher | `vouchers`, `redemptions` | Voucher nominal atau persen; pemakaian per user |
| Quest | `quests`, `progresses` | Misi dan progres per user |
| QuestReward | `balances` | Saldo poin per user |
| PointExchange | `offers`, `exchanges` | Penawaran tukar poin dan riwayat penukaran |

### 3.1 ERD

Garis padat = foreign key di dalam satu concept. Garis putus-putus = referensi lintas concept lewat ID (tanpa foreign key).

```mermaid
erDiagram
    GAMES ||--o{ PRODUCTS : "memiliki"
    VOUCHERS ||--o{ REDEMPTIONS : "dipakai lewat"
    QUESTS ||--o{ PROGRESSES : "dikerjakan lewat"
    OFFERS ||--o{ EXCHANGES : "ditukar lewat"

    USERS ||..o{ ORDERS : "buyer_id"
    PRODUCTS ||..o{ ORDERS : "product_id"
    ORDERS ||..o{ PAYMENTS : "order_id"
    ORDERS ||..o{ REDEMPTIONS : "order_id"
    USERS ||..o{ REDEMPTIONS : "user_id"
    USERS ||..o{ VOUCHERS : "owner_id (opsional)"
    USERS ||..o{ PROGRESSES : "user_id"
    USERS ||..|| BALANCES : "user_id"
    USERS ||..o{ EXCHANGES : "user_id"

    USERS {
        bigint id PK
        varchar name
        varchar email UK
        text password_hash
        date birth_date
        varchar whatsapp
        varchar role "member|admin"
        timestamptz created_at
    }
    GAMES {
        bigint id PK
        varchar name UK
        boolean active
        varchar publisher
        varchar platform "Mobile|PC|Mobile / PC"
        varchar image_url
        varchar id_label
        varchar zone_label
        boolean popular
    }
    PRODUCTS {
        bigint id PK
        bigint game_id FK
        varchar label
        bigint price
        boolean active
        varchar category
        bigint old_price
    }
    ORDERS {
        bigint id PK
        bigint buyer_id "ref users"
        bigint product_id "ref products"
        varchar in_game_id
        varchar zone_id "nullable"
        bigint price
        varchar status
        timestamptz created_at
    }
    PAYMENTS {
        bigint id PK
        bigint order_id "ref orders"
        varchar method
        bigint amount
        varchar status
        timestamptz paid_at "nullable"
    }
    VOUCHERS {
        bigint id PK
        varchar code UK
        bigint discount
        int percent
        bigint max_discount
        bigint min_amount
        int quota
        timestamptz expires_at
        bigint owner_id "ref users, nullable"
        boolean active
    }
    REDEMPTIONS {
        bigint id PK
        bigint voucher_id FK
        bigint user_id "ref users"
        bigint order_id "ref orders"
    }
    QUESTS {
        bigint id PK
        varchar label
        int points
        int target
        timestamptz expires_at
        boolean active
    }
    PROGRESSES {
        bigint id PK
        bigint user_id "ref users"
        bigint quest_id FK
        int current
        boolean completed
    }
    BALANCES {
        bigint user_id PK "ref users"
        int points
    }
    OFFERS {
        bigint id PK
        varchar label
        bigint value
        int percent
        bigint max_discount
        bigint min_amount
        int cost
        int stock
        boolean active
    }
    EXCHANGES {
        bigint id PK
        bigint user_id "ref users"
        bigint offer_id FK
        int cost
        timestamptz exchanged_at
    }
```

Relasi one-to-many: `games` ke `products`, `quests` ke `progresses`, `vouchers` ke `redemptions`, `offers` ke `exchanges`. Relasi many-to-many (lewat tabel penghubung): user dan quest lewat `progresses`, user dan voucher lewat `redemptions`.

### 3.2 Aturan data penting

- `vouchers` dan `offers`: salah satu dari nominal (`discount` atau `value` > 0, `percent` = 0) atau persen (`percent` 1 sampai 100, `max_discount` > 0, nominal = 0), dijaga oleh constraint `vouchers_rule_check` dan `offers_rule_check`.
- Kolom `offers.value` adalah hasil rename dari `discount` (migrasi 00009) agar concept PointExchange tidak membawa arti "diskon"; arti diskon baru diberikan sync ExchangeIssuesVoucher.
- Nilai kosong direpresentasikan string kosong atau 0 (bukan NULL) pada kolom tampilan katalog, kecuali `orders.zone_id`, `payments.paid_at`, dan `vouchers.owner_id`.
- Seed (`go run ./cmd/seed`) membuat akun admin dan member demo plus katalog Mobile Legends dan Free Fire; aman dijalankan berulang.

## 4. API

Dokumentasi lengkap ada di [`docs/api/openapi.yaml`](api/openapi.yaml): 44 endpoint di bawah `/api/v1` (ditambah `/healthz`), resource-oriented, JSON, dengan format error seragam `{"error": {"code", "message", "fields"}}`.

### 4.1 Tabel izin (role x aksi)

| Aksi | Guest | Member | Admin |
|---|:--:|:--:|:--:|
| Lihat katalog, game, produk | ya | ya | ya |
| Daftar, masuk | ya | | |
| Lihat profil sendiri (`/auth/me`) | | ya | ya |
| Buat, lihat daftar, batalkan pesanan sendiri | | ya | |
| Lihat detail pesanan | | milik sendiri | semua |
| Mulai pembayaran, pasang voucher | | milik sendiri | |
| Lihat pembayaran sebuah order | | milik sendiri | semua |
| Konfirmasi pembayaran | | hanya bila `PAYMENT_SIMULATION=true` | selalu |
| Voucher saya, misi, progres, poin, penawaran, tukar poin | | ya | |
| Kelola game dan produk, pesanan, voucher, misi, penawaran | | | ya |

Pesanan atau pembayaran milik orang lain dijawab 404 (bukan 403) agar keberadaannya tidak bocor. Role selalu diperiksa di server lewat `RequireRole`; menyembunyikan menu di frontend bukan otorisasi. Role `admin` tidak bisa dibuat lewat API (register selalu `member`); admin dibuat lewat seed atau update database.

## 5. Keamanan

| Aspek | Implementasi |
|---|---|
| Password | bcrypt (cost bawaan); login memakai hash palsu bila email tidak ada agar waktu respons tidak membocorkan email terdaftar |
| Sesi | JWT HS256 di cookie `session`: `HttpOnly`, `SameSite=Lax`, `Secure` saat `COOKIE_SECURE=true`, berlaku 24 jam; `JWT_SECRET` minimal 32 karakter dan dicek saat start |
| CSRF | Cookie SameSite=Lax ditambah middleware `OriginCheck` untuk method yang mengubah data |
| CORS | Dibatasi ke `FRONTEND_ORIGIN`, `AllowCredentials` aktif |
| SQL injection | Semua query lewat sqlc (parameterized); tidak ada SQL hasil penggabungan string |
| Validasi | Server: `validator` plus aturan domain di concept; body maksimal 1 MB; field tak dikenal ditolak |
| XSS | Tidak ada `dangerouslySetInnerHTML` pada kode frontend yang ditinjau |
| Rate limit | 10 permintaan per menit per IP pada register dan login (429) |
| Timeout | `ReadHeaderTimeout` 5 dtk, `ReadTimeout` 15 dtk, `WriteTimeout` 30 dtk, `IdleTimeout` 60 dtk, dan `middleware.Timeout` 25 dtk |
| Kebocoran data | `userResponse` terpisah agar `password_hash` tidak pernah terkirim; error internal dicatat di log dan dijawab generik |
| Rahasia | Hanya lewat environment; hanya `.env.example` yang masuk repositori; container berjalan sebagai user non-root |

## 6. Pengujian

Tes Go membutuhkan database PostgreSQL yang sudah dimigrasi lewat variabel `TEST_DATABASE_URL`; tanpa itu tes yang butuh database di-skip. Tiap tes concept berjalan dalam satu transaksi yang di-rollback, sehingga database test tidak kotor.

```bash
cd Backend
export TEST_DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/vouchstore_test?sslmode=disable"
goose -dir ./migrations postgres "$TEST_DATABASE_URL" up
go test -race ./...
go test -coverprofile=coverage.out ./internal/concepts/... ./internal/syncs/...
go tool cover -func=coverage.out
```

### 6.1 Cakupan tes yang ada

| Paket | Jenis | Fokus (nama subtest mengikuti klausa `requires` / `effects`) |
|---|---|---|
| `concepts/admincatalog` | Unit | AddGame, AddProduct, UpdatePrice, UpdateProduct, Activate/Deactivate produk dan game, daftar baca admin, katalog, bulk lookup |
| `concepts/order` | Unit | Create, MarkSending, MarkCompleted, Cancel, ApplyDiscount, Get, ListByBuyer (paginasi, filter), ListAll, ListPendingByProduct |
| `concepts/payment` | Unit | Initiate, Confirm, Fail (termasuk tolak konfirmasi dua kali), Get, ListByOrder |
| `concepts/voucher` | Unit | DiscountFor, validasi Spec, Create, duplikat kode, Redeem, Release, List, UsableByOwner, voucher nonaktif |
| `concepts/quest` | Unit | Create, AddProgress (selesai, per user, kedaluwarsa, nonaktif), Deactivate, Delete, ListActive, ListOpenForUser |
| `concepts/questreward` | Unit | Claim, Spend (saldo kurang, tanpa saldo), GetBalance |
| `concepts/pointexchange` | Unit | Validasi OfferSpec, CreateOffer, Exchange (stok, nonaktif, tidak ditemukan), DeactivateOffer, daftar |
| `auth` | Unit | Register (normalisasi email, email kembar), Login (salah password, email tidak ada), token (roundtrip, secret salah, kedaluwarsa, sampah) |
| `syncs` | Integrasi sync | ApplyVoucherDiscount (termasuk rollback), ReleaseVoucherOnCancel, FailedPaymentCancelsOrder, CompletedOrderAdvancesQuests, ExchangePoints (rollback saat saldo kurang), harga dari server |
| `api` | Unit + integrasi HTTP | `RequireRole`, `OriginCheck`, pemetaan `writeDomainError`, validasi request; integrasi lewat `httptest` + router asli: alur order-bayar-selesai, batal lalu tidak bisa bayar, register/login/me, otorisasi guest/member/admin, kepemilikan order, katalog |

### 6.2 Hasil

| Metrik | Target (README tugas) | Hasil |
|---|---|---|
| Unit test per concept | minimal 5 | **[ISI: jumlah dari `go test -v ./internal/concepts/... \| grep -c "^--- PASS\|    --- PASS"`]** |
| Integration test per fitur utama | minimal 2 | **[ISI]** |
| End-to-end test per fitur utama (Playwright) | minimal 1 | **[ISI atau "belum ada"]** |
| Coverage concept + sync | 60% (M3), 80% (M6) | **[ISI: persen total dari `go tool cover -func`]** |
| Coverage API handler | 70% (M6) | **[ISI]** |
| Lighthouse (aksesibilitas / performa) | 90 / 80 | **[ISI + tangkapan layar di `docs/`]** |

> Catatan: berkas hasil coverage di akar `Backend/` (`coverage`, `coverage.out`, `admincatalog*`, `pointexchange*`) sebaiknya dihapus dari repositori dan ditambahkan ke `.gitignore`. Beberapa di antaranya merekam proses dengan 0% (jalan tanpa database), sehingga angkanya menyesatkan bila dibaca orang lain.

## 7. Deployment

| Komponen | Detail |
|---|---|
| Frontend | Vercel: https://project-toko-topup-uas.vercel.app. Variabel: `NEXT_PUBLIC_API_URL`, `API_URL` (dipakai `rewrites` di `next.config.ts` untuk `/api/v1/*`) |
| API | Fly.io, app `vouchstore-api`, region `sin`, 1 vCPU, 256 MB: https://vouchstore-api.fly.dev |
| Image | Dockerfile multi-stage (build Go 1.26, runtime Alpine 3.21), user non-root, membawa `api`, `seed`, `goose`, dan folder migrasi |
| Migrasi | `release_command = '/app/migrate.sh'` menjalankan `goose up` otomatis pada setiap deploy |
| Health check | `GET /healthz` tiap 30 dtk (grace 10 dtk) |
| Mesin | `auto_stop_machines = 'stop'`, `auto_start_machines = true`, `min_machines_running = 1` |
| Database | PostgreSQL terkelola **[ISI: penyedia dan region]** lewat `DATABASE_URL` (secret Fly) |
| Pengaturan produksi | `COOKIE_SECURE=true`, `FRONTEND_ORIGIN` = URL Vercel, `PAYMENT_SIMULATION=true`, `PORT=8080`; `JWT_SECRET`, `DATABASE_URL` sebagai secret |

Cara men-deploy ulang API: `fly deploy` dari folder `Backend`. Frontend ter-deploy otomatis dari cabang `main` bila repositori terhubung ke Vercel **[ISI: konfirmasi]**.

Menjalankan lokal: lihat README bagian Instalasi.

## 8. Keterbatasan yang diketahui

Urut dari yang paling berdampak.

1. **Pembayaran hanya simulasi.** Tidak ada payment gateway. Di produksi `PAYMENT_SIMULATION=true`, sehingga member bisa mengonfirmasi pembayarannya sendiri lewat `POST /payments/{id}/confirm`. Wajar untuk demo UAS, tetapi harus disebut jelas saat presentasi; untuk penggunaan nyata nilainya harus `false` dan konfirmasi datang dari callback gateway.
2. **Order game nonaktif belum ditolak.** `syncs.PlaceOrder` hanya menolak produk nonaktif atau harga berbeda; pengecekan `game.Active` belum berefek (kondisi akhir fungsi selalu mengembalikan error bernilai nil). Padahal antarmuka admin menyatakan order untuk game nonaktif ditolak. Katalog publik tidak menampilkannya, tetapi API bisa dipanggil langsung.
3. **Kedaluwarsa pembayaran hanya di klien.** Pembatalan otomatis setelah 60 menit dipicu halaman status (`OrderStatus`). Bila pembeli menutup halaman, order tetap `pending` sampai dibuka lagi atau dibatalkan. Perbaikan: job atau pengecekan di server.
4. **Sesi tidak bisa dicabut.** Logout hanya menghapus cookie; token JWT tetap sah sampai 24 jam. Tidak ada refresh token atau daftar token terblokir.
5. **Header keamanan HTTP belum dipasang** di server Go (misalnya `X-Content-Type-Options`, `Content-Security-Policy`), padahal dicantumkan di spesifikasi tugas. `OriginCheck` juga meloloskan request tanpa header `Origin`.
6. **Rate limit hanya pada register dan login.** Endpoint lain (misalnya pembuatan order) belum dibatasi. Penghitungan per IP juga bisa keliru di balik proxy bila IP asli tidak diteruskan.
7. **Dashboard admin menghitung di klien** dari maksimal 500 pesanan terbaru (`fetchAllOrders`), jadi angka lama tidak ikut. Perbaikan: endpoint agregasi di server.
8. **Admin tidak bisa dibuat lewat aplikasi**, hanya lewat seed atau SQL. Disengaja untuk keamanan, tetapi perlu dicatat di panduan operasional.
9. **Satu voucher per order dan hanya untuk member**; voucher umum (tanpa pemilik) bisa dibuat lewat API admin tetapi belum ada layar admin untuk itu (layar saat ini membuat penawaran tukar poin).
10. **Sisa kode lama di frontend**: `lib/store.ts` (data demo localStorage), `PointsPopup.tsx` (tidak pernah tampil), dan dokumen `REQUIREMENTS.txt` yang masih menyebut localStorage.
11. **Belum ada** `docker-compose.yml` untuk menjalankan API, database, dan frontend sekaligus, serta workflow CI (GitHub Actions) yang menjalankan lint, tes, dan pemeriksaan kerentanan **[ISI: bila sudah ada, hapus butir ini]**.

## 9. Referensi

- README utama: deskripsi, instalasi, variabel environment, akun demo.
- [`docs/api/openapi.yaml`](api/openapi.yaml): spesifikasi API.
- [`docs/style-guide.md`](style-guide.md): panduan visual.
- `Backend/migrations/`: skema database.
- `Backend/internal/syncs/`: implementasi sync.
