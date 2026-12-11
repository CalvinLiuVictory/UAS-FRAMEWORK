# Panduan deployment (C7): Vercel + Neon

Target: aplikasi publik di Vercel dengan PostgreSQL di Neon (Supabase juga bisa, lihat bagian akhir). Semua langkah dilakukan oleh anggota tim yang memegang akun. Perkiraan waktu: 20 sampai 30 menit.

## 0. Prasyarat

- Repo di GitHub (folder `beli-o-app` menjadi akar repo, atau atur *Root Directory* di Vercel).
- Folder `prisma/migrations` ikut di-commit (sudah ada: `20261124000000_init`).
- Akun Vercel dan Neon (paket gratis cukup).

## 1. Basis data di Neon

1. Buat project baru. **Region: Singapore (`ap-southeast-1`)** agar dekat dengan pengguna di Indonesia dan dengan fungsi Vercel `sin1` (diatur di `vercel.json`).
2. Di *Connection Details* ambil dua URL:
   - **Pooled** (host berisi `-pooler`): untuk `DATABASE_URL` (dipakai aplikasi).
   - **Direct** (tanpa `-pooler`): untuk `DIRECT_URL` (dipakai `prisma migrate`).
3. Pastikan keduanya berakhiran `?sslmode=require`.

## 2. Proyek di Vercel

1. *Add New → Project*, impor repo GitHub. Framework terdeteksi Next.js. `vercel.json` sudah mengatur:
   - build: `npm run vercel-build` = `prisma generate && prisma migrate deploy && next build` (migrasi berjalan otomatis setiap deploy),
   - region `sin1`,
   - cron harian `/api/cron/expire-promotions` (01.00 WIB) untuk mengakhiri promosi kedaluwarsa.
2. Isi *Environment Variables* (Production dan Preview):

| Nama | Nilai | Catatan |
|---|---|---|
| `DATABASE_URL` | URL pooled Neon | dipakai aplikasi saat berjalan |
| `DIRECT_URL` | URL direct Neon | dipakai migrasi saat build |
| `AUTH_SECRET` | string acak panjang (`openssl rand -base64 32`) | wajib, tanpa ini login gagal |
| `AUTH_TRUST_HOST` | `true` | |
| `APP_URL` | `https://<nama-proyek>.vercel.app` | dipakai untuk tautan verifikasi email |
| `CRON_SECRET` | string acak | Vercel Cron mengirimnya sebagai `Authorization: Bearer ...` |

3. *Deploy*. Bila build gagal pada `prisma migrate deploy`, cek bahwa `DIRECT_URL` benar dan memakai host tanpa `-pooler`.

## 3. Mengisi data awal (sekali)

Jalankan dari komputer Anda, mengarah ke basis data Neon (jangan commit URL-nya):

```bash
DIRECT_URL="<url direct>" DATABASE_URL="<url direct>" \
SEED_ADMIN_PASSWORD="<kata sandi admin yang kuat>" SEED_DEMO_PASSWORD="<kata sandi demo>" \
npm run db:seed
```

Seed membuat komunitas demo, titik serah terima, kategori, admin, dua penjual, satu pembeli, dan beberapa produk. Pada situs publik, **selalu** isi `SEED_ADMIN_PASSWORD` dan `SEED_DEMO_PASSWORD` agar tidak memakai kata sandi bawaan (`admin12345`, `demo12345`). Seed aman dijalankan ulang (dilewati bila komunitas demo sudah ada).

## 4. Verifikasi setelah deploy

- [ ] `https://<url>/api/health` menjawab `{"status":"ok"}`.
- [ ] Beranda memuat produk, katalog bisa dicari.
- [ ] Masuk sebagai pembeli demo, tambah ke keranjang, checkout, lalu masuk sebagai penjual dan terima pesanan.
- [ ] Masuk sebagai admin, buka laporan.
- [ ] Cron: *Vercel → Project → Settings → Cron Jobs* menampilkan `/api/cron/expire-promotions`. Uji manual: `curl -H "Authorization: Bearer $CRON_SECRET" https://<url>/api/cron/expire-promotions` menjawab `{"expired":N}`.
- [ ] Jalankan Lighthouse (mode seluler, jendela Incognito) pada halaman publik dan simpan hasilnya di `docs/lighthouse/skor-deploy.md`.
- [ ] Tempel URL produksi di README (bagian atas).

## 5. Email verifikasi

`src/lib/mailer.ts` belum mengirim email sungguhan: tautan verifikasi dicetak ke log server. Di Vercel, buka *Project → Logs* dan cari `[verifikasi]` untuk mengambil tautan pendaftar baru. Akun hasil seed sudah terverifikasi. Bila mata kuliah mengizinkan layanan email (Resend, SMTP), ganti isi `sendVerificationEmail` dan tambahkan kuncinya sebagai variabel lingkungan.

## 6. Pembaruan skema berikutnya

1. Ubah `prisma/schema.prisma`.
2. Di komputer dengan Postgres lokal: `npx prisma migrate dev --name <deskripsi>` dan commit folder migrasi baru.
3. Push. Vercel menjalankan `prisma migrate deploy` saat build. CI (`npm run db:check`) gagal bila skema dan migrasi tidak sinkron.

Jangan mengedit migrasi yang sudah diterapkan di produksi. Buat migrasi baru.

## 7. Rollback dan masalah umum

- **Rollback aplikasi:** *Vercel → Deployments → Promote to Production* pada deploy sebelumnya. Migrasi tidak ikut mundur, jadi buat migrasi perbaikan ke depan.
- **"Terjadi kesalahan pada server" di semua halaman:** hampir selalu basis data tak terjangkau atau tabel belum ada. Cek *Logs*, cek `DATABASE_URL`, dan pastikan build menjalankan `prisma migrate deploy`.
- **Login gagal tanpa pesan jelas:** `AUTH_SECRET` belum diisi.
- **Terlalu banyak koneksi (Neon gratis):** pakai URL pooled untuk `DATABASE_URL`.
- **Skor Lighthouse rendah:** ukur URL produksi (bukan `npm run dev`), Incognito, 2 sampai 3 kali.

## Alternatif: Supabase

Buat project di region Singapore. Untuk `DATABASE_URL` pakai *Transaction pooler* (port 6543, tambahkan `?pgbouncer=true`) dan untuk `DIRECT_URL` pakai *Direct connection* (port 5432). Langkah lainnya sama. Auth.js dan data pengguna tetap di basis data aplikasi (bukan Supabase Auth).
