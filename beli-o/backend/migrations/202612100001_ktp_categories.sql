-- +goose Up
-- Foto KTP untuk verifikasi penjual
CREATE TABLE "VerificationDocument" (
    "id" TEXT NOT NULL,
    "sellerId" TEXT NOT NULL,
    "contentType" TEXT NOT NULL,
    "data" BYTEA NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "VerificationDocument_pkey" PRIMARY KEY ("id")
);
CREATE INDEX "VerificationDocument_sellerId_idx" ON "VerificationDocument"("sellerId");

-- Penyesuaian kategori: ganti nama (relasi produk tetap), lalu tambah yang belum ada
UPDATE "Category" SET "name" = 'Buku & Alat Tulis' WHERE "name" = 'Buku' AND NOT EXISTS (SELECT 1 FROM "Category" WHERE "name" = 'Buku & Alat Tulis');
UPDATE "Category" SET "name" = 'Perlengkapan Kos' WHERE "name" = 'Perlengkapan kos' AND NOT EXISTS (SELECT 1 FROM "Category" WHERE "name" = 'Perlengkapan Kos');
UPDATE "Category" SET "name" = 'Fesyen' WHERE "name" = 'Fashion' AND NOT EXISTS (SELECT 1 FROM "Category" WHERE "name" = 'Fesyen');
INSERT INTO "Category" ("id", "name")
SELECT gen_random_uuid()::text, n FROM unnest(ARRAY[
    'Elektronik', 'Buku & Alat Tulis', 'Fesyen', 'Perlengkapan Kos', 'Makanan & Minuman',
    'Kecantikan & Kesehatan', 'Hobi & Olahraga', 'Jasa', 'Lainnya'
]) AS n
ON CONFLICT ("name") DO NOTHING;

-- +goose Down
DROP INDEX IF EXISTS "VerificationDocument_sellerId_idx";
DROP TABLE IF EXISTS "VerificationDocument";
