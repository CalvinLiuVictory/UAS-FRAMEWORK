import { PrismaPg } from "@prisma/adapter-pg";
import { PrismaClient } from "@/generated/prisma/client";
import { createApp } from "@/syncs/app";
import { prismaStores } from "@/persistence/prisma";

const g = globalThis as unknown as { prisma?: PrismaClient };

export function makeClient(url = process.env.DATABASE_URL): PrismaClient {
  return new PrismaClient({ adapter: new PrismaPg({ connectionString: url }) });
}
export const db = g.prisma ?? makeClient();
if (process.env.NODE_ENV !== "production") g.prisma = db;

/** Aplikasi (concept + sync) di atas Prisma, tanpa transaksi. Untuk bacaan. */
export const getApp = () => createApp({ stores: prismaStores(db) });

/**
 * S11 sampai S13 harus atomik: jalankan seluruh permintaan di dalam satu transaksi.
 * Kunci advisory tingkat transaksi menserialkan operasi tulis ini, sehingga baca-lalu-tulis stok
 * dan pengecekan status (cancel ganda) tidak bisa saling menimpa saat ada permintaan bersamaan.
 */
export function inTransaction<T>(fn: (app: ReturnType<typeof createApp>) => Promise<T>): Promise<T> {
  return db.$transaction(async (tx) => {
    await tx.$executeRaw`SELECT pg_advisory_xact_lock(727001)`;
    return fn(createApp({ stores: prismaStores(tx as unknown as Parameters<typeof prismaStores>[0]) }));
  });
}
