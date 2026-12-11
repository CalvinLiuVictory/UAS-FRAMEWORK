# Pembagian kerja dan alur push (5 bagian)

Aplikasi dibagi menjadi **5 bagian**, mengikuti pembagian concept di B3 dan B4, ditambah **satu area platform per orang** (tabel di bawah). Setiap berkas milik tepat satu orang (lihat `.github/CODEOWNERS`), sehingga lima orang bisa bekerja dan push bersamaan tanpa saling menimpa. Pembagian ini usulan awal dan bisa diubah, selama CODEOWNERS dan tabel di bawah ikut diperbarui.

## 1. Tabel bagian

| Bagian | Pemilik | Concept dan tabel | Route (nomor di api-table) | Sync permintaan | Halaman UI |
|---|---|---|---|---|---|
| 1 | **Daud** | Order: `Order`, `OrderItem`, `HandoverPoint` | 20–30, 49, 55 | S8, S9, S10, S29, S30 | `/checkout`, `/orders`, `/admin` (laporan) |
| 2 | **Yeri** | Product: `Product`, `Category`, `ProductCategory` | 6–14 | S3, S4, S5, S15, S19 | `/` (beranda), `/catalog`, `/products/[id]`, `/seller` (dashboard), `/seller/products/*` |
| 3 | **Wenzel** | Cart (`Cart`, `CartItem`), Review (`Review`), Community (`Community`, `CommunityDomain`, `Membership`) | 15–19, 31–33, 56, 57, 46–48 | S6, S7, S14, S31, S32 | `/cart`, bintang rating (`stars.tsx`), tab ulasan penjual |
| 4 | **Edgard** | Promotion (`Promotion`, `PromotionSetting`), Preference (`Preference`) | 34–40, 50, 51 | S16, S21, S22 | `/seller/promotions`, `/settings` (preferensi dan privasi), rekomendasi di beranda |
| 5 | **Calvin** | SellerVerification, Authentication (`User`, `Session`), inti sync, CI, deployment | 1, 2, 5, 41–45, 52–54 | S17, S18, S23 | `/login`, `/register`, `/account`, `/admin/verifications`, menu akun |

**Platform dibagi rata** (semua boleh mengusulkan lewat PR; pemilik area meninjau):

| Pemilik | Area platform | Berkas |
|---|---|---|
| Daud | Database | `prisma/` (skema, migrasi, seed), `src/persistence/`, `src/lib/db.ts`, `table.ts`, `scripts/`, `prisma.config.ts`, `npm run db:check` |
| Yeri | Tampilan bersama dan kualitas UI | `globals.css`, `ui.tsx`, `nav.tsx`, `icons.tsx`, style-guide, Lighthouse dan axe |
| Wenzel | Pengujian | `routes.test.ts`, `tests/` (e2e dan unit), test-plan, AI log |
| Edgard | i18n dan tema | `i18n*.ts`, `en.ts`, `en/common.ts`, `en/index.ts`, `prefs.tsx`, `layout.tsx` |
| Calvin | Inti API dan sync, CI, deployment, dokumen | `api/core.ts`, `runtime.ts`, `routes/_shared.ts`, `routes/index.ts`, `syncs/` (engine, cascade), `.github/`, `vercel.json`, `docs/` |

Berkas yang menyentuh banyak concept (misalnya `cascades.ts`) butuh persetujuan Calvin dan pemilik concept terkait.

## 2. Peta berkas

Setiap concept berdiri sendiri. Untuk bagian milik Anda, ubah hanya berkas berikut:

| Jenis | Lokasi | Catatan |
|---|---|---|
| Concept dan tesnya | `src/concepts/<concept>/index.ts`, `<concept>.test.ts` | Tidak boleh mengimpor concept lain (dijaga lint) |
| Route API | `src/api/routes/<concept>.ts` (satu berkas per concept, digabung di `index.ts`) | Tambah route di berkas Anda saja. Nomor mengikuti `docs/api-table.md` |
| Berkas route Next | `src/app/api/**/route.ts` | Tiga baris per berkas, hanya memanggil `route(R.x)` |
| Sync permintaan | `src/syncs/requests/<bagian>.ts`: `order.ts` (Daud), `product.ts` (Yeri), `cartReview.ts` (Wenzel), `promoPref.ts` (Edgard), `authVerification.ts` (Calvin) | Satu fungsi satu sync |
| Cascade | `src/syncs/cascades.ts` | Berkas bersama: perubahan dengan persetujuan Calvin **dan** pemilik concept yang terlibat |
| Halaman | `src/app/<halaman>/page.tsx` dan `view.tsx` | Sesuai kolom Halaman UI |
| Terjemahan | `src/lib/en/<nama>.ts` | Satu berkas kamus Inggris per orang. Teks yang dipakai banyak bagian ada di `common.ts` |

## 3. Berkas yang sering berbenturan (aturan khusus)

| Berkas | Aturan |
|---|---|
| `prisma/schema.prisma` | Ubah hanya model milik Anda, lalu `npx prisma migrate dev --name <deskripsi>`. Satu PR satu migrasi. Bila dua PR membuat migrasi, yang kedua melakukan rebase dan membuat ulang migrasinya |
| `prisma/seed.ts` | Tambah data demo di blok milik Anda saja |
| `src/persistence/prisma.ts` | Satu adaptor per tabel. Ubah adaptor tabel Anda saja |
| `src/app/globals.css` | Beri awalan kelas komponen Anda. Warna dan token hanya diubah Calvin |
| `src/components/ui.tsx` | Komponen bersama. Bila butuh komponen baru yang khusus bagian Anda, taruh di folder halaman Anda |
| `src/api/routes.test.ts` | Tes integrasi lintas bagian. Tambah blok `it(...)` baru, jangan ubah milik orang lain |
| `docs/*` | Baris untuk concept Anda di api-table, permission-table, test-plan, dan design-change-log |

## 4. Alur git

1. Repo memiliki cabang `main` (dilindungi: wajib PR dan 1 persetujuan, CI harus hijau).
2. Setiap orang bekerja di cabang bagiannya, lalu membuat cabang pendek dari sana untuk setiap perubahan:
   - `feat/daud-order`, `feat/yeri-product`, `feat/wenzel-cart-review-community`, `feat/edgard-promotion-preference`, `feat/calvin-auth-verification-platform`.
   - Perubahan kecil: `daud/fix-fee-rounding`, `yeri/catalog-sort`, dan seterusnya.
3. Sebelum push, jalankan di folder `beli-o-app`: `npm run lint`, `npm run typecheck`, `npm test`. Bila mengubah skema: `npm run db:check`.
4. Pesan commit: `<bagian>: <ringkasan>` (contoh: `order: tolak pembatalan setelah READY`). Satu perubahan, satu commit.
5. Buat PR ke `main`. CODEOWNERS otomatis meminta peninjauan pemilik berkas. Berkas bersama butuh Calvin.
6. Setelah merge, anggota lain `git pull --rebase origin main`.

Di paket zip, **overlay per bagian** (`bagian-1-daud.zip` dan seterusnya) berisi hanya berkas milik masing-masing dengan jalur lengkap. Cara pakai: ekstrak di akar repo yang sudah berisi `main`, lalu `git add` dan commit di cabang bagian Anda.

## 5. Definition of done per bagian

- [ ] Spesifikasi concept di B4 sama dengan kode (aksi, requires, effects).
- [ ] Tes concept lulus, termasuk kasus requires yang ditolak.
- [ ] Route punya validasi Zod, peran yang benar, dan kode status sesuai api-table.
- [ ] Halaman memiliki state loading, kosong, galat, tidak ada scroll horizontal di 390 px, dan lulus axe pada tema terang dan gelap.
- [ ] Teks baru ada di kamus Inggris bagian Anda.
- [ ] Baris di api-table, permission-table, test-plan, dan change-log diperbarui.
- [ ] Setidaknya satu tes Playwright untuk alur utama bagian Anda.

## 6. Tugas yang masih terbuka per bagian

**Daud (Order, database)**
- Jalankan `npx prisma migrate dev --name init` sekali di komputer sendiri untuk mencocokkan migrasi awal, atau pastikan `npm run db:check` hijau.
- Tes e2e: penjual menerima, menandai siap, pembeli menerima; pembatalan oleh pembeli mengembalikan stok.
- Ukur Lighthouse `/checkout` dan `/orders` (mobile), dan axe pada tema gelap dan bahasa Inggris.
- Periksa angka biaya (ADDRESS_FEE_IDR, SMALL_SELLER_MAX_ORDERS) dan tandai sumbernya di B5.

**Yeri (Product, tampilan bersama)**
- Ukur Lighthouse dan axe untuk semua halaman di URL produksi, tema terang dan gelap.
- Tes e2e: penjual membuat, mengubah, mengarsipkan produk; admin menurunkan produk; filter katalog (komunitas, terverifikasi, harga).
- Gambar produk (saat ini `imageUrl` teks): putuskan unggah berkas atau tetap URL.
- Pastikan LCP katalog dan halaman produk stabil di deployment.

**Wenzel (Cart, Review, Community, pengujian)**
- Kumpulkan dan jalankan semua tes e2e dari anggota lain; tulis `AI_Log/` gabungan dari bagian tiap anggota.
- Tes e2e tambahan: bahasa, tema, tampilan 390 px, menu avatar.
- Tes e2e: klik bintang ke-4 mengirim rating 4; penjual membalas dan balasan tampil di halaman produk; bergabung komunitas lewat email kampus.
- Cek kontras bintang dan blok balasan pada tema gelap dengan axe.
- Lengkapi B6 (catatan concept) untuk Cart, Review, Community.

**Edgard (Promotion, Preference, i18n dan tema)**
- Pastikan semua teks baru dari semua anggota punya terjemahan Inggris (tidak ada teks Indonesia tersisa saat bahasa Inggris).
- Tes e2e: penjual mengajukan promosi, label promosi di katalog, persetujuan rekomendasi (dengan dan tanpa persetujuan), hapus akun.
- Uji cron `/api/cron/expire-promotions` di deployment (GET dengan header Bearer).
- axe pada `/settings` dan `/seller/promotions` di tema gelap dan bahasa Inggris.

**Calvin (SellerVerification, Authentication, inti sync, CI, deployment)**
- Dorong repo ke GitHub, jalankan CI pertama kali dan perbaiki bila ada yang gagal.
- Deployment Vercel dan Neon sesuai `docs/deployment.md`, isi URL produksi di README, ukur Lighthouse pada URL produksi.
- Putuskan layanan email verifikasi (saat ini hanya dicetak ke log).
- Konfirmasi aturan lint "src/app tidak mengimpor Prisma atau concept langsung".
- Koordinasi Part D (Figma).

**Semua anggota**
- Tulis bagian AI log milik Anda di `AI_Log/` (apa yang dibuat dengan bantuan AI, apa yang Anda periksa dan ubah). Pastikan sesuai aturan penggunaan AI mata kuliah.
- Baca kode bagian Anda sampai Anda bisa menjelaskannya sendiri. Sebagian besar kode awal dibuat dengan bantuan AI, dan setiap anggota bertanggung jawab atas bagiannya.
