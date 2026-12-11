import { z } from "zod";
import { ConceptError } from "@/lib/errors";
import { defineRoute } from "../core";
import { SELLER, ADMIN, ok, created } from "./_shared";

/** Promosi (Edgard). Nomor mengikuti docs/api-table.md. */
export const promotionRoutes = {
  /** 34 */ applyPromotion: defineRoute({
    roles: [...SELLER], body: z.object({ listingId: z.string().min(1), durationDays: z.number().int().min(1) }),
    async run({ app, session, body }) { return created({ id: await app.requests.applyPromotion(session, body.listingId, body.durationDays) }); },
  }),
  /** 50 */ listPromotions: defineRoute({
    roles: [...SELLER],
    async run({ app, user }) {
      const items = await app.concepts.promotion.listBySeller(user);
      return ok({ items, setting: await app.concepts.promotion.getSetting() });
    },
  }),
  /** 35 */ cancelPromotion: defineRoute({ roles: [...SELLER], async run({ app, user, params }) { await app.concepts.promotion.cancel(params.id, user); return ok(); } }),
  /** 36 */ promotionSettings: defineRoute({
    roles: [...ADMIN], body: z.object({ smallSellerSharePercent: z.number().min(0).max(100).optional(), totalSlots: z.number().int().min(0).optional() }),
    async run({ app, session, body }) {
      if (body.smallSellerSharePercent !== undefined) await app.requests.setSmallSellerShare(session, body.smallSellerSharePercent);
      if (body.totalSlots !== undefined) await app.requests.setTotalSlots(session, body.totalSlots);
      return ok(await app.concepts.promotion.getSetting());
    },
  }),
  /** 51 */ getPromotionSettings: defineRoute({ roles: [...ADMIN], async run({ app }) { return ok(await app.concepts.promotion.getSetting()); } }),
  /** 37 */ expirePromotions: defineRoute({
    async run({ app, rt, req }) {
      const given = req.headers.get("x-cron-secret") ?? req.headers.get("authorization")?.replace(/^Bearer /, "");
      if (!rt.cronSecret || given !== rt.cronSecret) throw new ConceptError("FORBIDDEN", "Rahasia cron salah");
      return ok({ expired: await app.concepts.promotion.expireDue() });
    },
  }),
};
