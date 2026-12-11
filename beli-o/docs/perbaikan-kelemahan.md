# Perbaikan kelemahan (10 poin)

| # | Kelemahan | Status | Perubahan / alasan |
|---|---|---|---|
| 1 | Belum sesuai Part C (API Go) | **Belum selesai** | Lihat bagian "Peta jalan migrasi Go" di bawah. Ini pekerjaan berminggu-minggu, tidak ditutup di perbaikan ini. |
| 2 | Tidak ada middleware | Selesai | `src/middleware.ts` + `src/lib/security.ts`: halaman terlindung tanpa cookie sesi langsung ke `/login?next=`. `requireRole` tetap menjadi lapisan kedua (cek peran dan keabsahan sesi). |
| 3 | Dua sistem sesi | Sudah aman, dijelaskan | JWT Auth.js saja tidak memberi akses: tiap halaman (`getViewer`) dan tiap API (`handle`) memanggil `authentication.getUser(token)`, jadi sesi yang dicabut atau kedaluwarsa langsung ditolak. Cookie lama hanya sisa sampai kedaluwarsa. Rencana akhir: satu sesi server-side di Go. |
| 4 | Pembayaran simulasi | Dijelaskan | Memang sengaja simulasi (lihat bagian pembayaran). Tidak ada gateway yang ditambahkan. |
| 5 | Polling notifikasi | Sebagian | Polling sudah berhenti saat tab tersembunyi. Sekarang jeda memanjang 30 -> 120 dtk bila tidak ada perubahan dan memuat ulang segera saat tab aktif lagi. SSE/WebSocket belum (tidak cocok dengan fungsi serverless Vercel Hobby). |
| 6 | Keamanan | Selesai | CSP ber-nonce (tanpa `unsafe-inline` untuk skrip) lewat middleware; rate limit pada login Auth.js (10/menit per IP dan per email) dan upload (20/menit); pembatas laju diekstrak ke `src/lib/rate-limit.ts`. Tipe dan ukuran upload sudah dibatasi sebelumnya. |
| 7 | i18n berkunci teks | Sebagian | Tes `i18n-coverage.test.ts` gagal bila ada `t("...")` tanpa padanan Inggris atau kunci ganda berbeda. Kunci stabil kini didukung lewat `src/lib/keys.ts` (`t("cart.clear")`) dan dicontohkan di 3 string keranjang; tes menjaga format, placeholder, dan kunci yatim. Sisa string masih berkunci teks Indonesia; migrasi bisa dilakukan per halaman. "Keranjang kosong" sengaja belum dipindah karena juga dipakai sebagai pesan galat server. |
| 8 | Semua halaman dinamis | Sebagian | Layout membaca cookie bahasa/tema sehingga HTML tetap dinamis. `/api/categories` diberi `Cache-Control` publik (s-maxage 60 dtk). Endpoint lain tidak di-cache: `/api/handover-points` khusus pembeli (per komunitas) dan data lain bergantung pada sesi. |
| 9 | Kualitas kode kecil | Selesai | `<img>` diganti `next/image` lewat `SafeImage` (dioptimalkan untuk lokal dan Vercel Blob), cast tipe `rating` dihapus, `mailer.ts` mengirim lewat Resend bila `RESEND_API_KEY` dan `MAIL_FROM` diisi (selain itu tetap dicetak ke log). |
| 10 | Pengujian | Selesai | Tes unit baru (security, rate-limit, i18n), e2e middleware+CSP, dan `tests/e2e/admin.spec.ts` (akses ditolak untuk non-admin, persetujuan verifikasi, penurunan produk wajib beralasan, pembuatan komunitas, pengaturan slot promosi, axe). Langkah yang bergantung pada data seed dilewati bila sudah pernah dijalankan pada basis data yang sama. |

## Pembayaran (poin 4)
Metode COD, TRANSFER_SIM, dan QRIS_SIM hanya simulasi: QR berisi data pesanan, penjual mengonfirmasi manual (UNPAID -> REPORTED -> CONFIRMED). Untuk produksi: tambahkan penyedia (Midtrans/Xendit) dengan transaksi sandbox, simpan `providerRef`, dan ubah status hanya lewat webhook yang diverifikasi tanda tangannya.

## Peta jalan migrasi Go (poin 1)
Sudah: fondasi di `backend/` dan 9 concept di memori (termasuk product dan order, tes klausa, cakupan 100%). chi, pgx, sqlc, goose, argon2id belum dipakai karena modul pihak ketiga tidak bisa diunduh di sandbox.
Berikutnya, berurutan:
1. Adapter pgx/sqlc untuk semua concept.
2. (Selesai, di memori) Sync S01..S37 di `internal/syncs`, 12 tes skenario.
3. Endpoint REST (>= 25) dengan sesi server-side, otorisasi peran, rate limit.
4. Mengubah `src/lib/client-api.ts` agar menunjuk ke API Go (`NEXT_PUBLIC_API_URL`), lalu menghapus `src/app/api/**` dan Prisma dari frontend.
5. Deploy API (Fly.io/Railway/Render) dan CI integrasi.

## Yang belum diverifikasi
`next build`, tsc, ESLint (0 error), 117 tes Vitest, dan 11 tes Playwright (termasuk axe) lulus di sandbox dengan Postgres 16 lokal. Tidak diuji: deploy Vercel, pengiriman email Resend sungguhan, tampilan dengan gambar Vercel Blob asli.
