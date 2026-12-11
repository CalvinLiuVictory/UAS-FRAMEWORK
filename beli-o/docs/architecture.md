# Arsitektur (C2)

![Diagram arsitektur](architecture.png)

Sumber diagram: `architecture.mmd` (Mermaid). Berkas gambar: `architecture.png` dan `architecture.svg`.

## Lapisan dan aturannya

| Lapisan | Lokasi | Tugas | Larangan |
|---|---|---|---|
| Frontend | `src/app/**` (halaman), `src/components/**` | Server component membaca data lewat lapisan sync. Client component memanggil route handler atau server action | Tidak mengimpor Prisma atau modul concept |
| API tipis | `src/app/api/**`, server actions | Validasi Zod, cek sesi dan peran, panggil sync atau aksi concept, petakan hasil ke kode status | Tidak berisi logika bisnis |
| Sync | `src/syncs/**` | Satu sync satu fungsi. Satu-satunya tempat concept digabung, termasuk transaksi untuk S11 sampai S13 | Tidak mengakses Prisma langsung |
| Concept | `src/concepts/<nama>/` | Tipe, akses basis data, fungsi aksi, dan tes. Nama fungsi sama dengan aksi di B4 | Tidak mengimpor concept lain. Referensi concept lain berupa ID |
| Internasionalisasi | `src/lib/i18n*.ts(x)`, `src/lib/en/` | Kamus ID→EN, penyedia bahasa untuk client, `getT()` untuk server, cookie `lang` dan `theme` | Tidak menerjemahkan data pengguna |
| Basis data | `prisma/` | Skema, migrasi, seed | |
| Layanan luar | Email verifikasi, penjadwal promosi, hosting | | Kunci hanya di variabel lingkungan |

## Penegakan

- Aturan lint pada starter repo menggagalkan build bila satu modul concept mengimpor modul concept lain (dijalankan di CI).
- Tambahan yang diusulkan: aturan serupa yang melarang `src/app/**` dan `src/components/**` mengimpor `@prisma/client` atau `src/concepts/**`.

## Struktur folder yang diusulkan

```
src/
  app/            halaman dan route handlers
  components/     komponen React
  concepts/       order, product, cart, review, community, promotion, preference, seller-verification, authentication
  syncs/          s01-init-preference-on-register.ts ... s29-*.ts
  lib/            Zod schemas, error helper, rate limit, auth helper
prisma/           schema.prisma, migrations/, seed.ts
docs/             dokumen ini
```
