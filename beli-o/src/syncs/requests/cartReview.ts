import { requires } from "@/lib/errors";
import type { Concepts } from "../app";
import type { Helpers } from "./helpers";

/** Keranjang dan review (Wenzel): S6, S7, S14, S31, S32. */
export function cartReviewRequests(c: Concepts, h: Helpers) {
  const { userOf, asRole } = h;
  return {
    /** S6 dan S7. */
    async addToCart(session: string, item: string, quantity: number) {
      const user = await asRole(session, "BUYER");
      const p = await c.product.get(item);
      requires(p.status === "ACTIVE" && p.stock >= quantity, "CONFLICT", "Produk tidak tersedia atau stok kurang");
      await c.cart.addItem(user, item, quantity);
    },
    /** S14. */
    async addReview(session: string, orderItemId: string, product: string, rating: number, comment: string) {
      const user = await userOf(session);
      requires(await c.order.isItemReceived(orderItemId, user), "FORBIDDEN", "Barang belum diterima");
      return c.review.add(user, orderItemId, product, rating, comment);
    },
    /** S31: penjual melihat ulasan produknya. */
    async sellerReviews(session: string) {
      const user = await asRole(session, "SELLER");
      const products = await c.product.listBySeller(user);
      const title = new Map(products.map((p) => [p.id, p.title]));
      const rows = await c.review.listByProducts(products.map((p) => p.id));
      return rows.map((r) => ({ id: r.id, productId: r.product, productTitle: title.get(r.product) ?? "", rating: r.rating, comment: r.comment, reply: r.reply, repliedAt: r.repliedAt, createdAt: r.createdAt }));
    },
    /** S32: penjual membalas ulasan produk miliknya saja. */
    async replyToReview(session: string, reviewId: string, text: string) {
      const user = await asRole(session, "SELLER");
      const review = await c.review.get(reviewId);
      const product = await c.product.get(review.product);
      requires(product.seller === user, "FORBIDDEN", "Bukan ulasan untuk produk milik penjual");
      await c.review.reply(reviewId, text);
    },
  };
}
