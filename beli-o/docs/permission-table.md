# Tabel Izin: Peran × Aksi (C3)

Otorisasi diperiksa di server, di route handler atau server action, sebelum sync atau aksi concept dipanggil. Menyembunyikan tombol di UI bukan otorisasi. Sumber: B6 dan sync B5 (kolom Sync).

Peran: **V** = Visitor (belum login), **B** = Buyer, **S** = Seller, **A** = Admin.
Tanda: ✓ boleh, ✗ ditolak (401 bila V, 403 bila sudah login), ✓* boleh hanya untuk data milik sendiri.

| Area | Aksi | V | B | S | A | Sync / aturan |
|---|---|---|---|---|---|---|
| Akun | Register, verifikasi email, login | ✓ | ✓ | ✓ | ✓ | Register hanya membuat BUYER atau SELLER. Login butuh email terverifikasi |
| Akun | Logout | ✗ | ✓ | ✓ | ✓ | Sesi valid |
| Akun | Lihat dan ubah profil (nama), ubah password | ✗ | ✓* | ✓* | ✓* | `Authentication.profile`, `updateProfile`, `changePassword` (butuh password saat ini). Rute 52–54 |
| Akun | Hapus akun sendiri | ✗ | ✓* | ✓* | ✓* | S23 (tolak bila ada pesanan aktif), S24–S28 |
| Katalog | Lihat, cari, saring produk dan review | ✓ | ✓ | ✓ | ✓ | S3, S4, S5 |
| Katalog | Filter Komunitas saya | ✗ | ✓ | ✓ | ✓ | S3, perlu login |
| Produk | Buat produk | ✗ | ✗ | ✓ | ✗ | Peran SELLER |
| Produk | Ubah, arsipkan, aktifkan lagi | ✗ | ✗ | ✓* | ✗ | S15 (milik sendiri) |
| Produk | Turunkan produk (takedown) | ✗ | ✗ | ✗ | ✓ | S19, lalu S20 |
| Keranjang | Tambah, ubah jumlah, hapus, kosongkan, lihat | ✗ | ✓* | ✗ | ✗ | S6, S7 |
| Pesanan | Hitung rincian biaya (quote) | ✗ | ✓ | ✗ | ✗ | S8 |
| Pesanan | Buat pesanan | ✗ | ✓ | ✗ | ✗ | S10, S11, S12. Buyer tidak boleh sama dengan Seller |
| Pesanan | Terima, siap diambil | ✗ | ✗ | ✓* | ✗ | `accept`, `markReady`: requires order.seller. `accept` non-COD juga requires pembayaran CONFIRMED |
| Pesanan | Tandai diterima | ✗ | ✓* | ✗ | ✗ | `markReceived`: requires order.buyer |
| Pesanan | Batalkan | ✗ | ✓* | ✓* | ✗ | `cancel` pada PENDING atau ACCEPTED, lalu S13 |
| Pesanan | Daftar dan detail pesanan | ✗ | ✓* | ✓* | ✗ | Hanya pesanan yang melibatkan pengguna |
| Titik temu | Lihat titik temu komunitas | ✗ | ✓ | ✗ | ✗ | S9 |
| Titik temu | Tambah, aktifkan, nonaktifkan | ✗ | ✗ | ✗ | ✓ | Seed atau admin |
| Review | Tulis review | ✗ | ✓* | ✗ | ✗ | S14 (hanya setelah pesanan diterima) |
| Review | Hapus review | ✗ | ✗ | ✗ | ✓ | Keputusan tim, lihat catatan 1 |
| Promosi | Ajukan, batalkan promosi | ✗ | ✗ | ✓* | ✗ | S16 |
| Promosi | Atur porsi slot penjual kecil dan total slot | ✗ | ✗ | ✗ | ✓ | S21 |
| Penjual | Lihat penghasilan dan rating produk sendiri | ✗ | ✗ | ✓* | ✗ | S30 (`GET /api/seller/stats`), hanya data milik sendiri |
| Penjual | Lihat dan balas ulasan atas produk sendiri | ✗ | ✗ | ✓* | ✗ | S31, S32 (kepemilikan produk diperiksa di sync) |
| Order | Lihat ringkasan pesanan (laporan admin) | ✗ | ✗ | ✗ | ✓ | S29 |
| Preferensi | Lihat dan ubah preferensi sendiri | ✗ | ✓* | ✓* | ✓* | S1 membuatnya saat register |
| Preferensi | Rekomendasi | ✗ | ✓* | ✗ | ✗ | S22 (hanya bila personalisasi aktif) |
| Verifikasi | Ajukan verifikasi, lihat status sendiri | ✗ | ✗ | ✓* | ✗ | |
| Verifikasi | Daftar pengajuan, setujui, tolak | ✗ | ✗ | ✗ | ✓ | S17, S18 |
| Verifikasi | Lihat foto KTP | ✗ | ✗ | ✓* | ✓ | Hanya admin dan penjual pemiliknya (route 63) |
| Komunitas | Lihat komunitas sendiri, keluar | ✗ | ✓* | ✓* | ✓* | S2 mengisi saat verifikasi email |
| Komunitas | Buat komunitas, tambah domain | ✗ | ✗ | ✗ | ✓ | Atau seed |
| Laporan | Admin Reports, Verification and Moderation | ✗ | ✗ | ✗ | ✓ | |
| Pembeli | Lapor pembayaran simulasi (58) | ✗ | ✓ | ✗ | ✗ | Order.reportPayment |
| Penjual | Konfirmasi pembayaran (59) | ✗ | ✗ | ✓* | ✗ | Order.confirmPayment, hanya pesanan sendiri |
| Pembeli dan penjual | Notifikasi sendiri (60 sampai 62) | ✗ | ✓ | ✓ | ✗ | hanya milik sendiri |

## Catatan keputusan

1. **Hapus review:** `Review.remove(reviewId)` di B4 tidak memeriksa pemilik. Untuk MVP hanya Admin yang boleh. Bila pembeli boleh menghapus review sendiri, tambahkan sync baru (pemeriksaan pemilik) atau parameter `buyer` pada aksi.
2. **Akses halaman:** halaman seller dan admin juga ditolak di server (redirect ke Home), sesuai site map B8.1.
3. **Respons penolakan:** 401 bila belum login, 403 bila peran salah, 404 bila data milik orang lain (agar keberadaan data tidak bocor).
