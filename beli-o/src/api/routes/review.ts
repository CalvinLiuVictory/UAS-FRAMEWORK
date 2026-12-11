import { z } from "zod";
import { defineRoute } from "../core";
import { BUYER, SELLER, ADMIN, ok, created, none } from "./_shared";

/** Review dan balasan penjual (Wenzel). Nomor mengikuti docs/api-table.md. */
export const reviewRoutes = {
  /** 31 */ listReviews: defineRoute({ async run({ app, params }) { return ok(await app.concepts.review.list(params.id)); } }),
  /** 32 */ addReview: defineRoute({
    roles: [...BUYER], body: z.object({ orderItemId: z.string().min(1), productId: z.string().min(1), rating: z.number().int().min(1).max(5), comment: z.string().default("") }),
    async run({ app, session, body }) { return created({ id: await app.requests.addReview(session, body.orderItemId, body.productId, body.rating, body.comment) }); },
  }),
  /** 56 */ sellerReviews: defineRoute({ roles: [...SELLER], async run({ app, session }) { return ok(await app.requests.sellerReviews(session)); } }),
  /** 57 */ replyToReview: defineRoute({
    roles: [...SELLER], rateLimit: { limit: 30, windowMs: 60_000 }, body: z.object({ text: z.string().trim().min(1).max(500) }),
    async run({ app, session, params, body }) { await app.requests.replyToReview(session, params.id, body.text); return none(); },
  }),
  /** 33 */ removeReview: defineRoute({ roles: [...ADMIN], async run({ app, params }) { await app.concepts.review.remove(params.id); return none(); } }),
};
