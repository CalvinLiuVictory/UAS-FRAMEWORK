# Design Change Log

Catat setiap perubahan desain setelah B (concept, sync, ERD, halaman) beserta alasannya. Wajib bila skema implementasi berbeda dari ERD B7 (C4).

| Tanggal | Bagian | Perubahan | Alasan | Pelaksana |
|---|---|---|---|---|
| | | Tambah `VerificationToken` ke ERD | Dibutuhkan Auth.js untuk tautan verifikasi email | |
| | | Selaraskan F3 dengan B4 (admin menetapkan porsi, bukan menyetujui promosi) | Flow dan spesifikasi berbeda | |
| | | Keputusan `Review.remove`: hanya Admin | Aksi B4 tidak memeriksa pemilik | |
| 2026-11-17 | C4 | Skema Prisma diperbaiki: enum satu baris diubah menjadi bentuk valid; generator `prisma-client` (Prisma 7) dengan adaptor `pg` | Skema draf tidak lolos validasi Prisma | |
| 2026-11-17 | C4 | `PromotionSetting` benar-benar disimpan di tabel (baris tunggal id = 1) | Pengaturan slot harus bertahan antar permintaan | |
| 2026-11-17 | C2 | S11 sampai S13 dijalankan lewat `inTransaction` (satu `$transaction` Prisma) | B5 mewajibkan atomik | |
| 2026-11-17 | C5 | `GET /api/products` tidak mengembalikan `total` (hanya `page` dan `pageSize`) | `Product.listSearchFilter` belum menghitung total | |
| 2026-11-17 | C5 | `GET /api/categories` memakai aksi baca baru `Product.listCategories` | B4 tidak punya aksi baca kategori | |
| 2026-11-17 | C5 | `Promotion.expireDue` mengembalikan jumlah promosi yang diakhiri | Dibutuhkan respons `{expired}` pada rute cron | |
| 2026-11-18 | C6 | UI diimplementasikan dari wireframe B8.3 dengan gaya A (kobalt, kuning, Bricolage Grotesque dan Figtree) | Wireframe sengaja abu-abu, gaya visual diterapkan di tahap C | |
| 2026-11-18 | C6 | Filter rentang harga tidak ditampilkan di Catalog (API dan B4 mendukungnya) | Keputusan tim: dihapus dari UI | |
| 2026-11-18 | C5 | Tambah `GET /api/promotions` (promosi milik penjual dan pengaturan slot) dan `GET /api/admin/promotion-settings`; item katalog memuat `verified` | Dibutuhkan halaman My Promotions, Admin Reports, dan badge Terverifikasi | |
| 2026-11-18 | C4 | Tambah `Promotion.listBySeller` | Aksi baca untuk daftar promosi penjual | |
| 2026-11-20 | C5 | Tambah rute 52–55: `GET/PATCH /api/account`, `POST /api/account/password`, `GET /api/seller/stats` | Permintaan tim: seller melihat penghasilan dan rating, pengguna bisa edit akun dan ganti password | |
| 2026-11-20 | C4 | Tambah aksi `Authentication.profile`, `updateProfile`, `changePassword`; `Review.ratingSummary`; `Order.sellerSummary` | Aksi baca/ubah pendukung rute baru. B4 perlu disalin (aksi tambahan, tidak mengubah aksi lama) | |
| 2026-11-20 | C2 | Tambah sync permintaan S30 `sellerStats` (30 sync) | Menggabungkan Order, Product, Review untuk dashboard penjual. B5 perlu menambahkan S30 | |
| 2026-11-20 | C6 | Penghasilan seller = jumlah `subtotalIdr` order RECEIVED (biaya layanan tidak dihitung) | Biaya layanan milik platform | |
| 2026-11-20 | C6 | Rating review memakai bintang yang bisa diklik (radio, bisa dengan keyboard) dan menggantikan dropdown | Permintaan tim | |
| 2026-11-20 | C6 | Navigasi baru: menu avatar (Edit akun, Ubah password, Preferensi dan privasi, Pesanan/Dashboard, Keluar), halaman `/account`, pintasan `/` untuk pencarian | Navigasi laptop kurang fleksibel dan tidak ada ikon pengguna | |
| 2026-11-20 | C6 | Gaya visual diperkaya (header gradasi, kartu statistik berwarna, warna placeholder per produk) | UI dinilai terlalu polos | |
| 2026-11-22 | C6 | Dua bahasa (Indonesia dan Inggris): kamus di `src/lib/en/`, kunci = teks Indonesia, pilihan di cookie `lang`; tema terang/gelap di cookie `theme` mengikuti pengaturan sistem bila belum dipilih | Permintaan tim | |
| 2026-11-22 | C6 | Ponsel (di bawah 760 px): tautan utama menjadi bilah tab bawah, pencarian satu baris sendiri | Uji responsivitas | |
| 2026-11-22 | C6 | Tombol "Keluar" pada komunitas di Pengaturan diganti "Tinggalkan" | Kunci terjemahan "Keluar" dipakai untuk logout | |
| 2026-11-23 | C4 | `Review` mendapat `reply` dan `repliedAt` (tabel Prisma dan aksi `Review.reply`, `get`, `listByProducts`) | Penjual perlu melihat dan membalas ulasan. Migrasi skema diperlukan | |
| 2026-11-23 | C2 | Tambah sync S31 `SellerReadsOwnReviews` dan S32 `SellerRepliesToReview` (32 sync); rute 56 dan 57 | Balasan hanya untuk produk milik penjual (kepemilikan diperiksa di sync) | |
| 2026-11-23 | C6 | Bintang tema gelap diperbaiki (aturan CSS gabungan salah awalan); tab "Ulasan pembeli" di dashboard penjual; balasan tampil di halaman produk | Laporan tim | |
| 2026-11-23 | C6 | Performa: hapus `background-attachment: fixed`; tautan Masuk tanpa teks tersembunyi; heading hasil katalog | Lighthouse (aksesibilitas turun ke 94–96 setelah penyegaran, kembali 100) | |
| 2026-11-23 | C6 | Font di-self-host (`next/font/local`, berkas woff2 di `src/app/fonts`), favicon, bagian bawah halaman dimuat setelah bagian atas (anti layout shift), perbaikan nama tautan Keranjang | Lighthouse performa 70–80 pada mesin tim. Pada build produksi kini 93–100 di semua halaman | |
| 2026-11-24 | C3 | Tambah `prisma/migrations/20261124000000_init` dan `migration_lock.toml` (dibuat oleh `scripts/schema-to-migration.py` dengan konvensi nama Prisma; diterapkan ke Postgres 16 dan 55 tes lulus) | Migrasi belum ada, tabel sebelumnya dibuat dengan konverter uji | CI menjalankan `db:check` (`migrate diff --exit-code`) untuk membuktikan migrasi sinkron dengan skema |
| 2026-11-24 | C8 | `ci.yml`: `migrate deploy` (bukan `db push`), pengecekan sinkron migrasi, unggah cakupan dan laporan Playwright, concurrency, audit dependensi (tidak memblokir) | Pipeline sesuai alur produksi | |
| 2026-11-24 | C7 | Tambah `vercel.json` (build `vercel-build`, region `sin1`, cron harian), `DIRECT_URL` dan `SHADOW_DATABASE_URL` di `prisma.config.ts`, `docs/deployment.md`; cron menerima GET dan `Authorization: Bearer`; seed membaca `SEED_ADMIN_PASSWORD` dan `SEED_DEMO_PASSWORD` | Persiapan deploy Vercel + Neon | Deploy sendiri dilakukan oleh pemegang akun |
| 2026-11-24 | C1 | Kode dibagi per pemilik: `src/api/routes.ts` menjadi `src/api/routes/<concept>.ts`, `src/syncs/requests.ts` menjadi `src/syncs/requests/<bagian>.ts`, `concepts.test.ts` menjadi tes per concept, kamus Inggris per orang; tambah `.github/CODEOWNERS` dan `docs/pembagian-tugas.md` | Lima anggota perlu push tanpa konflik | Perilaku tidak berubah (55 tes: 42 lulus, 13 butuh DATABASE_URL_TEST) |
| 2026-11-26 | C1 | Tambah pembayaran QRIS simulasi (`QRIS_SIM`), `Order.paymentStatus` dengan `reportPayment` dan `confirmPayment`, concept baru Notification (lonceng dalam aplikasi), sync S33 sampai S37, route 58 sampai 62, tabel `Notification`, migrasi `20261125000000_payment_notifications` | Pembeli tidak melihat petunjuk pembayaran dan tidak ada pemberitahuan | Pembayaran tetap simulasi (tanpa gateway); B4, B5, B7, deck diperbarui; gambar ERD (jpg/png) belum digambar ulang |
| 2026-11-26 | C1 | Tanda merah di navigasi: angka kejadian pesanan yang belum dilihat pada tautan Pesanan (pembeli: diterima, siap diambil, pembayaran dikonfirmasi, dibatalkan) dan tautan Dashboard serta tab Pesanan masuk (penjual: pesanan masuk, pembayaran dilaporkan, diterima, dibatalkan). Hilang saat halaman Pesanan atau tab dibuka | Pesanan masuk dan barang siap tidak terlihat tanpa membuka lonceng | Memakai data notifikasi yang sama (`src/lib/notif-store.ts`), tanpa route baru |
| 2026-12-10 | C4 | Verifikasi penjual memakai unggah foto KTP: tabel `VerificationDocument`, aksi `uploadDocument`, `document`, `removeBySeller`, sync S38, route 63; daftar admin menampilkan gambar, nama, email, dan filter email | Revisi: bukti berupa tautan tidak bisa diperiksa di aplikasi | Foto KTP disimpan di Postgres, hanya admin dan pemilik; ikut terhapus saat akun dihapus |
| 2026-12-10 | C1 | `Order.accept` untuk non-COD mensyaratkan pembayaran CONFIRMED; COD tidak menampilkan status konfirmasi | Revisi: penjual bisa menerima pesanan yang belum dibayar | Perbarui B4 `accept` |
| 2026-12-10 | C4 | Kategori menjadi 9 (migrasi `20261210000000_ktp_categories`), diurutkan abjad dengan Lainnya terakhir, diterjemahkan | Revisi: kategori kurang lengkap | `Buku` menjadi `Buku & Alat Tulis`; relasi produk tetap |
| 2026-12-10 | C6 | Kartu verifikasi di admin, area unggah KTP, langkah status pesanan, tabel penjual menjadi kartu di ponsel | Revisi tampilan; di ponsel tombol aksi tabel pesanan terpotong | Lighthouse belum diukur ulang |
| 2026-12-10 | C2/C4/C5 | Backend Go disamakan: syarat pembayaran di `accept`, unggah foto KTP (multipart, tersimpan di PostgreSQL termasuk status verifikasi), `GET /api/v1/verifications/documents/{id}`, filter email, 9 kategori, migrasi goose `202612100001` | Revisi sebelumnya baru diterapkan di Next.js | |
