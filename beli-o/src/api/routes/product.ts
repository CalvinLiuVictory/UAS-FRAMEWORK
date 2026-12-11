import { z } from "zod";
import { ConceptError } from "@/lib/errors";
import { defineRoute } from "../core";
import { bool, productBody, SELLER, ADMIN, ok, created } from "./_shared";

/** Produk dan katalog (Yeri). Nomor mengikuti docs/api-table.md. */
export const productRoutes = {
  /** 6 */ listProducts: defineRoute({
    optionalSession: true,
    query: z.object({
      q: z.string().optional(), categoryId: z.string().optional(), minPriceIdr: z.coerce.number().int().min(0).optional(), maxPriceIdr: z.coerce.number().int().min(0).optional(),
      community: bool.optional(), verified: bool.optional(), page: z.coerce.number().int().min(1).default(1), pageSize: z.coerce.number().int().min(1).max(50).default(20),
    }),
    async run({ app, session, query }) {
      if (query.community && !session) throw new ConceptError("UNAUTHENTICATED", "Filter komunitas butuh login");
      const r = await app.requests.browseCatalog({
        session: session || undefined, query: query.q, categoryId: query.categoryId, minPriceIdr: query.minPriceIdr, maxPriceIdr: query.maxPriceIdr,
        communityOnly: query.community, verifiedOnly: query.verified, page: query.page, pageSize: query.pageSize,
      });
      const promoted = new Set(r.promotedIds);
      const verified = new Set(await app.concepts.sellerVerification.approvedSellers([...new Set(r.products.map((p) => p.seller))]));
      const ratings = await app.concepts.review.ratingSummary(r.products.map((p) => p.id));
      return { status: 200, data: { items: r.products.map((p) => ({ ...p, promoted: promoted.has(p.id), verified: verified.has(p.seller), rating: ratings[p.id] ?? { avg: 0, count: 0 } })), page: query.page, pageSize: query.pageSize } };
    },
  }),
  /** 7 */ getProduct: defineRoute({ optionalSession: true, async run({ app, params }) { return ok(await app.concepts.product.get(params.id)); } }),
  /** 8 */ createProduct: defineRoute({
    roles: [...SELLER], body: productBody,
    async run({ app, user, body }) { return created({ id: await app.concepts.product.create(user, body) }); },
  }),
  /** 9 */ updateProduct: defineRoute({
    roles: [...SELLER], body: productBody,
    async run({ app, session, params, body }) { await app.requests.updateProduct(session, params.id, body); return ok(); },
  }),
  /** 10 */ archiveProduct: defineRoute({ roles: [...SELLER], async run({ app, session, params }) { await app.requests.archiveProduct(session, params.id); return ok(); } }),
  /** 11 */ unarchiveProduct: defineRoute({ roles: [...SELLER], async run({ app, session, params }) { await app.requests.unarchiveProduct(session, params.id); return ok(); } }),
  /** 12 */ listSellerProducts: defineRoute({
    roles: [...SELLER], query: z.object({ status: z.enum(["ACTIVE", "ARCHIVED", "TAKEN_DOWN"]).optional() }),
    async run({ app, user, query }) { return ok(await app.concepts.product.listBySeller(user, query.status)); },
  }),
  /** 13 */ takeDownProduct: defineRoute({
    roles: [...ADMIN], body: z.object({ reason: z.string().trim().min(1) }),
    async run({ app, session, params, body }) { await app.requests.takeDownProduct(session, params.id, body.reason); return ok(); },
  }),
  /** 14 */ listCategories: defineRoute({ async run({ app }) { return { ...ok(await app.concepts.product.listCategories()), headers: { "cache-control": "public, s-maxage=60, stale-while-revalidate=300" } }; } }),
};
