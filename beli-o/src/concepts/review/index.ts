import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export interface ReviewRow { id: string; purchasedItem: string; product: string; buyer: string; rating: number; comment: string; reply: string; repliedAt: Date | null; createdAt: Date }

export function createReview(opts: { table?: Table<ReviewRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<ReviewRow>();
  const now = opts.now ?? systemClock;
  return {
    async add(buyer: string, purchasedItem: string, product: string, rating: number, comment: string) {
      requires(Number.isInteger(rating) && rating >= 1 && rating <= 5, "INVALID", "Rating harus bilangan bulat 1 sampai 5");
      requires(!(await t.all()).some((r) => r.purchasedItem === purchasedItem), "CONFLICT", "Barang ini sudah direview");
      return (await t.insert({ id: newId(), purchasedItem, product, buyer, rating, comment, reply: "", repliedAt: null, createdAt: now() })).id;
    },
    async list(product: string) { return (await t.all()).filter((r) => r.product === product); },
    /** Rata-rata dan jumlah ulasan per produk. Produk tanpa ulasan tidak muncul. */
    async ratingSummary(productIds: string[]) {
      const out: Record<string, { avg: number; count: number }> = {};
      const rows = (await t.all()).filter((r) => productIds.includes(r.product));
      for (const id of new Set(rows.map((r) => r.product))) {
        const mine = rows.filter((r) => r.product === id);
        out[id] = { avg: Math.round((mine.reduce((s, r) => s + r.rating, 0) / mine.length) * 10) / 10, count: mine.length };
      }
      return out;
    },
    async get(reviewId: string) {
      const r = await t.get(reviewId);
      requires(r, "NOT_FOUND", "Review tidak ada");
      return r;
    },
    async listByProducts(productIds: string[]) {
      return (await t.all()).filter((r) => productIds.includes(r.product)).sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime());
    },
    /** Penjual membalas ulasan. Kepemilikan produk diperiksa oleh sync. Balasan bisa diganti. */
    async reply(reviewId: string, text: string) {
      const r = await t.get(reviewId);
      requires(r, "NOT_FOUND", "Review tidak ada");
      const body = text.trim();
      requires(body !== "" && body.length <= 500, "INVALID", "Balasan 1 sampai 500 karakter");
      await t.update(reviewId, { reply: body, repliedAt: now() });
    },
    async remove(reviewId: string) {
      requires(await t.get(reviewId), "NOT_FOUND", "Review tidak ada");
      await t.remove(reviewId);
    },
    async removeByBuyer(buyer: string) {
      for (const r of await t.all()) if (r.buyer === buyer) await t.remove(r.id);
    },
  };
}
export type Review = ReturnType<typeof createReview>;
