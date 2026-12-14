# Vouch Store

Toko top-up game online. Pembeli memilih game dan nominal, membayar, lalu admin menyelesaikan pesanan. Selain itu, pembeli bisa memakai voucher diskon, menyelesaikan misi (quest) untuk mendapat poin, dan menukar poin dengan voucher.

> Proyek UAS (Project_TokoTopup_UAS), Informatika, Universitas Katolik Widya Mandala Surabaya.

## Daftar Isi

1. [Deskripsi Aplikasi](#deskripsi-aplikasi)
2. [Live URL](#live-url)
3. [Anggota Tim dan Peran](#anggota-tim-dan-peran)
4. [Struktur Repositori](#struktur-repositori)
5. [Arsitektur Singkat](#arsitektur-singkat)
6. [Instalasi dan Menjalankan](#instalasi-dan-menjalankan)
7. [Variabel Environment](#variabel-environment)
8. [Akun Demo](#akun-demo)
9. [Ringkasan API](#ringkasan-api)
10. [Pengujian](#pengujian)
11. [Dokumentasi](#dokumentasi)

---

## Deskripsi Aplikasi

**Masalah:** top-up game sering dilakukan lewat penjual tidak resmi, dengan harga tidak jelas dan status pesanan yang tidak bisa dilacak.

**Solusi:** Vouch Store menyediakan katalog game dengan harga transparan, pelacakan status pesanan, dan program loyalitas (voucher, misi, poin).

**Fitur utama**

| Peran | Fitur |
|---|---|
| Pengunjung | Melihat katalog game, produk, dan promo |
| Member | Register dan login, membuat pesanan, membayar (simulasi), membatalkan pesanan, riwayat dan status pesanan, memakai voucher, mengerjakan misi, menukar poin dengan voucher, pengaturan akun |
| Admin | Dashboard penjualan, kelola game dan produk (tambah, ubah harga, aktif/nonaktif), kelola pesanan (konfirmasi pembayaran, selesaikan pesanan), kelola voucher, misi, dan penawaran tukar poin |

**Game yang tersedia di data awal (seed):** Mobile Legends: Bang Bang dan Free Fire.

**Teknologi**

| Bagian | Teknologi |
|---|---|
| Frontend | Next.js 16, React 19, TypeScript, Tailwind CSS 4 |
| Backend | Go, router chi, pgx, validator, JWT, rate limit (httprate), sqlc |
| Database | PostgreSQL, migrasi dengan goose |

---

## Live URL

| Layanan | URL |
|---|---|
| Frontend | _(diisi nanti)_ |
| API | _(diisi nanti)_ |

---

## Anggota Tim dan Peran

| Nama | NIM | Peran |
|---|---|---|
| Franciscus Xaverius Kenneth Lou | 5803025033 | Design dan Frontend |
| Arya Satya | 5803025011 | Backend |
| Marchello Laurensius Karundeng | 5803025055 | Backend |
| Chelvin Alezandro Nanlohy | 5803025040 | Unit test, integration test, dan end-to-end test |
| Evander Doksa Yudianto | 5803024016 | Test endpoint |

---

## Struktur Repositori

```
Project_TokoTopup_UAS/
├── Backend/                     # API Go
│   ├── cmd/
│   │   ├── api/main.go          # entry point server API
│   │   └── seed/main.go         # mengisi akun dan katalog awal
│   ├── internal/
│   │   ├── api/                 # handler HTTP, router, middleware, validasi
│   │   ├── auth/                # registrasi, login, token (JWT), role
│   │   ├── concepts/            # logika bisnis, satu folder per concept
│   │   │   ├── admincatalog/    # game dan produk
│   │   │   ├── order/           # pesanan
│   │   │   ├── payment/         # pembayaran
│   │   │   ├── voucher/         # voucher diskon
│   │   │   ├── quest/           # misi dan progres
│   │   │   ├── questreward/     # saldo poin
│   │   │   └── pointexchange/   # tukar poin dengan voucher
│   │   ├── syncs/               # sinkronisasi antar concept (alur lintas concept)
│   │   └── config/              # pembacaan environment
│   ├── migrations/              # migrasi database (goose), 00001 s.d. 00012
│   ├── sqlc.yaml
│   └── .env.example
├── my-app/                      # Frontend Next.js
│   ├── app/
│   │   ├── (site)/              # halaman publik dan member
│   │   └── admin/               # halaman admin
│   ├── components/              # komponen UI (termasuk components/admin)
│   ├── lib/                     # klien API, sesi, helper
│   └── public/                  # aset statis
└── docs/                        # dokumen desain dan laporan (lihat bagian Dokumentasi)
```

---

## Arsitektur Singkat

Backend memisahkan logika bisnis menjadi **concept** yang berdiri sendiri. Tiap concept punya aksi dengan syarat (`requires`) dan akibat (`effects`), tabel sendiri, serta unit test sendiri. Alur yang melibatkan beberapa concept ditangani oleh lapisan **syncs**, misalnya:

- `PlaceOrder`, `CancelOrder`: membuat atau membatalkan pesanan berdasarkan produk aktif.
- `InitiatePayment`, `ConfirmPayment`: memulai dan mengonfirmasi pembayaran pesanan.
- `ApplyVoucherDiscount`: menukarkan voucher lalu menerapkan diskon ke pesanan secara atomik.
- Pemberian poin: kemajuan quest memicu klaim poin di QuestReward, dan poin dapat ditukar menjadi voucher lewat PointExchange.

Handler HTTP (`internal/api`) hanya memanggil syncs atau concept, memvalidasi input, dan memeriksa role. Autentikasi memakai JWT lewat cookie, dengan pembatasan percobaan login/register per IP dan pemeriksaan origin.

---

## Instalasi dan Menjalankan

### Prasyarat

- Go (versi sesuai `Backend/go.mod`)
- Node.js 20.9 atau lebih baru, dan npm
- PostgreSQL
- [goose](https://github.com/pressly/goose): `go install github.com/pressly/goose/v3/cmd/goose@latest`

### 1. Database

Buat database kosong, misalnya `Vouchstore` (lewat pgAdmin atau `createdb -U postgres Vouchstore`).

### 2. Backend

```bash
cd Backend
cp .env.example .env        # Windows: copy .env.example .env
# isi nilai di .env (lihat bagian Variabel Environment)

# jalankan migrasi
goose -dir ./migrations postgres "postgres://USER:PASSWORD@localhost:5432/Vouchstore?sslmode=disable" up

# isi akun dan katalog awal (opsional, disarankan)
go run ./cmd/seed

# jalankan server API (default http://localhost:8080)
go run ./cmd/api
```

Cek server hidup: buka `http://localhost:8080/healthz`.

### 3. Frontend

Buka terminal lain:

```bash
cd my-app
npm install
```

Buat file `.env.local`:

```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Lalu jalankan:

```bash
npm run dev
```

Buka `http://localhost:3000`. Setelah mengubah file `.env.local`, jalankan ulang `npm run dev`.

Perintah lain: `npm run lint`, `npm run build`, `npm run start`.

> Backend dan frontend harus berjalan bersamaan. `FRONTEND_ORIGIN` di backend harus sama dengan alamat frontend, kalau tidak, permintaan akan ditolak oleh CORS.

---

## Variabel Environment

### Backend (`Backend/.env`)

| Variabel | Wajib | Default | Keterangan |
|---|:---:|---|---|
| `DATABASE_URL` | Ya | | Koneksi PostgreSQL, format `postgres://USER:PASSWORD@HOST:PORT/NAMA_DB?sslmode=disable` |
| `JWT_SECRET` | Ya | | Kunci penanda tangan token, **minimal 32 karakter** |
| `PORT` | Tidak | `8080` | Port server API |
| `FRONTEND_ORIGIN` | Tidak | `http://localhost:3000` | Alamat frontend untuk CORS dan pemeriksaan origin |
| `COOKIE_SECURE` | Tidak | `false` | Isi `true` bila API diakses lewat HTTPS (produksi) |
| `PAYMENT_SIMULATION` | Tidak | `false` | `true` berarti pembayaran disimulasikan (tanpa payment gateway) |
| `SEED_PASSWORD` | Hanya untuk seed | | Password akun demo, minimal 8 karakter |

Contoh `.env` untuk pengembangan lokal:

```
PORT=8080
DATABASE_URL=postgres://postgres:GANTI_PASSWORD@localhost:5432/Vouchstore?sslmode=disable
JWT_SECRET=GANTI_DENGAN_STRING_ACAK_MINIMAL_32_KARAKTER
FRONTEND_ORIGIN=http://localhost:3000
COOKIE_SECURE=false
PAYMENT_SIMULATION=true
SEED_PASSWORD=GANTI_PASSWORD_DEMO
```

Membuat `JWT_SECRET` acak:

```bash
openssl rand -base64 48
```

### Frontend (`my-app/.env.local`)

| Variabel | Default | Keterangan |
|---|---|---|
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | Alamat dasar API backend |

> File `.env` dan `.env.local` berisi rahasia dan **tidak boleh di-commit**. Hanya `.env.example` yang masuk repositori, dengan nilai contoh saja.

---

## Akun Demo

Perintah `go run ./cmd/seed` membuat dua akun. Password keduanya adalah nilai `SEED_PASSWORD` di `.env`.

| Peran | Email |
|---|---|
| Admin | `admin@vouchstore.local` |
| Member | `raka@gmail.com` |

Seed juga mengisi katalog awal (Mobile Legends dan Free Fire beserta produknya). Menjalankan seed berulang aman: akun yang sudah ada dilewati, dan katalog yang sudah terisi tidak diisi ulang.

---

## Ringkasan API

Semua endpoint berada di bawah `/api/v1`, kecuali `/healthz`. Daftar lengkap ada di [dokumentasi API](docs/api/openapi.yaml).

| Kelompok | Endpoint | Akses |
|---|---|---|
| Kesehatan | `GET /healthz` | Publik |
| Autentikasi | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/me` | Publik (`me`: login) |
| Katalog | `GET /catalog`, `GET /games`, `GET /games/{id}/products` | Publik |
| Pesanan | `POST /orders`, `GET /orders`, `GET /orders/{id}`, `POST /orders/{id}/cancel` | Member (detail: member atau admin) |
| Pembayaran | `POST /orders/{id}/payments`, `GET /orders/{id}/payments`, `POST /payments/{id}/confirm` | Member / member atau admin |
| Voucher dan poin | `POST /orders/{id}/voucher`, `GET /vouchers/mine`, `GET /quests`, `GET /quests/progress`, `GET /points`, `GET /offers`, `POST /offers/{id}/exchange`, `GET /exchanges` | Member |
| Admin | `/admin/orders`, `/admin/games`, `/admin/products`, `/admin/vouchers`, `/admin/quests`, `/admin/offers` | Admin |

Kode status yang dipakai: 200, 201, 204, 400, 401, 403, 404, 409, dan 429 (pembatasan percobaan login/register).

---

## Pengujian

Ada tiga lapis pengujian:

| Lapis | Alat | Lokasi | Butuh database? |
|---|---|---|---|
| Unit test (concept, syncs, auth, middleware) | `go test` | `Backend/internal/**/*_test.go` | Sebagian (concept dan syncs memakai PostgreSQL asli) |
| Integration test (HTTP, router + handler + syncs + PostgreSQL) | `go test` + `httptest` | `Backend/internal/api/integration_test.go` | Ya |
| End-to-end test (browser, alur pengguna penuh) | Playwright | `my-app/e2e/` | Ya |

Test yang butuh database akan **dilewati (skip) secara diam-diam** bila `TEST_DATABASE_URL` belum di-set, sehingga `go test` tetap "ok" tanpa menjalankannya. Selalu set variabel itu sebelum menghitung coverage.

### 1. Unit dan integration test (Go)

Siapkan database khusus test (jangan memakai database aplikasi):

```bash
# buat database kosong, mis. Vouchstore_test (lewat pgAdmin atau createdb)
cd Backend
goose -dir ./migrations postgres "postgres://USER:PASSWORD@localhost:5432/Vouchstore_test?sslmode=disable" up
```

Set variabel dan jalankan:

```powershell
# PowerShell (Windows)
$env:TEST_DATABASE_URL = "postgres://USER:PASSWORD@localhost:5432/Vouchstore_test?sslmode=disable"
go test ./... -cover -count=1
```

```bash
# bash (Linux/macOS)
export TEST_DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/Vouchstore_test?sslmode=disable"
go test ./... -race -cover -count=1
```

Perintah yang berguna:

```bash
go test ./internal/api/ -run Integration -v        # hanya integration test
go test ./internal/concepts/voucher/... -v         # satu concept
go test ./... -coverprofile=c.out && go tool cover -html=c.out   # laporan coverage berwarna
```

> Flag `-race` membutuhkan cgo dan compiler C (gcc). Di Windows tanpa gcc, jalankan tanpa `-race`.

**Integration test** memakai server `httptest` dengan PostgreSQL asli dan mencakup:

| Fitur | Yang diuji |
|---|---|
| Pesanan dan pembayaran | Alur penuh: buat produk, pesan, bayar, admin konfirmasi, admin selesaikan; pesanan dibatalkan tidak bisa dibayar; member tidak bisa mengonfirmasi pembayaran sendiri (403) |
| Autentikasi | Register, login, `me`, login dengan password salah (401) |
| Otorisasi | Tamu 401, member 403, admin 200 pada endpoint admin; member lain tidak bisa membuka pesanan orang (403/404) |
| Katalog | Katalog publik, admin mengubah harga, harga tidak valid ditolak (400) |

### 2. End-to-end test (Playwright)

Prasyarat: PostgreSQL, backend, dan frontend berjalan. Gunakan database khusus e2e (mis. `Vouchstore_e2e`) agar data test tidak bercampur dengan data aplikasi.

```bash
# 1. migrasi dan seed database e2e
cd Backend
goose -dir ./migrations postgres "postgres://USER:PASSWORD@localhost:5432/Vouchstore_e2e?sslmode=disable" up
# arahkan DATABASE_URL di Backend/.env ke Vouchstore_e2e, lalu:
SEED_PASSWORD=ISI_PASSWORD go run ./cmd/seed      # PowerShell: $env:SEED_PASSWORD="..."
# pastikan PAYMENT_SIMULATION=true dan FRONTEND_ORIGIN=http://localhost:3000 di .env
go run ./cmd/api

# 2. frontend (terminal lain)
cd my-app
npm install
npx playwright install chromium    # sekali saja
npm run dev

# 3. jalankan e2e (terminal lain, folder my-app)
SEED_PASSWORD=ISI_PASSWORD npx playwright test    # PowerShell: $env:SEED_PASSWORD="..."
npx playwright show-report                        # buka laporan HTML
```

Opsi lain: `--headed` (browser terlihat), `--ui` (mode interaktif), `--trace on` (rekam semua langkah). Registrasi dan login dibatasi 10 kali per menit per IP, sehingga akun dibuat sekali di `e2e/global-setup.ts` lalu sesinya dipakai ulang. Folder `my-app/e2e/.auth/`, `playwright-report/`, dan `test-results/` tidak boleh di-commit.

| Fitur | Test e2e |
|---|---|
| Pesanan dan pembayaran | Member top up, bayar, pesanan muncul di riwayat; membatalkan pesanan yang belum dibayar |
| Validasi input | ID pemain tidak valid ditolak dan tidak membuat pesanan |
| Otorisasi | Tamu yang menekan Beli diarahkan ke login; riwayat dan voucher hanya untuk member |
| Kelola katalog (admin) | Admin menambah game dan produk, tampil di katalog, lalu dinonaktifkan; voucher dengan form kosong ditolak |
| Misi, poin, voucher | Admin membuat misi dan voucher, member top up dan mendapat poin, menukar poin, lalu memakai voucher |

Hasil terakhir: **8 dari 8 test e2e lulus**.

### 3. Ringkasan coverage

Statement coverage terakhir (`go test ./... -cover`):

(Nanti diisi)

`cmd/api`, `cmd/seed`, dan `config` tidak diukur (kode startup). Komponen React tidak diukur coverage-nya karena sudah dicakup e2e test.

### 4. CI

_(diisi nanti: workflow GitHub Actions yang menjalankan lint, vet, test, dan Playwright)_

## Dokumentasi

Semua dokumen desain dan laporan berada di folder [`docs/`](docs/).

| Dokumen | Isi | Status |
|---|---|---|
| [Laporan Desain](docs/design-report.md) | Part A (masalah dan VSD) dan Part B (desain fungsional) versi final, plus tabel perubahan desain | Menyusul |
| [Usability Test D1](docs/usability-d1.md) | Laporan uji prototipe | Menyusul |
| [Usability Test D2](docs/usability-d2.md) | Laporan uji aplikasi yang berjalan | Menyusul |
| [VSD Revisit D3](docs/vsd-revisit-d3.md) | Tinjauan ulang nilai setelah pengujian | Menyusul |
| [Style Guide](docs/style-guide.md) | Warna, tipografi, spasi, dan komponen UI | Menyusul |
| [Laporan Teknis](docs/technical-report.md) | Arsitektur, skema database, ringkasan pengujian, deployment, keterbatasan | Menyusul |
| [Dokumentasi API](docs/api/openapi.yaml) | Spesifikasi OpenAPI semua endpoint | Menyusul |
| [Weekly Log](docs/weekly.md) | Catatan mingguan: Done, Decisions, Blockers, Next | Menyusul |
| [AI Use Log](docs/ai-log.md) | Catatan pemakaian AI | Menyusul |
| [AI Use Report](docs/ai-use-report.md) | Laporan pemakaian AI tim | Menyusul |

> Ubah kolom **Status** menjadi "Selesai" dan pastikan file-nya ada di `docs/` saat dokumen sudah dibuat.
