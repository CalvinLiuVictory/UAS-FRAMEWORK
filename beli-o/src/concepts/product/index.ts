import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type ProductStatus = "ACTIVE" | "ARCHIVED" | "TAKEN_DOWN";
export interface ProductRow {
  id: string; seller: string; title: string; description: string; priceIdr: number; stock: number;
  imageUrl: string; status: ProductStatus; takedownReason?: string; categoryIds: string[]; createdAt: Date;
}
export interface CategoryRow { id: string; name: string }
export interface ProductInput { title: string; description: string; priceIdr: number; stock: number; imageUrl: string; categoryIds: string[] }
export interface SearchArgs {
  query?: string; categoryId?: string; sellerIds?: string[]; minPriceIdr?: number; maxPriceIdr?: number; page: number; pageSize: number;
}

export function createProduct(opts: { products?: Table<ProductRow>; categories?: Table<CategoryRow>; now?: Clock } = {}) {
  const ps = opts.products ?? new MemoryTable<ProductRow>();
  const cats = opts.categories ?? new MemoryTable<CategoryRow>();
  const now = opts.now ?? systemClock;
  const need = async (id: string) => { const p = await ps.get(id); requires(p, "NOT_FOUND", "Produk tidak ada"); return p; };
  const validate = async (i: ProductInput) => {
    requires(i.title.trim() !== "", "INVALID", "title wajib");
    requires(i.priceIdr > 0, "INVALID", "priceIdr harus > 0");
    requires(Number.isInteger(i.stock) && i.stock >= 0, "INVALID", "stock minimal 0");
    const known = new Set((await cats.all()).map((c) => c.id));
    requires(i.categoryIds.every((c) => known.has(c)), "INVALID", "Kategori tidak dikenal");
  };
  const owned = async (id: string, seller: string) => {
    const p = await need(id);
    requires(p.seller === seller, "FORBIDDEN", "Bukan produk milik penjual");
    return p;
  };
  return {
    /** Urut abjad, "Lainnya" paling bawah. */
    async listCategories() {
      return (await cats.all()).sort((a, b) => Number(a.name === "Lainnya") - Number(b.name === "Lainnya") || a.name.localeCompare(b.name, "id"));
    },
    async addCategory(name: string) { return (await cats.insert({ id: newId(), name })).id; },
    async create(seller: string, input: ProductInput) {
      await validate(input);
      return (await ps.insert({ id: newId(), seller, ...input, status: "ACTIVE", createdAt: now() })).id;
    },
    async update(productId: string, seller: string, input: ProductInput) {
      const p = await owned(productId, seller);
      requires(p.status !== "TAKEN_DOWN", "CONFLICT", "Produk sudah diturunkan");
      await validate(input);
      await ps.update(productId, { ...input });
    },
    async archive(productId: string, seller: string) {
      const p = await owned(productId, seller);
      requires(p.status === "ACTIVE", "CONFLICT", "Produk tidak ACTIVE");
      await ps.update(productId, { status: "ARCHIVED" });
    },
    async unarchive(productId: string, seller: string) {
      const p = await owned(productId, seller);
      requires(p.status === "ARCHIVED", "CONFLICT", "Produk tidak ARCHIVED");
      await ps.update(productId, { status: "ACTIVE" });
    },
    async get(productId: string) { return need(productId); },
    async getMany(productIds: string[]) {
      const out: ProductRow[] = [];
      for (const id of productIds) { const p = await ps.get(id); if (p) out.push(p); }
      return out;
    },
    async listSearchFilter(a: SearchArgs) {
      requires(Number.isInteger(a.page) && a.page >= 1, "INVALID", "page minimal 1");
      requires(Number.isInteger(a.pageSize) && a.pageSize >= 1 && a.pageSize <= 50, "INVALID", "pageSize 1 sampai 50");
      const { minPriceIdr: lo, maxPriceIdr: hi } = a;
      if (lo !== undefined || hi !== undefined) {
        requires((lo ?? 0) >= 0 && (hi === undefined || (lo ?? 0) <= hi), "INVALID", "Rentang harga tidak valid");
      }
      if (a.sellerIds && a.sellerIds.length === 0) return [];
      const q = a.query?.trim().toLowerCase();
      const hits = (await ps.all())
        .filter((p) => p.status === "ACTIVE")
        .filter((p) => !q || p.title.toLowerCase().includes(q) || p.description.toLowerCase().includes(q))
        .filter((p) => !a.categoryId || p.categoryIds.includes(a.categoryId))
        .filter((p) => !a.sellerIds || a.sellerIds.includes(p.seller))
        .filter((p) => lo === undefined || p.priceIdr >= lo)
        .filter((p) => hi === undefined || p.priceIdr <= hi)
        .sort((x, y) => y.createdAt.getTime() - x.createdAt.getTime());
      return hits.slice((a.page - 1) * a.pageSize, a.page * a.pageSize);
    },
    async listBySeller(seller: string, statusFilter?: string) {
      return (await ps.all()).filter((p) => p.seller === seller && (!statusFilter || p.status === statusFilter));
    },
    async takeDown(productId: string, reason: string) {
      const p = await need(productId);
      requires(p.status !== "TAKEN_DOWN", "CONFLICT", "Produk sudah diturunkan");
      requires(reason.trim() !== "", "INVALID", "reason wajib");
      await ps.update(productId, { status: "TAKEN_DOWN", takedownReason: reason });
    },
    async reduceStock(productId: string, quantity: number) {
      const p = await need(productId);
      requires(Number.isInteger(quantity) && quantity >= 1, "INVALID", "quantity minimal 1");
      requires(p.stock >= quantity, "CONFLICT", "Stok tidak cukup");
      await ps.update(productId, { stock: p.stock - quantity });
    },
    async restoreStock(productId: string, quantity: number) {
      const p = await need(productId);
      requires(Number.isInteger(quantity) && quantity >= 1, "INVALID", "quantity minimal 1");
      await ps.update(productId, { stock: p.stock + quantity });
    },
  };
}
export type Product = ReturnType<typeof createProduct>;
