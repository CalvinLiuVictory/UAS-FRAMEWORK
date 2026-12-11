import { z } from "zod";
import { ConceptError } from "@/lib/errors";
import { defineRoute } from "../core";
import { BUYER, ok, created, none } from "./_shared";

/** Keranjang (Wenzel). Nomor mengikuti docs/api-table.md. */
export const cartRoutes = {
  /** 15 */ getCart: defineRoute({
    roles: [...BUYER],
    async run({ app, user }) {
      try { return ok({ items: await app.concepts.cart.summary(user) }); } catch (e) {
        if (e instanceof ConceptError && e.code === "NOT_FOUND") return ok({ items: [] });
        throw e;
      }
    },
  }),
  /** 16 */ addToCart: defineRoute({
    roles: [...BUYER], body: z.object({ itemId: z.string().min(1), quantity: z.number().int().min(1) }),
    async run({ app, session, body }) { await app.requests.addToCart(session, body.itemId, body.quantity); return created(); },
  }),
  /** 17 */ updateCartItem: defineRoute({
    roles: [...BUYER], body: z.object({ quantity: z.number().int().min(1) }),
    async run({ app, user, params, body }) { await app.concepts.cart.updateQuantity(params.id, user, body.quantity); return ok(); },
  }),
  /** 18 */ removeCartItem: defineRoute({ roles: [...BUYER], async run({ app, user, params }) { await app.concepts.cart.removeItem(params.id, user); return none(); } }),
  /** 19 */ clearCart: defineRoute({ roles: [...BUYER], async run({ app, user }) { await app.concepts.cart.clear(user); return none(); } }),
};
