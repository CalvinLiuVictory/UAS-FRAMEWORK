import { z } from "zod";
import { ConceptError } from "@/lib/errors";
import { defineRoute } from "../core";
import { handover, BUYER, SELLER, ADMIN, ok, created } from "./_shared";

/** Pesanan, titik serah terima, laporan dan statistik penjual (Daud). Nomor mengikuti docs/api-table.md. */
export const orderRoutes = {
  /** 55 */ sellerStats: defineRoute({ roles: [...SELLER], async run({ app, session }) { return ok(await app.requests.sellerStats(session)); } }),
  /** 20 */ quote: defineRoute({
    roles: [...BUYER], body: z.object({ handoverType: handover, handoverPointId: z.string().optional() }),
    async run({ app, session, body }) { return ok(await app.requests.getQuote(session, body.handoverType)); },
  }),
  /** 21 */ placeOrder: defineRoute({
    roles: [...BUYER],
    body: z.object({ handoverType: handover, handoverPointId: z.string().optional(), address: z.string().optional(), note: z.string().optional(), paymentMethod: z.enum(["COD", "TRANSFER_SIM", "QRIS_SIM"]) }),
    async run({ rt, session, body }) {
      const orderIds = await rt.atomic((app) => app.requests.placeOrder({ session, ...body }));
      return created({ orderIds });
    },
  }),
  /** 22 */ listOrders: defineRoute({
    roles: [...BUYER, ...SELLER],
    query: z.object({ status: z.enum(["PENDING", "ACCEPTED", "READY", "RECEIVED", "CANCELLED"]).optional(), page: z.coerce.number().int().min(1).default(1), pageSize: z.coerce.number().int().min(1).max(50).default(20) }),
    async run({ app, user, query }) {
      const all = (await app.concepts.order.list(user)).filter((o) => !query.status || o.status === query.status).sort((a, b) => b.placedAt.getTime() - a.placedAt.getTime());
      return { status: 200, data: { items: all.slice((query.page - 1) * query.pageSize, query.page * query.pageSize), page: query.page, pageSize: query.pageSize, total: all.length } };
    },
  }),
  /** 23 */ getOrder: defineRoute({
    roles: [...BUYER, ...SELLER],
    async run({ app, user, params }) {
      const o = await app.concepts.order.get(params.id);
      if (o.buyer !== user && o.seller !== user) throw new ConceptError("NOT_FOUND", "Pesanan tidak ada");
      return ok(o);
    },
  }),
  /** 24 */ acceptOrder: defineRoute({ roles: [...SELLER], async run({ app, user, params }) { await app.concepts.order.accept(params.id, user); return ok(); } }),
  /** 25 */ markReady: defineRoute({ roles: [...SELLER], async run({ app, user, params }) { await app.concepts.order.markReady(params.id, user); return ok(); } }),
  /** 26 */ markReceived: defineRoute({ roles: [...BUYER], async run({ app, user, params }) { await app.concepts.order.markReceived(params.id, user); return ok(); } }),
  /** 27 */ cancelOrder: defineRoute({
    roles: [...BUYER, ...SELLER],
    async run({ rt, user, params }) { await rt.atomic((app) => app.concepts.order.cancel(params.id, user)); return ok(); },
  }),
  /** 28 */ listHandoverPoints: defineRoute({ roles: [...BUYER], async run({ app, session }) { return ok(await app.requests.listMeetingPoints(session)); } }),
  /** 29 */ addHandoverPoint: defineRoute({
    roles: [...ADMIN], body: z.object({ name: z.string().trim().min(1), description: z.string().default(""), communityId: z.string().min(1) }),
    async run({ app, body }) { return created({ id: await app.concepts.order.addHandoverPoint(body.name, body.description, body.communityId) }); },
  }),
  /** 30 */ setHandoverPointActive: defineRoute({
    roles: [...ADMIN], body: z.object({ isActive: z.boolean() }),
    async run({ app, params, body }) { await app.concepts.order.setHandoverPointActive(params.id, body.isActive); return ok(); },
  }),
  /** 58 */ reportPayment: defineRoute({ roles: [...BUYER], async run({ rt, user, params }) { await rt.atomic((app) => app.concepts.order.reportPayment(params.id, user)); return ok(); } }),
  /** 59 */ confirmPayment: defineRoute({ roles: [...SELLER], async run({ rt, user, params }) { await rt.atomic((app) => app.concepts.order.confirmPayment(params.id, user)); return ok(); } }),
  /** 49 */ orderReport: defineRoute({
    roles: [...ADMIN], query: z.object({ from: z.coerce.date(), to: z.coerce.date() }),
    async run({ app, session, query }) { return ok(await app.requests.orderSummary(session, query.from, query.to)); },
  }),
};
