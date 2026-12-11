# Pembaruan B4 dan B5 (10 Desember 2026)

Teks siap salin ke dokumen B4/B5 agar sama dengan kode (Next.js dan backend Go).

## B4: concept Order

**accept(order, seller)**

- requires: `order` ada; `order.seller = seller`; `order.status = PENDING`; `order.paymentMethod = COD` atau `order.paymentStatus = CONFIRMED`.
- effects: `order.status := ACCEPTED`.

Konsekuensi: pada TRANSFER_SIM dan QRIS_SIM urutannya `reportPayment` (pembeli), `confirmPayment` (penjual), lalu `accept`. Pesanan COD tidak melewati konfirmasi pembayaran; `paymentStatus` menjadi CONFIRMED saat `markReceived`.

## B4: concept SellerVerification

State tambahan:

- a set of Documents with seller, contentType, data (byte gambar), createdAt.

Aksi baru:

**uploadDocument(seller, contentType, data): (document)**

- requires: `data` tidak kosong.
- effects: menambah dokumen milik `seller` dan mengembalikan id-nya.

**document(document): (seller, contentType, data)**

- requires: dokumen ada.
- effects: tidak mengubah state.

**removeBySeller(seller)** (di Go: `RemoveDocuments`)

- requires: tidak ada.
- effects: menghapus semua dokumen milik `seller`.

`submit(seller, evidenceUrl)` tidak berubah. `evidenceUrl` sekarang berisi alamat dokumen yang diunggah, bukan tautan yang diketik penjual.

Backend Go memiliki satu aksi tambahan, `RemoveDocument(document)`, untuk membuang foto bila `submit` ditolak. Di Next.js hal itu ditangani transaksi.

## B5: sync

**S38 cleanVerificationDocsOnDelete**

- when: `Authentication.deleteAccount(user)`
- then: `SellerVerification.removeBySeller(user)`

**Permintaan submitVerification** (diubah): `uploadDocument` lalu `submit`; bila `submit` ditolak, foto tidak tersimpan.

**Permintaan listVerifications(status?, email?)** (diubah, hanya ADMIN): tiap pengajuan digabung dengan `Authentication.profile(seller)` menjadi `sellerName` dan `sellerEmail`; `email` menyaring potongan email tanpa membedakan huruf besar/kecil; akun yang sudah dihapus dilewati.

## Aturan akses dokumen (C5)

Hanya ADMIN dan penjual pemilik. Pembeli mendapat 403, penjual lain 404, tanpa login 401.

## B4: concept Product

**listCategories()**: mengembalikan kategori urut abjad, dengan "Lainnya" paling bawah.
