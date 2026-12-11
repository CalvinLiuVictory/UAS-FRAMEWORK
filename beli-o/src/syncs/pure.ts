import type { ProductRow } from "@/concepts/product";

export const domainOf = (email: string) => email.split("@")[1]?.toLowerCase() ?? "";

export interface CartLine { item: string; quantity: number }
export interface SellerGroup { seller: string; lines: { item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }[] }

/** Satu kelompok per penjual, dengan snapshot judul dan harga dari Product. */
export function groupBySeller(lines: CartLine[], products: ProductRow[]): SellerGroup[] {
  const byId = new Map(products.map((p) => [p.id, p]));
  const groups = new Map<string, SellerGroup>();
  for (const l of lines) {
    const p = byId.get(l.item);
    if (!p) continue;
    const g = groups.get(p.seller) ?? { seller: p.seller, lines: [] };
    g.lines.push({ item: p.id, titleSnapshot: p.title, unitPriceIdr: p.priceIdr, quantity: l.quantity });
    groups.set(p.seller, g);
  }
  return [...groups.values()];
}

/** Kategori yang paling banyak dibeli (dibobot jumlah). Seri: ID terkecil. */
export function mostBoughtCategory(history: { item: string; quantity: number }[], products: ProductRow[]): string | undefined {
  const byId = new Map(products.map((p) => [p.id, p]));
  const score = new Map<string, number>();
  for (const h of history) for (const c of byId.get(h.item)?.categoryIds ?? []) score.set(c, (score.get(c) ?? 0) + h.quantity);
  return [...score.entries()].sort((a, b) => b[1] - a[1] || (a[0] < b[0] ? -1 : 1))[0]?.[0];
}
