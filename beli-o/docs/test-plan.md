# Rencana Pengujian (C8)

Syarat: unit test minimal 5 per concept dan mencakup **setiap aksi**, termasuk minimal satu kondisi `requires` yang gagal per aksi. Nama tes mengikuti klausa yang diperiksa. Integrasi minimal 2 per fitur utama, termasuk satu tes otorisasi (peran salah ditolak). End-to-end minimal 1 per fitur. Cakupan baris dan cabang untuk concept dan sync minimal 60% di M3 dan 80% di M6, API (route handler) minimal 70% di M6. GitHub Actions menggagalkan build bila cakupan di bawah ambang, dan PR tidak bisa digabung saat CI gagal.

Format nama: `<Concept>.<action>: <klausa>`. Tiap aksi punya tes sukses (effects) dan tes gagal (requires).

## 1. Unit test per concept

### Order (Daud)
- `Order.quote: menghitung subtotal, biaya, dan total` / `requires items tidak kosong` / `requires unitPriceIdr > 0 dan quantity >= 1` / `requires biaya >= 0`
- `Order.place: membuat order PENDING dengan snapshot judul dan harga` / `requires buyer != seller` / `requires paymentMethod COD atau TRANSFER_SIM` / `requires titik temu aktif untuk MEETING_POINT` / `requires alamat untuk ADDRESS`
- `Order.accept: PENDING menjadi ACCEPTED` / `requires hanya seller pemilik` / `requires status PENDING`
- `Order.markReady: ACCEPTED menjadi READY` / `requires status ACCEPTED`
- `Order.markReceived: READY menjadi RECEIVED` / `requires hanya buyer pemilik` / `requires status READY`
- `Order.cancel: PENDING atau ACCEPTED menjadi CANCELLED` / `requires status bukan READY atau RECEIVED` / `requires actor adalah buyer atau seller`
- `Order.list: hanya order milik pengguna` / `Order.get: mengembalikan order dan item` / `requires order ada`
- `Order.isItemReceived: true hanya bila RECEIVED dan buyer cocok` / `false untuk buyer lain`
- `Order.addHandoverPoint` / `requires name tidak kosong`; `Order.setHandoverPointActive` / `requires titik ada`; `Order.listHandoverPoints: hanya yang aktif dalam group`
- `Order.anonymize: mengosongkan alamat dan catatan` / `requires tidak ada order aktif`

### Product (Yeri)
- `Product.create: membuat ACTIVE dengan kategori` / `requires title tidak kosong` / `requires priceIdr > 0` / `requires stock >= 0` / `requires kategori ada`
- `Product.update` / `requires hanya pemilik` / `requires bukan TAKEN_DOWN`
- `Product.archive: ACTIVE menjadi ARCHIVED` / `requires status ACTIVE`; `Product.unarchive` / `requires status ARCHIVED`
- `Product.get` / `requires produk ada`; `Product.getMany: melewati ID yang tidak ada`
- `Product.listSearchFilter: hanya ACTIVE, cocok query, kategori, dan sellerIds` / `requires page >= 1` / `requires pageSize 1–50` / `filter rentang harga` / `requires 0 <= minPriceIdr <= maxPriceIdr`
- `Order.summary: hitung pesanan, total RECEIVED, dan penjual berbeda pada periode` / `requires from <= to`
- `Product.listBySeller: filter status`
- `Product.takeDown: menjadi TAKEN_DOWN dengan alasan` / `requires reason tidak kosong` / `requires belum diturunkan`
- `Product.reduceStock` / `requires stok cukup` / `requires quantity >= 1`; `Product.restoreStock`

### Cart (Wenzel)
- `Cart.addItem: membuat keranjang dan item baru` / `menambah jumlah bila item sudah ada` / `requires quantity >= 1`
- `Cart.updateQuantity` / `requires milik buyer` / `requires newQuantity >= 1`
- `Cart.removeItem` / `requires item milik buyer`; `Cart.removeItems: melewati item yang tidak ada` / `requires keranjang ada`
- `Cart.clear` / `requires keranjang ada`; `Cart.summary` / `requires keranjang ada`; `Cart.deleteCart: tidak error bila tidak ada`

### Review (Wenzel)
- `Review.add: membuat review` / `requires belum ada review untuk item ini` / `requires rating bilangan bulat 1–5`
- `Review.ratingSummary: rata-rata 1 desimal dan jumlah per produk, produk tanpa review bernilai 0`
- `Review.list: hanya untuk produk itu`; `Review.remove` / `requires review ada`; `Review.removeByBuyer: menghapus semua milik buyer`

### Community (Wenzel)
- `Community.create` / `requires name dan location tidak kosong` / `requires nama unik`
- `Community.addDomain: disimpan huruf kecil` / `requires komunitas ada` / `requires domain belum dipakai`
- `Community.joinByDomain: membuat Membership` / `requires domain cocok` / `requires belum menjadi anggota`
- `Community.leave` / `requires Membership ada`; `Community.members` / `requires komunitas ada`
- `Community.matchesDomain: true dan false`; `Community.fellowMembers: termasuk diri sendiri, kosong bila tanpa komunitas`; `Community.communityOf`; `Community.removeUser`

### Promotion (Edgard)
- `Promotion.apply: membuat ACTIVE dengan masa tayang` / `requires durationDays >= 1` / `requires listing belum ACTIVE` / `requires slot belum penuh` / `requires slot non-penjual-kecil tidak melewati sisa`
- `Promotion.cancel` / `requires hanya pemilik` / `requires status ACTIVE`; `Promotion.cancelForListing`
- `Promotion.expireDue: hanya yang endsAt lewat`; `Promotion.setSmallSellerShare` / `requires 0–100`; `Promotion.setTotalSlots` / `requires >= 0`
- `Promotion.isPromoted: dalam masa tayang`; `Promotion.promotedAmong`

### Preference (Edgard)
- `Preference.initialize: default personalisasi mati dan notifikasi OFF` / `requires belum ada`
- `Preference.setPersonalization` / `requires preferensi ada`; `Preference.setNotificationFrequency` / `requires frekuensi valid`
- `Preference.get` / `requires preferensi ada`; `Preference.remove: tidak error bila tidak ada`

### SellerVerification (Calvin)
- `SellerVerification.submit` / `requires evidenceUrl tidak kosong` / `requires tidak ada PENDING atau APPROVED`
- `SellerVerification.approve` / `requires status PENDING`; `reject` / `requires reason` / `requires status PENDING`
- `SellerVerification.status: UNVERIFIED bila belum ada`; `list: filter status`; `approvedSellers`

### Authentication (Calvin, pendukung)
- `profile` / `updateProfile` / `requires nama 1–80 karakter`; `changePassword` / `requires password saat ini benar` / `requires password baru minimal 8 dan berbeda`
- `register` / `requires email unik` / `requires role BUYER atau SELLER`; `verifyEmail` / `requires token valid dan belum kedaluwarsa`; `login` / `requires password cocok` / `requires email terverifikasi`; `logout`; `deleteAccount` / `requires password cocok`

## 2. Tes sync dan integrasi (minimal 2 per fitur, tiap fitur satu tes otorisasi)

| Fitur | Tes | Mencakup |
|---|---|---|
| F1 Belanja biaya jelas | `S6/S7: tambah ke keranjang ditolak tanpa login dan saat stok kurang` | Sync, API, otorisasi |
| F1 | `S8/S10/S11/S12: keranjang dua penjual menjadi dua order, stok turun, keranjang bersih` | Sync berantai, transaksi |
| F1 | `S13: batal mengembalikan stok` ; `S14: review hanya setelah diterima` | Cascade, lintas concept |
| F2 Rekomendasi sesuai persetujuan | `S1: register membuat preferensi default mati` | Sync, API |
| F2 | `S22: rekomendasi kosong bila personalisasi mati, terisi bila aktif` ; `S23/S24–S28: hapus akun ditolak saat ada order aktif, membersihkan data bila boleh` | Cascade, guard |
| F3 Promosi berlabel | `S16: promosi ditolak untuk produk milik orang lain` (otorisasi) ; `S5: listing promosi berlabel` | Akses, lintas concept |
| F3 | `S21: hanya admin boleh mengatur porsi, seller ditolak 403` (otorisasi) ; `S20: takedown mengakhiri promosi` | Akses, cascade |
| Penghasilan dan rating penjual | `S30: seller melihat penghasilan hanya dari order RECEIVED (tanpa biaya layanan) dan rating per produk; buyer ditolak 403` | Akses, lintas concept |
| Akun | `GET/PATCH /api/account dan POST /api/account/password: ubah nama, ganti password, login ulang dengan password baru, password lama salah ditolak 401` | API, validasi |
| Admin Reports | `S29: hanya admin boleh membaca ringkasan, buyer dan seller ditolak 403` | Akses |
| F4 Komunitas dan penjual terverifikasi | `S2: verifikasi email domain kampus membuat Membership, domain lain tidak` ; `S3: filter Komunitas saya` | Sync, API |
| F4 | `S17/S18: buyer atau seller menyetujui verifikasi ditolak 403` (otorisasi) ; `S9: titik temu hanya komunitas sendiri` | Akses, lintas concept |

Total 18 tes integrasi, di atas minimum 8.

## 3. End-to-end (Playwright), 1 per fitur

| Fitur | Alur |
|---|---|
| F1 | Login buyer, cari produk, tambah ke keranjang, checkout dengan titik temu, lihat di My Orders, seller menerima, buyer menandai diterima |
| F2 | Login, buka Privacy Settings, nyalakan rekomendasi, lihat Home, matikan, rekomendasi hilang |
| F3 | Seller mengajukan promosi, admin mengatur porsi slot, buyer melihat label Promosi di katalog |
| F4 | Register email kampus, buka tautan verifikasi (tautan dev), seller mengajukan verifikasi, admin menyetujui, katalog menampilkan badge dan filter Komunitas saya |

### UI tambahan (tahap penyempurnaan C6)

Belum otomatis, perlu ditambahkan ke Playwright: (1) klik bintang ke-4 pada form ulasan mengirim rating 4 dan penjual melihat rata-rata di dashboard; (2) tombol ID/EN mengubah teks halaman dan `<html lang>`; (3) tombol tema mengubah `data-theme` dan bertahan setelah muat ulang; (4) viewport 390 px tidak memiliki scroll horizontal dan bilah tab bawah tampil; (5) menu avatar terbuka, bisa dioperasikan keyboard (panah, Esc), dan Keluar berfungsi.

## 4. Cakupan dan CI

- `vitest --coverage` dengan ambang di `vitest.config.ts`: `src/concepts/**` dan `src/syncs/**` baris 60% dan cabang 60% (M3), naik ke 80% (M6). `src/app/api/**` baris 70% (M6). Komponen React tidak diukur.
- GitHub Actions: `lint` (termasuk aturan larangan concept saling impor), `tsc`, `vitest --coverage`, `playwright test`, `npm audit --audit-level=high`. Build gagal bila ada yang di bawah ambang atau gagal.
- Ringkasan cakupan terbaru dimasukkan ke README.
- Data uji: basis data uji terpisah (skema yang sama, dibersihkan per tes), dengan seed kecil.
