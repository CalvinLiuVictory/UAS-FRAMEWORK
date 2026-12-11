import { requires } from "@/lib/errors";
import type { Concepts } from "../app";
import { isSmallSeller } from "../constants";
import { mostBoughtCategory } from "../pure";
import type { Helpers } from "./helpers";

/** Promosi dan rekomendasi (Edgard): S16, S21, S22. */
export function promoPrefRequests(c: Concepts, h: Helpers) {
  const { userOf, asRole } = h;
  return {
    /** S16. */
    async applyPromotion(session: string, productId: string, durationDays: number) {
      const user = await asRole(session, "SELLER");
      const p = await c.product.get(productId);
      requires(p.seller === user && p.status === "ACTIVE", "FORBIDDEN", "Produk harus milik sendiri dan aktif");
      const completed = (await c.order.list(user)).filter((o) => o.seller === user && o.status === "RECEIVED").length;
      return c.promotion.apply(user, productId, durationDays, isSmallSeller(completed));
    },
    /** S21 dan setTotalSlots. */
    async setSmallSellerShare(session: string, percent: number) { await asRole(session, "ADMIN"); await c.promotion.setSmallSellerShare(percent); },
    async setTotalSlots(session: string, slots: number) { await asRole(session, "ADMIN"); await c.promotion.setTotalSlots(slots); },
    /** S22. Tanpa persetujuan, hasilnya kosong. */
    async getRecommendations(session: string) {
      const user = await userOf(session);
      if (!(await c.preference.get(user)).personalizationEnabled) return [];
      const orders = (await c.order.list(user)).filter((o) => o.buyer === user);
      const history = [];
      for (const o of orders) history.push(...(await c.order.get(o.id)).items.map((i) => ({ item: i.item, quantity: i.quantity })));
      const categoryId = mostBoughtCategory(history, await c.product.getMany(history.map((h) => h.item)));
      if (!categoryId) return [];
      return c.product.listSearchFilter({ query: "", categoryId, page: 1, pageSize: 6 });
    },
  };
}
