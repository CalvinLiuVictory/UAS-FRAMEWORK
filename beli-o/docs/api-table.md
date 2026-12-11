# Dokumentasi API dan Keterlacakan (C5)

Syarat C5: minimal 15 route handler, masing-masing menjalankan satu aksi concept atau satu sync, semua input divalidasi Zod di server, kode status HTTP benar, format error konsisten. Server action tidak dihitung. Daftar di bawah berisi **62 route handler**.

## Aturan umum

- **Lapisan tipis:** route handler hanya memvalidasi input (Zod), memeriksa sesi dan peran, lalu memanggil sync atau aksi concept. Logika bisnis ada di `src/syncs/` dan `src/concepts/`.
- **Sesi:** cookie sesi Auth.js. Tanpa sesi valid: 401.
- **Format sukses:** `{ "data": ... }`. Daftar berhalaman: `{ "data": [...], "page": 1, "pageSize": 20, "total": 134 }`.
- **Format error:** `{ "error": { "code": "VALIDATION_FAILED", "message": "...", "details": [ ... ] } }`.
- **Kode status:** 200 berhasil, 201 dibuat, 204 berhasil tanpa isi, 400 input tidak valid (Zod), 401 belum login, 403 peran salah, 404 tidak ditemukan atau bukan milik sendiri, 409 melanggar `requires` (status tidak cocok, duplikat, stok kurang), 429 rate limit.
- **Kode error:** `VALIDATION_FAILED`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `RATE_LIMITED`. Pelanggaran `requires` mengembalikan 409 dengan `code` yang menyebut klausanya (misal `STOCK_INSUFFICIENT`).
- **Peran:** V Visitor, B Buyer, S Seller, A Admin. `*` berarti hanya data milik sendiri.

## Autentikasi (Authentication)

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 1 | POST | `/api/auth/register` | Daftar akun, kirim tautan verifikasi | V | `name`, `email`, `password`, `role` (BUYER atau SELLER) | 201 `{user}`; 409 email dipakai | `Authentication.register`, S1 |
| 2 | GET | `/api/auth/verify?token=` | Verifikasi email, gabung komunitas bila domain cocok | V | query `token` | 200 lalu redirect ke Login dengan banner; 400 token tidak valid atau kedaluwarsa | `Authentication.verifyEmail`, S2 |
| 3 | POST | `/api/auth/[...nextauth]` (login) | Login dengan email dan password | V | `email`, `password` | 200 sesi; 401 salah atau email belum terverifikasi | `Authentication.login` |
| 4 | POST | `/api/auth/[...nextauth]` (signout) | Logout | B S A | — | 204 | `Authentication.logout` |
| 5 | DELETE | `/api/account` | Hapus akun sendiri | B S A | `password` | 204; 409 masih ada pesanan aktif; 401 password salah | `Authentication.deleteAccount`, S23–S28 |

## Produk dan katalog (Product, Community, SellerVerification, Promotion)

| # | Method | Path | Tujuan | Peran | Body atau query | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 6 | GET | `/api/products` | Cari, saring, halaman produk, dengan label Promosi | V B S A | `q`, `categoryId`, `minPriceIdr`, `maxPriceIdr`, `community` (true), `verified` (true), `page`, `pageSize` (1–50) | 200 daftar berhalaman; 401 bila `community=true` tanpa login | `Product.listSearchFilter`, S3, S4, S5 |
| 7 | GET | `/api/products/:id` | Detail produk dan kategorinya | V B S A | — | 200 `{product}`; 404 | `Product.get` |
| 8 | POST | `/api/products` | Buat produk | S | `title`, `description`, `priceIdr`, `stock`, `imageUrl`, `categoryIds` | 201 `{id}`; 400 | `Product.create` |
| 9 | PATCH | `/api/products/:id` | Ubah produk | S* | field seperti `create` | 200; 403 bukan pemilik; 409 sudah diturunkan | `Product.update`, S15 |
| 10 | POST | `/api/products/:id/archive` | Arsipkan produk | S* | — | 200; 409 bukan ACTIVE | `Product.archive`, S15 |
| 11 | POST | `/api/products/:id/unarchive` | Aktifkan kembali | S* | — | 200; 409 bukan ARCHIVED | `Product.unarchive`, S15 |
| 12 | GET | `/api/seller/products` | Daftar produk sendiri | S | `status` | 200 | `Product.listBySeller` |
| 13 | POST | `/api/admin/products/:id/takedown` | Turunkan produk dan akhiri promosinya | A | `reason` | 200; 400 alasan kosong; 409 sudah diturunkan | `Product.takeDown`, S19, S20 |
| 14 | GET | `/api/categories` | Daftar kategori untuk filter dan form | V B S A | — | 200 | (baca kategori Product) |

## Keranjang (Cart)

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 15 | GET | `/api/cart` | Lihat keranjang | B | — | 200 `{items}` | `Cart.summary` |
| 16 | POST | `/api/cart/items` | Tambah ke keranjang | B | `itemId`, `quantity` | 201; 409 stok tidak cukup; 401 | `Cart.addItem`, S6, S7 |
| 17 | PATCH | `/api/cart/items/:id` | Ubah jumlah | B* | `quantity` | 200; 400; 404 | `Cart.updateQuantity` |
| 18 | DELETE | `/api/cart/items/:id` | Hapus satu item | B* | — | 204; 404 | `Cart.removeItem` |
| 19 | DELETE | `/api/cart` | Kosongkan keranjang | B | — | 204 | `Cart.clear` |

## Pesanan (Order)

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 20 | POST | `/api/orders/quote` | Rincian biaya dari keranjang | B | `handoverType`, `handoverPointId?` | 200 `{subtotalIdr, serviceFeeIdr, deliveryFeeIdr, totalIdr}`; 409 keranjang kosong | `Order.quote`, S8 |
| 21 | POST | `/api/orders` | Buat pesanan, satu per penjual | B | `handoverType`, `handoverPointId?`, `address?`, `note?`, `paymentMethod` | 201 `{orderIds}`; 409 stok kurang atau titik temu tidak aktif | `Order.place`, S10, S11, S12 |
| 22 | GET | `/api/orders` | Daftar pesanan milik sendiri | B S | `status`, `page` | 200 | `Order.list` |
| 23 | GET | `/api/orders/:id` | Detail pesanan | B* S* | — | 200; 404 | `Order.get` |
| 24 | POST | `/api/orders/:id/accept` | Penjual menerima | S* | — | 200; 409 bukan PENDING | `Order.accept` |
| 25 | POST | `/api/orders/:id/ready` | Siap diambil | S* | — | 200; 409 bukan ACCEPTED | `Order.markReady` |
| 26 | POST | `/api/orders/:id/received` | Pembeli menandai diterima | B* | — | 200; 409 bukan READY | `Order.markReceived` |
| 27 | POST | `/api/orders/:id/cancel` | Batalkan dan kembalikan stok | B* S* | — | 200; 409 bukan PENDING atau ACCEPTED | `Order.cancel`, S13 |
| 28 | GET | `/api/handover-points` | Titik temu komunitas saya | B | — | 200 | `Order.listHandoverPoints`, S9 |
| 29 | POST | `/api/admin/handover-points` | Tambah titik temu | A | `name`, `description`, `communityId` | 201 | `Order.addHandoverPoint` |
| 30 | PATCH | `/api/admin/handover-points/:id` | Aktifkan atau nonaktifkan | A | `isActive` | 200 | `Order.setHandoverPointActive` |

## Review

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 31 | GET | `/api/products/:id/reviews` | Daftar review produk | V B S A | — | 200 | `Review.list` |
| 32 | POST | `/api/reviews` | Tulis review | B* | `orderItemId`, `productId`, `rating` (1–5), `comment` | 201; 403 belum diterima; 409 sudah direview | `Review.add`, S14 |
| 33 | DELETE | `/api/admin/reviews/:id` | Hapus review | A | — | 204; 404 | `Review.remove` |

## Promosi (Promotion)

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 34 | POST | `/api/promotions` | Ajukan promosi | S* | `listingId`, `durationDays` | 201; 409 slot habis atau sudah dipromosikan; 403 bukan produk sendiri | `Promotion.apply`, S16 |
| 35 | DELETE | `/api/promotions/:id` | Batalkan promosi | S* | — | 200; 409 bukan ACTIVE | `Promotion.cancel` |
| 36 | PATCH | `/api/admin/promotion-settings` | Atur porsi dan total slot | A | `smallSellerSharePercent?`, `totalSlots?` | 200; 400 di luar 0–100 | `Promotion.setSmallSellerShare`, `Promotion.setTotalSlots`, S21 |
| 37 | POST, GET | `/api/cron/expire-promotions` | Akhiri promosi kedaluwarsa (terjadwal). GET dipakai Vercel Cron | sistem | header `x-cron-secret` atau `Authorization: Bearer <CRON_SECRET>` | 200 `{expired}` | `Promotion.expireDue` |

## Preferensi dan rekomendasi (Preference)

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 38 | GET | `/api/preferences/me` | Lihat preferensi sendiri | B S A | — | 200 | `Preference.get` |
| 39 | PATCH | `/api/preferences/me` | Ubah persetujuan atau notifikasi | B S A | `personalizationEnabled?`, `promoNotificationFrequency?` | 200; 400 | `Preference.setPersonalization`, `Preference.setNotificationFrequency` |
| 40 | GET | `/api/recommendations` | Rekomendasi bila personalisasi aktif | B | — | 200 daftar (kosong bila nonaktif) | S22 |

## Verifikasi penjual dan komunitas

| # | Method | Path | Tujuan | Peran | Body | Respons | Terlacak ke |
|---|---|---|---|---|---|---|---|
| 41 | POST | `/api/verifications` | Ajukan verifikasi dengan foto KTP (5 per menit) | S | multipart `file` (JPG/PNG/WebP, maks. 4 MB) | 201; 400 bukan gambar atau terlalu besar; 409 sudah PENDING atau APPROVED; 429 | `SellerVerification.uploadDocument`, `submit` |
| 42 | GET | `/api/verifications/me` | Status verifikasi sendiri | S | — | 200 `{status}` | `SellerVerification.status` |
| 43 | GET | `/api/admin/verifications` | Daftar pengajuan dengan nama dan email penjual | A | `status`, `email` | 200 | `SellerVerification.list`, `Authentication.profile` |
| 44 | POST | `/api/admin/verifications/:id/approve` | Setujui | A | — | 200; 409 bukan PENDING | `SellerVerification.approve`, S17 |
| 45 | POST | `/api/admin/verifications/:id/reject` | Tolak dengan alasan | A | `reason` | 200; 400 alasan kosong; 409 | `SellerVerification.reject`, S18 |
| 63 | GET | `/api/verifications/documents/:id` | Foto KTP (hanya admin dan pemilik) | S A | — | 200 gambar; 401; 403 pembeli; 404 bukan pemilik | `SellerVerification.document` |
| 46 | GET | `/api/communities/me` | Komunitas yang saya ikuti | B S A | — | 200 | `Community.communityOf` |
| 47 | POST | `/api/communities/:id/leave` | Keluar dari komunitas | B S A | — | 204; 404 bukan anggota | `Community.leave` |
| 48 | POST | `/api/admin/communities` | Buat komunitas dan domainnya | A | `name`, `location`, `emailDomains` | 201 | `Community.create`, `Community.addDomain` |
| 49 | GET | `/api/admin/reports/orders` | Ringkasan pesanan pada periode | A | `from`, `to` | 200; 400 `from > to` | `Order.summary`, S29 |
| 50 | GET | `/api/promotions` | Promosi milik penjual dan pengaturan slot | S | | 200 `{items, setting}` | `Promotion.listBySeller`, `Promotion.getSetting` |
| 51 | GET | `/api/admin/promotion-settings` | Pengaturan total slot dan porsi penjual kecil | A | | 200 | `Promotion.getSetting` |
| 52 | GET | `/api/account` | Profil akun sendiri (nama, email, peran) | B S A | | 200 `{id, name, email, role}`; 401 | `Authentication.profile` |
| 53 | PATCH | `/api/account` | Ubah nama akun | B S A | `name` (1–80 karakter) | 200 profil baru; 400 nama kosong atau terlalu panjang | `Authentication.updateProfile` |
| 54 | POST | `/api/account/password` | Ubah password | B S A | `currentPassword`, `newPassword` (min. 8) | 204; 400 password baru pendek atau sama dengan yang lama; 401 password saat ini salah; 429 | `Authentication.changePassword` |
| 56 | GET | `/api/seller/reviews` | Ulasan atas produk milik penjual (dengan balasan) | S | | 200 daftar; 403 bukan penjual | `Review.listByProducts`, S31 |
| 57 | POST | `/api/reviews/:id/reply` | Penjual membalas ulasan produknya | S | `text` (1–500) | 204; 400 kosong atau terlalu panjang; 403 bukan produk miliknya; 404; 429 | `Review.reply`, S32 |
| 55 | GET | `/api/seller/stats` | Penghasilan, pesanan berjalan, rating toko dan rating per produk | S | | 200 `{completedOrders, earnedIdr, last30DaysIdr, openOrders, pendingIdr, rating, products[]}`; 403 bukan penjual | `Order.sellerSummary`, `Product.listBySeller`, `Review.ratingSummary`, S30 |

## Pemeriksaan keterlacakan

- Setiap baris menunjuk ke aksi B4 atau sync B5. Tidak ada route tanpa asal di concept.
- **Aksi B4 tanpa route** (dipakai internal oleh sync, bukan lewat API): `Product.getMany`, `Product.reduceStock`, `Product.restoreStock`, `Order.isItemReceived`, `Order.anonymize`, `SellerVerification.removeBySeller` (S38), `Cart.removeItems`, `Cart.deleteCart`, `Review.removeByBuyer`, `Community.joinByDomain`, `Community.matchesDomain`, `Community.fellowMembers`, `Community.members`, `Preference.initialize`, `Preference.remove`, `Promotion.cancelForListing`, `Promotion.isPromoted`, `Promotion.promotedAmong`, `SellerVerification.approvedSellers`, dan `Authentication.getUser`, `getRole`.
- **Sync B5 yang ditampilkan lewat route:** S1–S22, S23–S28 (lewat nomor 5), S29 (nomor 49), S30 (nomor 55), serta S31 dan S32 (nomor 56 dan 57). Setiap sync berupa satu fungsi di `src/syncs/`.
- Pembuatan akun admin dan seed komunitas dilakukan lewat `prisma/seed.ts`.

## Rate limiting (C7)

Login, register, verify, `POST /api/account/password`, `POST /api/orders`, `POST /api/reviews`, dan `POST /api/promotions` dibatasi per IP dan per akun (misal 10 percobaan login per menit). Pelampauan mengembalikan 429.

| 58 | POST | `/api/orders/:id/payment/report` | Pembeli melapor sudah membayar (QRIS atau transfer simulasi) | A: Order.reportPayment, S35 | tanpa isi | 
| 59 | POST | `/api/orders/:id/payment/confirm` | Penjual mengonfirmasi pembayaran | A: Order.confirmPayment, S36 | tanpa isi |
| 60 | GET | `/api/notifications` | Daftar notifikasi dan jumlah belum dibaca | A: Notification.list, unreadCount | |
| 61 | POST | `/api/notifications/:id/read` | Tandai satu notifikasi dibaca | A: Notification.markRead | |
| 62 | POST | `/api/notifications/read-all` | Tandai semua dibaca | A: Notification.markAllRead | |

## Catatan tambahan

- `GET /api/products` kini memuat `rating: {avg, count}` per item (dari `Review.ratingSummary`), dipakai kartu produk.
- Bahasa dan tema tidak lewat API: disimpan di cookie `lang` (`id`/`en`) dan `theme` (`light`/`dark`) dan dibaca server saat render.
- `POST /api/uploads` (khusus Seller dan Admin, multipart `file`, JPG/PNG/WebP maks. 4 MB) menyimpan gambar produk ke Vercel Blob dan mengembalikan `{ url }` yang dimasukkan ke `Product.imageUrl`. **Belum terhubung ke aksi concept atau sync** dan integrasi object storage perlu persetujuan dosen (C1.1) sebelum dihitung.
