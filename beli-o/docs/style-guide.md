# Panduan Gaya Visual (C6)

Panduan singkat agar tampilan konsisten. Wireframe B8.3 sengaja abu-abu tanpa branding. Panduan ini dipakai mulai tahap desain visual (Minggu 5). Nilai di bawah adalah usulan, dan semua pasangan warna teks sudah dipilih untuk kontras minimal 4,5:1 untuk teks biasa.

## Warna

| Token | Nilai | Pemakaian |
|---|---|---|
| `--bg` | `#EEF1F8` | Latar halaman |
| `--surface` | `#FFFFFF` | Kartu, formulir |
| `--ink` | `#101B3B` | Teks utama (kontras tinggi di atas `--bg` dan `--surface`) |
| `--muted` | `#56608A` | Teks sekunder (kontras di atas `--bg` sekitar 5:1, periksa lagi di Lighthouse) |
| `--line` | `#D3DAEE` | Garis dan batas |
| `--primary` | `#2D4BFF` | Tombol utama, tautan, fokus. Teks di atasnya putih |
| `--accent` | `#FFC61A` | Label Promosi dan sorotan. Teks di atasnya `--ink` |
| `--danger` | `#C21F2F` | Error dan penolakan |
| `--success` | `#1B7A3E` | Berhasil, Terverifikasi |

Status tidak pernah disampaikan hanya lewat warna. Selalu ada teks atau ikon berlabel (misal "Terverifikasi", "Promosi", "Stok habis").

## Tema gelap dan warna tambahan

Tema gelap dipilih lewat tombol bulan/matahari di header (cookie `theme`), atau mengikuti sistem bila belum dipilih. Token gelap: `--bg #0A0F2E`, `--surface #131A40`, `--ink #E8EBFF`, `--muted #A9B2D8`, `--link #9FB1FF`. Warna tambahan: coral `#FF5D73`, mint `#12B886`, violet `#7048E8`, navy `#0D1640`. Kartu statistik penjual memakai gradasi hijau, biru, oranye, dan merah dengan teks putih. Warna placeholder produk diturunkan dari judul (hue), dan versi gelapnya lebih redup. Pasangan teks tetap dijaga kontras minimal 4,5:1 (perlu diukur ulang dengan axe pada tema gelap).

## Bahasa

Kunci terjemahan = teks Indonesia (`src/lib/en/*.ts`). Teks tanpa padanan jatuh kembali ke Indonesia. `<html lang>` mengikuti pilihan. Data pengguna (nama produk, deskripsi) tidak diterjemahkan.

## Tipografi

- Judul: Bricolage Grotesque 800. Isi: Figtree 400 dan 600. Cadangan: sistem sans-serif.
- Skala: 14, 16 (isi), 20, 24, 32, 48 px. Tinggi baris isi 1,5.
- Ukuran isi minimum 16 px di seluler.

## Jarak dan bentuk

- Kelipatan 4 px: 4, 8, 12, 16, 24, 32, 48.
- Radius: 12 px (kartu dan input), 999 px (pil dan badge).
- Lebar konten maksimum 1200 px. Satu kolom di bawah 700 px, dua sampai empat kolom di atasnya.

## Komponen

| Komponen | Aturan |
|---|---|
| Tombol | Utama (`--primary`), sekunder (garis), bahaya (`--danger`). Tinggi minimal 44 px, indikator fokus 3 px |
| Input | Selalu punya `<label>` terlihat, pesan error di bawah input dan terhubung lewat `aria-describedby` |
| Kartu produk | Gambar, judul, harga Rupiah, badge Promosi dan Terverifikasi |
| Badge | Promosi (`--accent`), Terverifikasi (`--success`), Komunitas |
| Tabel dan daftar | Pencarian atau filter dan paginasi pada daftar produk |
| Status data | Setiap tampilan data punya keadaan loading (skeleton), kosong (pesan dan tindakan), dan error (pesan dan tombol coba lagi) |
| Navigasi | Sama di semua halaman. Menu berubah menurut peran |

## Aksesibilitas dasar (C6)

- HTML semantik: `header`, `nav`, `main`, `h1` satu per halaman, urutan judul berjenjang.
- Semua input berlabel, gambar punya `alt`, kontras teks minimal 4,5:1.
- Seluruh alur dapat dipakai dengan keyboard: urutan tab logis, fokus terlihat, tidak ada jebakan fokus.
- Target Lighthouse: aksesibilitas minimal 90 dan performa minimal 80 pada halaman Home dan halaman utama tiap fitur. Tangkapan layar laporan disimpan di `docs/lighthouse/`.

## Daftar halaman Lighthouse

Home, Catalog, Cart atau Checkout (F1), Privacy Settings (F2), My Promotions (F3), Seller Dashboard atau Verification and Moderation (F4).
