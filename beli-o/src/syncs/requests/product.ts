import { requires } from "@/lib/errors";
import type { ProductInput } from "@/concepts/product";
import type { Concepts } from "../app";
import type { Helpers } from "./helpers";

/** Produk dan katalog (Yeri): S3, S4, S5, S15, S19. */
export function productRequests(c: Concepts, h: Helpers) {
  const { userOf, asRole } = h;
  return {
    /** S3, S4, dan gabungannya, lalu S5 (label promosi). */
    async browseCatalog(a: { session?: string; query?: string; categoryId?: string; communityOnly?: boolean; verifiedOnly?: boolean; minPriceIdr?: number; maxPriceIdr?: number; page: number; pageSize: number }) {
      let sellerIds: string[] | undefined;
      if (a.communityOnly) {
        requires(a.session, "UNAUTHENTICATED", "Filter komunitas butuh login");
        sellerIds = await c.community.fellowMembers(await userOf(a.session));
      }
      if (a.verifiedOnly) {
        const ok = new Set((await c.sellerVerification.list("APPROVED")).map((v) => v.seller));
        sellerIds = sellerIds ? sellerIds.filter((s) => ok.has(s)) : [...ok];
      }
      const products = await c.product.listSearchFilter({ query: a.query, categoryId: a.categoryId, sellerIds, minPriceIdr: a.minPriceIdr, maxPriceIdr: a.maxPriceIdr, page: a.page, pageSize: a.pageSize });
      const promotedIds = await c.promotion.promotedAmong(products.map((p) => p.id));
      return { products, promotedIds };
    },
    /** S15 (arsip dan aktifkan kembali memakai pola sama). */
    async updateProduct(session: string, productId: string, input: ProductInput) {
      await c.product.update(productId, await asRole(session, "SELLER"), input);
    },
    async archiveProduct(session: string, productId: string) { await c.product.archive(productId, await asRole(session, "SELLER")); },
    async unarchiveProduct(session: string, productId: string) { await c.product.unarchive(productId, await asRole(session, "SELLER")); },
    /** S19 (S20 berjalan sebagai cascade). */
    async takeDownProduct(session: string, productId: string, reason: string) {
      await asRole(session, "ADMIN");
      await c.product.takeDown(productId, reason);
    },
  };
}
