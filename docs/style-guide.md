# Style Guide Vouch Store

Panduan visual untuk frontend (`my-app`). Semua nilai di bawah diambil dari kode yang berjalan (Tailwind CSS 4, `transaksi.css`, `admin/admin.css`, `admin/ui.tsx`), jadi dokumen ini bisa dipakai sebagai acuan saat menambah halaman baru.

## 1. Prinsip

- **Jelas dan tenang.** Toko top-up berurusan dengan uang, jadi tampilan sederhana, harga selalu terbaca, dan status selalu eksplisit.
- **Hemat tanpa menyudutkan.** Voucher, poin, dan misi ditampilkan sebagai bonus, bukan tekanan. Tidak ada peringkat publik atau skor antar-pengguna.
- **Konsisten.** Satu warna aksen, satu gaya kartu, satu set tombol, dipakai di halaman pelanggan maupun admin.
- **Bisa diakses.** Kontras cukup, semua input berlabel, dapat dipakai dengan keyboard (target Lighthouse: aksesibilitas 90+, performa 80+).

## 2. Warna

Aksen utama adalah **indigo**. Netral memakai skala **gray** Tailwind.

| Peran | Mode terang | Mode gelap | Kelas Tailwind |
|---|---|---|---|
| Aksen utama (tombol, tautan, langkah) | `#4F46E5` | sama | `bg-indigo-600`, hover `bg-indigo-700`, teks `text-indigo-600` |
| Latar halaman | putih | `gray-900` | `dark:bg-gray-900` |
| Teks | `gray-900` (default) | `gray-100` | `dark:text-gray-100` |
| Teks sekunder | `gray-500` | `gray-400` | `text-gray-500` |
| Kartu | putih, border `#E5E7EB` | `#1F2937`, border `#374151` | `.vs-card` |
| Panel gelap (ringkasan pesanan) | `gray-900` teks putih | sama | `bg-gray-900 text-white` |
| Aksi destruktif | `red-600` | sama | `bg-red-600`, teks `text-red-600` |
| Gradien hero | indigo-600 ke purple-600 | sama | `bg-linear-to-br from-indigo-600 to-purple-600` |

### Warna status

Dipakai pada pill status pesanan dan pembayaran (`.ad-pill[data-tone]` untuk admin; kelas Tailwind setara untuk pelanggan).

| Nada | Dipakai untuk | Terang (latar / teks) | Gelap |
|---|---|---|---|
| green | Berhasil (`completed`), pembayaran sukses, aktif | `#DCFCE7` / `#15803D` | `rgba(34,197,94,.18)` / `#86EFAC` |
| yellow | Menunggu (`pending`), pembayaran waiting, stok habis | `#FEF3C7` / `#B45309` | `rgba(245,158,11,.18)` / `#FCD34D` |
| blue | Diproses (`sending`) | `#DBEAFE` / `#1D4ED8` | `rgba(59,130,246,.18)` / `#93C5FD` |
| red | Dibatalkan (`cancelled`), gagal, kedaluwarsa | `#FEE2E2` / `#B91C1C` | `rgba(239,68,68,.18)` / `#FCA5A5` |
| gray | Nonaktif, terpakai | `#E5E7EB` / `#4B5563` | `#374151` / `#D1D5DB` |

Aturan: warna tidak pernah menjadi satu-satunya penanda status; pill selalu memuat teks ("Berhasil", "Diproses", dst.).

## 3. Tipografi

- Keluarga huruf: `font-sans` (sans-serif sistem bawaan Tailwind).
- Bahasa antarmuka: Indonesia (`<html lang="id">`).

| Peran | Kelas |
|---|---|
| Judul halaman (H1) | `text-3xl font-extrabold` (admin: `text-2xl font-extrabold`) |
| Judul seksi (H2) | `text-2xl font-bold` atau `text-xl font-bold` |
| Judul kartu | `font-bold` |
| Isi | `text-sm` (14px) |
| Teks bantu / keterangan | `text-xs text-gray-500` |
| Label kecil / badge | `text-[10px]` sampai `text-[11px] font-semibold` |
| Angka harga besar | `text-2xl font-extrabold` |
| Kode dan nomor (voucher, VA) | `font-mono` |

Format harga: `IDR 15.000` (fungsi `idr()` di `lib/games.ts`). Format tanggal: `17 Mei 2026, 14:30` (`fmtDate`) atau `17 Mei 2026` (`fmtDay`).

## 4. Spasi, radius, bayangan

- Skala spasi Tailwind kelipatan 4px. Jarak antar bagian halaman `space-y-14` (beranda) atau `space-y-8` (halaman fitur); antar kartu `gap-4`.
- Lebar konten: `max-w-6xl`, padding `px-6 py-10`.
- Radius: kartu `1rem` (`.vs-card`), tombol dan input `rounded-lg` (0.5rem), pill `rounded-full`, hero `rounded-2xl`.
- Bayangan: kartu `0 1px 2px rgba(0,0,0,.04)`; hover kartu klik `hover:shadow-lg`; dropdown `shadow-lg`.

## 5. Tata letak dan responsif

- Pendekatan **mobile first**. Breakpoint yang dipakai: `sm` 640px, `md` 768px, `lg` 1024px, `xl` 1280px.
- Grid game: 2 kolom (mobile), 4 (`md`), 5 sampai 6 (`lg`).
- Halaman top-up: satu kolom di mobile; `lg:grid-cols-[1fr_320px]` dengan Ringkasan Pesanan `lg:sticky lg:top-24`.
- Navbar: sticky, `backdrop-blur`; menu tautan disembunyikan di bawah `md` dan diganti tombol hamburger.
- Panel admin: sidebar `md:w-56` menjadi baris yang bisa di-scroll horizontal di mobile; tabel dibungkus `overflow-x-auto`.

## 6. Komponen

### 6.1 Tombol

Didefinisikan di `components/admin/ui.tsx` (objek `btn`); pola yang sama dipakai di halaman pelanggan.

| Varian | Kelas inti | Dipakai untuk |
|---|---|---|
| Primary | `rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700` | Aksi utama (Beli Sekarang, Simpan) |
| Dark | `bg-gray-900 text-white` (gelap: `bg-white text-gray-900`) | Aksi sekunder penting (Ubah Harga Massal) |
| Ghost | `border border-gray-300 hover:border-indigo-500 hover:text-indigo-600` | Batal, Kembali |
| Danger | `bg-red-600 text-white hover:bg-red-700` | Nonaktifkan, Hapus, Keluar |
| Link | `text-sm font-semibold text-indigo-600 hover:underline` | Tautan aksi di tabel |

Status disabled: `disabled:opacity-50` (`cursor-not-allowed` pada tombol primary). Teks tombol saat memproses diganti ("Memproses...", "Menyimpan...") dan tombol dinonaktifkan.

### 6.2 Kartu

`.vs-card` untuk semua kartu umum (halaman auth, status, voucher, tabel admin). Kartu yang bisa diklik (game, tawaran): `rounded-xl border` dengan `hover:-translate-y-1 hover:border-indigo-500 hover:shadow-lg`.

### 6.3 Input dan form

- Gaya input: `rounded-lg border bg-white px-3 py-2 text-sm outline-none focus:ring-2` (gelap: `dark:bg-gray-800`).
- Fokus: `focus:border-indigo-500 focus:ring-indigo-500/30`. Galat: `border-red-500 focus:ring-red-500/30`.
- Setiap input dibungkus `<label>` (label di atas, `text-xs font-medium`), bukan placeholder saja.
- Pesan galat tampil tepat di bawah field (`text-red-600`) dan ringkasan galat di atas form memakai `role="alert"`.
- Validasi dilakukan di klien untuk kenyamanan, dan selalu diulang di server (pesan field dari API ditampilkan apa adanya).
- Kolom password punya tombol "Lihat/Sembunyi".

### 6.4 Pilihan (opsi top-up, metode bayar, voucher)

Kelas `.tt-option` dengan indikator radio `.tt-radio`. Terpilih ditandai `data-selected="true"`: border indigo `#4F46E5` dan cincin `0 0 0 2px rgba(79,70,229,.25)`. Opsi tidak tersedia: `disabled`, opasitas 0.55, radio bergaris putus-putus.

### 6.5 Pill status

`Pill` (`ad-pill`): `rounded-full px-2.5 py-0.5 text-[11px] font-semibold`, nada sesuai tabel warna status.

### 6.6 Tabel (admin)

`.ad-table`: header huruf kapital kecil `text-[11px] uppercase` abu-abu, baris `hover:bg-gray-50`, baris terpilih `#EEF2FF`. Selalu dibungkus `overflow-x-auto` dan diikuti komponen `Pagination` ("Menampilkan 1-8 dari 42 produk").

### 6.7 Modal

`Modal`: lapisan `bg-black/50`, `role="dialog"` `aria-modal`, kartu `max-w-md` (lebar: `max-w-2xl`), tombol tutup berlabel. Aksi destruktif selalu lewat modal konfirmasi yang menjelaskan akibatnya.

### 6.8 Umpan balik

| Jenis | Komponen | Gaya |
|---|---|---|
| Sukses | `Toast` (`role="status"`) | `bg-green-50 text-green-700`, tombol tutup |
| Galat | `ErrorBanner` (`role="alert"`) | `bg-red-50 text-red-700` |
| Peringatan | kotak kuning | `bg-yellow-50 text-yellow-800` |
| Memuat | teks "Memuat..." | `text-gray-500`, tengah |

### 6.9 Sampul game

`GameCover`: memakai gambar bila ada; bila tidak, gradien dari hue yang dihitung dari nama game dengan inisial dua huruf putih tebal. Gambar selalu punya `alt` nama game.

### 6.10 Navigasi

- Navbar pelanggan: logo "Vouch Store" (Vouch indigo), tautan Beranda / Katalog / Promo, pencarian, sakelar mode gelap, saldo poin (`P = n`), avatar dengan dropdown (Panel Admin untuk admin, Pengaturan, Voucher, Riwayat, Keluar).
- Admin: header dengan lencana "ADMIN", sidebar (Dashboard, Kelola Produk, Pesanan, Voucher, Game, Misi); item aktif `bg-indigo-600 text-white`.

## 7. Tiga keadaan wajib untuk setiap tampilan data

Setiap daftar atau halaman yang memuat data harus punya:

1. **Loading** — teks "Memuat ..." di tengah.
2. **Empty** — kartu dengan ikon emoji, judul tebal, satu kalimat penjelasan, dan tombol aksi (contoh: "Belum ada transaksi" + "Mulai Top Up").
3. **Error** — kartu `role="alert"` berisi pesan dari API dan tombol "Coba lagi". Sesi habis (401) mengarahkan ke halaman login atau menampilkan ajakan masuk.

## 8. Mode gelap

- Dikendalikan kelas `dark` pada `<html>` (varian `@custom-variant dark`), diatur oleh `ThemeSync` dari pilihan pengguna, atau dari `prefers-color-scheme` bila belum memilih.
- Setiap komponen baru wajib menyertakan pasangan `dark:` untuk latar, border, dan teks. Kartu khusus memakai override di CSS (`.dark .vs-card`).

## 9. Aksesibilitas

- HTML semantik (`header`, `nav`, `main`, `footer`, `dl` untuk pasangan label-nilai, `ol` untuk langkah).
- Kontrol yang berupa ikon atau simbol memakai `aria-label` ("Menu", "Tutup", "Sebelumnya").
- Sakelar memakai `role="switch"` dan `aria-checked`.
- Progress misi memakai `role="progressbar"` dengan `aria-valuenow/min/max`.
- Pesan dinamis memakai `role="status"` (sukses) atau `role="alert"` (galat).
- Fokus keyboard harus selalu terlihat (cincin fokus indigo pada input; jangan menghapus outline pada tombol tanpa pengganti).
- Teks kecil (`text-[10px]`) hanya untuk label pelengkap, tidak untuk informasi utama.

## 10. Tiga jenis CSS yang dipakai

Sesuai komentar di kode, proyek sengaja memakai ketiganya:

| Jenis | Contoh |
|---|---|
| Eksternal | `components/transaksi.css`, `components/admin/admin.css` |
| Internal | tag `<style>` di `TopupForm` dan `PointsPopup` |
| Inline | `style={{ width: ... }}` pada bar progres, tinggi batang grafik, gradien sampul game |

## 11. Hal yang perlu dirapikan (temuan saat menyusun panduan)

- `Toggle` di `admin/ui.tsx` memakai kelas `left-18px` yang bukan kelas Tailwind valid; seharusnya `left-[18px]` (seperti sakelar di Navbar).
- `lib/store.ts` masih memuat data demo localStorage lama; sekarang hanya tema dan `useNow/useNowSec` yang dipakai. Sisanya bisa dibersihkan.
- `PointsPopup.tsx` masih membaca `useAccount` dari `lib/store`, padahal sesi sekarang dari `lib/session` (popup tidak akan pernah tampil). Putuskan: dihapus, atau disambungkan ke saldo poin dari API.
- `README (REQUIREMENTS)` di `my-app` masih menyebut akun localStorage; perbarui supaya sama dengan README utama.
