# Skor Lighthouse (C6)

Diukur pada build produksi (`next start`) dengan Lighthouse (CLI), mode seluler bawaan (throttling simulasi), 23 November 2026, setelah penyegaran tampilan, tema, dua bahasa, dan font self-host. Halaman berperan diukur dengan cookie sesi (pembeli, penjual, admin demo). Skor dari satu kali jalan, bervariasi beberapa poin antar-jalan.

| Halaman | Peran | Performa | Aksesibilitas | Best practices | SEO | LCP | TBT | CLS |
|---|---|---|---|---|---|---|---|---|
| `/` | - | 99 | 100 | 100 | 100 | 0.7 s | 150 ms | 0 |
| `/catalog` | - | 96 | 100 | 100 | 100 | 2.4 s | 160 ms | 0 |
| `/products/[id]` | - | 95 | 100 | 100 | 100 | 2.4 s | 140 ms | 0.071 |
| `/login` | - | 98 | 100 | 100 | 100 | 0.6 s | 170 ms | 0 |
| `/register` | - | 100 | 100 | 100 | 100 | 0.6 s | 80 ms | 0 |
| `/cart` | buyer | 98 | 98 | 100 | 100 | 2.1 s | 80 ms | 0 |
| `/checkout` | buyer | 98 | 100 | 96 | 100 | 0.6 s | 150 ms | 0.053 |
| `/orders` | buyer | 99 | 100 | 100 | 100 | 0.6 s | 100 ms | 0 |
| `/settings` | buyer | 98 | 100 | 100 | 100 | 0.6 s | 130 ms | 0.057 |
| `/account` | buyer | 100 | 100 | 100 | 100 | 0.6 s | 60 ms | 0 |
| `/seller` | seller | 99 | 100 | 100 | 100 | 0.8 s | 70 ms | 0.06 |
| `/seller/products/new` | seller | 100 | 100 | 100 | 100 | 0.8 s | 50 ms | 0.046 |
| `/seller/promotions` | seller | 93 | 100 | 100 | 100 | 0.6 s | 330 ms | 0.012 |
| `/admin` | admin | 96 | 100 | 100 | 100 | 2.5 s | 80 ms | 0.062 |
| `/admin/verifications` | admin | 97 | 100 | 100 | 100 | 0.7 s | 150 ms | 0.073 |

Target: performa ≥ 80 dan aksesibilitas ≥ 90 pada semua halaman utama. Semua halaman terpenuhi.

## Perubahan yang menaikkan skor

- Font Bricolage Grotesque dan Figtree di-self-host lewat `next/font/local` (tanpa permintaan ke Google Fonts yang memblokir render, dengan fallback berukuran sama sehingga tidak menggeser tata letak).
- Bagian di bawah konten yang dimuat lewat API (ulasan, slot promosi, tab penjual) baru ditampilkan setelah bagian atasnya selesai dimuat, untuk mencegah layout shift.
- Tautan Keranjang dan Masuk punya teks yang terbaca pembaca layar di semua lebar layar; ada favicon (sebelumnya 404 di konsol).
- Latar `background-attachment: fixed` dihapus.

## Cara mengukur yang benar

1. Jalankan `npm run build` lalu `npm start` (bukan `npm run dev`; mode dev tidak diminimalkan dan memakai HMR sehingga performa 60–80 an).
2. Buka jendela Incognito (ekstensi Chrome ikut diukur dan menurunkan skor), tutup tab lain.
3. Ukur halaman publik yang tidak dialihkan (`/`, `/catalog`). Halaman penjual dan admin dialihkan ke Login bila belum masuk, sehingga yang terukur adalah halaman Login.
4. Laptop yang sedang sibuk atau mode hemat daya menurunkan skor, jadi jalankan 2–3 kali dan ambil median.

Pemeriksaan tambahan: axe-core pada tampilan pada tema terang (sebelum penyegaran) tanpa pelanggaran. Ukur ulang untuk tema gelap dan bahasa Inggris.
