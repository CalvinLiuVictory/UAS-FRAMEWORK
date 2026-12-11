# Beli-O

Marketplace komunitas kampus. Next.js (App Router) + TypeScript, PostgreSQL + Prisma, Zod, Vitest, Playwright.

## Pembagian kerja

Kode dibagi menjadi 5 bagian dengan pemilik tunggal per berkas. Baca `docs/pembagian-tugas.md` (tabel bagian, peta berkas, alur git, definition of done) dan `.github/CODEOWNERS`.

## Mulai

```bash
cp .env.example .env      # isi DATABASE_URL dan AUTH_SECRET
npm install
npx prisma migrate deploy  # terapkan prisma/migrations (tabel dibuat)
npm run db:seed            # data demo (opsional)
npm run dev
```

## Perintah

| Perintah | Fungsi |
|---|---|
| `npm run lint` | ESLint, termasuk aturan: concept tidak boleh mengimpor concept lain |
| `npm run typecheck` | TypeScript |
| `npm run test:cov` | Vitest dengan coverage (ambang 60% untuk M3, naikkan ke 80% untuk M6) |
| `npm run e2e` | Playwright |

## Struktur

`src/concepts/<nama>` (satu folder per concept), `src/syncs` (satu sync satu fungsi), `src/app` (halaman dan route handler), `src/lib`, `prisma/`.

## Basis data

```bash
npx prisma generate            # buat klien ke src/generated/prisma (juga jalan di postinstall)
npx prisma migrate dev --name <deskripsi>   # hanya saat mengubah schema.prisma; commit folder migrasi baru
```

Aplikasi memakai Prisma 7 dengan adaptor `pg`. Penyimpanan Prisma ada di `src/persistence/prisma.ts`; `src/lib/db.ts` menyediakan `getApp()` (baca) dan `inTransaction(fn)` (tulis atomik untuk S11 sampai S13).

Tes penyimpanan Prisma butuh Postgres kosong dan **mengosongkan semua tabelnya**. Isi `DATABASE_URL_TEST` (basis data terpisah) lalu jalankan `npm test`. Tanpa variabel itu, tes tersebut dilewati.

## Status

- **Concept (10) dan sync (37, S33 sampai S37 untuk notifikasi pesanan dan pembayaran; termasuk S30 `sellerStats`, S31 dan S32 untuk ulasan dan balasan penjual):** selesai, lihat `src/concepts` dan `src/syncs` (cascade di `cascades.ts`, sync permintaan di `requests.ts`, perakitan di `app.ts`).
- **Penyimpanan:** memori (untuk tes cepat) dan Prisma. Skenario sync yang sama lolos di keduanya (47 tes), termasuk rollback transaksi, dijalankan pada PostgreSQL 16 sungguhan.
- **API (57 baris di `docs/api-table.md`):** `src/api/routes.ts` berisi definisi rute (Zod, peran, pemanggilan sync atau aksi concept), `src/api/core.ts` berisi pembungkus (validasi 400, 401/403, pemetaan error, batas laju 429), dan `src/app/api/**/route.ts` hanya 3 baris per berkas. Login memakai Auth.js (Credentials) yang membungkus `Authentication.login`; token sesi concept disimpan di JWT. Pesanan dan pembatalan berjalan dalam transaksi.
- **Tes API:** 5 tes (perjalanan B9 lewat 47 rute, validasi, peran, batas laju). Sudah dicoba juga pada server `next start` sungguhan dengan Postgres: register, verifikasi, login Auth.js, baca keranjang dan preferensi, hapus akun.
- **UI:** 14 halaman sesuai wireframe (Login, Register, Home, Catalog, Product Detail, Cart, Checkout, My Orders, Privacy Settings, Seller Dashboard, Product Form, My Promotions, Admin Reports, Verification and Moderation). Gaya di `src/app/globals.css` mengikuti `docs/style-guide.md`. Tiap halaman punya keadaan loading, kosong, dan error. Menu berubah menurut peran, dan halaman dijaga di server (`requireRole`). Tangkapan layar di `docs/ui-screenshots/`.
- **Kualitas UI:** axe-core tanpa pelanggaran WCAG A dan AA pada 20 tampilan; Lighthouse Home 99/100, Catalog 98/98, Login 99/100 (performa/aksesibilitas, lihat `docs/lighthouse/skor.md`); 5 tes Playwright lolos.
- **Data demo:** `npm run db:seed` membuat komunitas "Kampus Demo", titik temu, 8 produk, dan akun: `admin@belio.test` / `admin12345`; `bima@kampus.ac.id` (pembeli), `sari@kampus.ac.id` (penjual terverifikasi), `andi@gmail.com` (penjual) dengan password `demo12345`. Jangan dipakai di produksi.
- **Terakhir dijalankan (24 Nov 2026, build produksi, Postgres 16 dari migrasi):** 55 tes unit/integrasi lulus (termasuk tes penyimpanan Prisma), 5 tes Playwright lulus (termasuk axe pada halaman publik), `eslint` 0 error.
- **Catatan kualitas:** angka axe dan Lighthouse di atas diukur sebelum penyegaran tampilan, tema gelap, dan dua bahasa. Ukur ulang sebelum dilaporkan, dan jalankan ulang tes Playwright.
- **Fitur tambahan UI:** bintang rating yang bisa diklik, dashboard penjual dengan penghasilan dan rating, menu avatar dan halaman `/account` (edit nama, ubah password), dua bahasa (ID/EN), tema terang/gelap, dan tata letak ponsel (bilah tab bawah).
- **Lighthouse (build produksi, seluler, 15 halaman, lihat `docs/lighthouse/skor.md`):** performa 93ÔÇô100 dan aksesibilitas 98ÔÇô100 pada semua halaman. Jangan ukur pada `npm run dev` (skor performa jauh lebih rendah) atau pada halaman yang dialihkan ke login.
- **Skema berubah:** `Review.reply` dan `repliedAt` ditambahkan. Folder `prisma/migrations` sudah memuatnya. Jalankan `npx prisma migrate deploy` setelah mengganti kode.
- **Belum ada:** pengukuran Lighthouse pada aplikasi yang sudah di-deploy, prototipe Figma Part D.
- **Variabel lingkungan:** `DATABASE_URL`, `AUTH_SECRET`, `APP_URL`, `CRON_SECRET` (lihat `.env.example`). Email verifikasi sementara dicetak ke log server (`src/lib/mailer.ts`).
- **Migrasi:** `prisma/migrations/20261124000000_init` dibuat dengan `scripts/schema-to-migration.py` (engine Prisma tidak bisa diunduh di lingkungan pembuat) dan diuji terhadap Postgres 16. Bila `npm run db:check` atau CI melaporkan selisih dengan `schema.prisma`, hapus folder `prisma/migrations` dan jalankan `npx prisma migrate dev --name init` di komputer Anda, lalu commit hasilnya.
- **CI:** `.github/workflows/ci.yml` (lint, tipe, tes dengan cakupan, `db:check`, build, e2e Playwright dengan axe, audit). Belum pernah dijalankan di GitHub.
- **Deployment:** lihat `docs/deployment.md` (Vercel + Neon, `vercel.json` sudah disiapkan). URL produksi: _belum ada_.
- **Penyimpangan kecil dari B4:** `listSearchFilter` memakai satu objek argumen; `Authentication.createAdmin` ditambahkan untuk seed dan tes (bukan aksi B4); `Order.quote` bersifat async.

## Menjalankan dengan Docker

```bash
docker compose up --build            # aplikasi di http://localhost:3000, Postgres 16 di port 5432
docker compose exec app npm run db:seed   # data demo (sekali saja)
```

## Variabel lingkungan

Salin `.env.example` ke `.env`. Variabel yang dipakai: `DATABASE_URL`, `AUTH_SECRET`, `APP_URL`, `CRON_SECRET`, opsional `DIRECT_URL`, `SEED_ADMIN_PASSWORD`, `SEED_DEMO_PASSWORD`, dan `BLOB_READ_WRITE_TOKEN` (unggah gambar produk, store Vercel Blob dengan akses Public).

## Menjalankan tes

```bash
npm run typecheck && npm run lint
npm run test:cov    # tes unit dan integrasi dengan cakupan
npm run e2e         # Playwright (butuh server berjalan dan data seed)
```

## Dokumen

Semua dokumen ada di `docs/`: `api-table.md`, `permission-table.md`, `architecture.md`, `style-guide.md`, `test-plan.md`, `deployment.md`, `design-change-log.md`, `weekly.md`, `ai-log.md`, `openapi.json`, `erd.md`, `lighthouse/skor.md`, `usability/`, `ai-use-report.md`, dan `persetujuan-dosen.md`.

## Ringkasan cakupan tes

_Tempel keluaran `npm run test:cov` dan `go tool cover -func=cover.out | tail -1` terbaru di sini sebelum pengumpulan (C8)._

## Tautan dan tim

- URL aplikasi: https://beli-o.vercel.app
- URL API: https://beli-o.vercel.app/api (saat ini satu deployment dengan frontend; akan menjadi URL layanan Go setelah migrasi)
- Health check: `/api/health`
- Anggota dan peran: lihat `pembagian-tugas.md`
