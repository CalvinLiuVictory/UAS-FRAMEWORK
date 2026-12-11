# Perubahan: dari 9 menjadi 8 concept

Batas dokumen tugas: 6 (tim 4 orang) atau 7 (tim 5 orang), **maksimal 8**, tidak menghitung Authentication. Sebelumnya ada 9 (Cart, Community, Notification, Order, Preference, Product, Promotion, Review, SellerVerification). Keputusan tim: **Preference digabung ke Promotion**.

## Concept Promotion setelah digabung

- **Tujuan:** penjual mempromosikan listing dalam slot terbatas, dan pengguna mengatur bagaimana promosi sampai kepada mereka (personalisasi dan frekuensi notifikasi promo).
- **State:** `Promotion` (listing, seller, smallSeller, startsAt, endsAt, status), `Setting` (totalSlots, smallSellerSharePercent), dan `Preferences` per pengguna (personalizationEnabled, promoNotificationFrequency, updatedAt).
- **Aksi baru dari Preference** (nama berubah, perilaku sama):

| Dulu | Sekarang |
|---|---|
| `Preference.initialize` | `Promotion.InitializePreferences` |
| `Preference.setPersonalization` | `Promotion.SetPersonalization` |
| `Preference.setNotificationFrequency` | `Promotion.SetNotificationFrequency` |
| `Preference.get` | `Promotion.GetPreferences` |
| `Preference.remove` | `Promotion.RemovePreferences` |

Aksi Promotion lama (`Apply`, `Cancel`, `CancelForListing`, `ExpireDue`, `SetSmallSellerShare`, `SetTotalSlots`, `GetSetting`, `IsPromoted`, `PromotedAmong`, `ListBySeller`) tidak berubah.

## Yang ikut berubah

- **Sync:** `S01 InitPreferenceOnRegister` memanggil `Promotion.InitializePreferences`. `S24 CleanPreferenceOnDelete` memanggil `Promotion.RemovePreferences`. Sync rekomendasi (`promoPref.ts`) membaca `Promotion.GetPreferences`. Jumlah sync tetap 37.
- **Tabel:** tabel `Preference` pindah ke area concept Promotion di ERD (nama tabel boleh tetap). Jumlah tabel tetap 20.
- **Endpoint:** `GET` dan `PATCH /api/preferences/me` (rute 38 dan 39) tetap sama, hanya kolom "aksi" di `api-table.md` berubah.
- **Kepemilikan:** Edgard memegang Promotion dan Preference, jadi tetap satu pemilik.
- **Nilai VSD:** opt-in personalisasi (privasi dan otonomi) tetap ada. Yang berubah hanya letak kodenya.

## Status penerapan

Penggabungan sudah dilakukan di backend Go (`backend/internal/concepts/promotion`). **Aplikasi TypeScript yang berjalan sekarang belum diubah.** Kalau tetap memakai versi itu, gabungkan `src/concepts/preference` ke `src/concepts/promotion`, perbarui `src/syncs/app.ts`, `cascades.ts`, `requests/promoPref.ts`, dan `docs/api-table.md`.
