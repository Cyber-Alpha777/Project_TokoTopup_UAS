# Hasil Uji Aplikasi

| Partisipan | Tugas | Selesai? | Waktu | Masalah yang Diamati | Tingkat Keparahan (Rendah/Sedang/Tinggi) | Saran |
| --- | --- | --- | --- | --- | --- | --- |
| P1 | M1: "Buat akun baru, lalu masuk ke aplikasi."<br>M2: "Isi ulang ML dengan nominal terkecil, lalu selesaikan pembayarannya."<br>M3: "Cari pesanan tadi di riwayat dan lihat statusnya. Buat satu pesanan baru, lalu batalkan." | Ya | 20 menit | ID dapat diisi dengan huruf, surel dapat diisi sembarangan, dan pengguna harus masuk terlebih dahulu sebelum dapat melakukan isi ulang. | Sedang | 1. Tombol voucer diletakkan di samping tampilan total harga atau setelah pemilihan metode pembayaran karena posisi saat ini membingungkan dan merepotkan.<br>2. Antarmuka pada perangkat seluler dapat ditingkatkan lagi.<br>3. Batas waktu pembayaran dipersingkat menjadi sekitar 5–20 menit.<br>4. Nomor telepon tidak diwajibkan demi privasi.<br>5. Kata sandi sebaiknya memuat minimal satu angka, satu karakter khusus, dan satu huruf kapital. |
| P2 | M1: "Buat akun baru, lalu masuk ke aplikasi."<br>M2: "Isi ulang ML dengan nominal terkecil, lalu selesaikan pembayarannya."<br>M3: "Cari pesanan tadi di riwayat dan lihat statusnya. Buat satu pesanan baru, lalu batalkan." | Ya | 1 menit 20 detik | Tampilan menyerupai situs web baca manga bajakan (ilegal). | Rendah | Tambahkan dekorasi pada halaman depan, misalnya ornamen garis lengkung dan sejenisnya. |
| P3 | M1: "Buat akun baru, lalu masuk ke aplikasi."<br>M2: "Isi ulang ML dengan nominal terkecil, lalu selesaikan pembayarannya."<br>M3: "Cari pesanan tadi di riwayat dan lihat statusnya. Buat satu pesanan baru, lalu batalkan." | Ya | 2 menit 34 detik | Tidak ada. | Rendah | Kerja bagus. |
| P4 | M1: "Buat akun baru, lalu masuk ke aplikasi."<br>M2: "Isi ulang ML dengan nominal terkecil, lalu selesaikan pembayarannya."<br>M3: "Cari pesanan tadi di riwayat dan lihat statusnya. Buat satu pesanan baru, lalu batalkan." | Ya | 20 menit 50 detik | Proses pembayaran melalui QRIS tadi agak lama. | Rendah | Tidak ada saran. |

---

# D3. VSD Revisit

## 1. Prediksi VSD vs hasil uji

| Aspek VSD | Prediksi | Hasil uji | Status |
|---|---|---|---|
| Stakeholder langsung (pembeli/member) | Pembeli ingin top up cepat dan aman tanpa friksi. | 4 dari 4 peserta menyelesaikan semua tugas. Friksi muncul pada form (ID dan surel bisa diisi sembarangan) dan posisi voucer. | Sebagian terkonfirmasi |
| Stakeholder tidak langsung (pemilik akun game) | ID yang salah dapat mengirim item ke akun orang lain. | P1: ID menerima huruf dan surel tidak divalidasi ketat. | Terkonfirmasi |
| Waktu, tenggat bayar | Pesanan tertahan selama menunggu pembayaran. | P1 meminta batas 5–20 menit; saat ini 60 menit dan voucer yang dipakai ikut terkunci selama itu. | Terkonfirmasi |
| Nilai: privasi | Data pribadi dikumpulkan seminimal mungkin. | P1: nomor telepon tidak perlu diwajibkan, padahal skema `users` mewajibkan `whatsapp` dan `birth_date`. | Terkonfirmasi |
| Nilai: kepercayaan | Pengguna percaya pada pembayaran dan akun. | P2: tampilan mirip situs bajakan. P1: aturan kata sandi lemah. | Terkonfirmasi |
| Nilai: kemudahan | Dapat dipakai di semua perangkat. | P1: antarmuka seluler perlu ditingkatkan. | Terkonfirmasi |
| Waktu jangka panjang dan Pervasiveness (poin, quest) | Poin dan quest membentuk kebiasaan top up berulang. | Tidak ada tugas yang menyentuh fitur ini. | Tidak teruji |

## 2. Yang tidak diprediksi

1. **Kesan "situs ilegal" (P2).** Risiko yang diprediksi bersifat fungsional, bukan persepsi. Untuk toko yang menerima pembayaran, ini masalah nilai kepercayaan.
2. **Voucer terkunci selama jendela bayar.** Voucer ditandai terpakai saat pesanan dibuat dan baru dikembalikan bila pembayaran gagal, sehingga dengan jendela 60 menit voucer tertahan lama.
3. **Posisi voucer.** Voucer dipilih sebelum total harga dan metode bayar diketahui, sehingga menjadi titik bingung, bukan insentif.

## 3. Value tension

| Tension | Bukti dari uji | Keputusan |
|---|---|---|
| Privasi vs keamanan transaksi | P1 menolak kewajiban nomor telepon, sementara kontak dibutuhkan untuk sengketa. | [belum ada keputusan, diisi nanti] |
| Kemudahan vs keamanan akun | P1 ingin kata sandi lebih kuat, sementara pendaftaran harus tetap cepat. | [belum ada keputusan, diisi nanti] |
| Kemudahan vs ketepatan data | Form bebas isi cepat, tetapi berisiko salah kirim item. | [belum ada keputusan, diisi nanti] |

## 4. Perubahan desain akibat temuan

| ID | Temuan | Peserta | Tingkat | Perubahan | Lokasi |
|---|---|:---:|:---:|---|---|
| F1 | ID menerima huruf | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F2 | Surel sembarang | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F3 | Batas bayar terlalu panjang | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F4 | Posisi voucer membingungkan | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F5 | WhatsApp wajib | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F6 | Kata sandi lemah | P1 | Sedang | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F7 | UI seluler | P1 | Rendah | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F8 | Tampilan mirip situs bajakan | P2 | Rendah | [belum ada perubahan, diisi nanti] | [diisi nanti] |
| F9 | QRIS terasa lama | P4 | Rendah | [belum ada perubahan, diisi nanti] | [diisi nanti] |
